package uru

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// apiClient signs in to a fake control plane whose /api/v1 calls api answers.
func apiClient(t *testing.T, api http.HandlerFunc) *Client {
	t.Helper()
	fake := &fakeControl{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/token" {
			fake.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		api(w, r)
	}))
	t.Cleanup(srv.Close)
	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret", TaskPoll: time.Millisecond})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c.poll != time.Millisecond {
		t.Fatalf("poll = %s, want Config.TaskPoll", c.poll)
	}
	return c
}

func TestCallSendsTheBodyAndReturnsTheData(t *testing.T) {
	var got struct {
		method, path, query, contentType string
		body                             map[string]any
	}
	c := apiClient(t, func(w http.ResponseWriter, r *http.Request) {
		got.method, got.path, got.query, got.contentType = r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Content-Type")
		_ = json.NewDecoder(r.Body).Decode(&got.body)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"data":{"task_id":"t1"}}`))
	})
	res, err := c.Call(t.Context(), http.MethodPost, "/vms", url.Values{"a": {"b"}}, map[string]any{"name": "web"})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if res.Status != http.StatusAccepted || string(res.Data) != `{"task_id":"t1"}` {
		t.Fatalf("result = %d %s", res.Status, res.Data)
	}
	if got.method != "POST" || got.path != "/api/v1/vms" || got.query != "a=b" || got.contentType != "application/json" || got.body["name"] != "web" {
		t.Fatalf("request = %+v", got)
	}
}

func TestCallWithoutABodySendsNone(t *testing.T) {
	var body []byte
	var contentType string
	c := apiClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		contentType = r.Header.Get("Content-Type")
		_, _ = w.Write([]byte(`{"data":null}`))
	})
	if _, err := c.Call(t.Context(), http.MethodDelete, "/vms/1", nil, nil); err != nil {
		t.Fatalf("Call: %v", err)
	}
	if len(body) != 0 || contentType != "" {
		t.Fatalf("body %q, content type %q, want neither", body, contentType)
	}
}

func TestCallReportsTheAPIError(t *testing.T) {
	c := apiClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"vm not found"}`))
	})
	_, err := c.Call(t.Context(), http.MethodGet, "/vms/1", nil, nil)
	if !IsNotFound(err) {
		t.Fatalf("err = %v, want not found", err)
	}
	if err.Error() != "GET /api/v1/vms/1: 404: vm not found" {
		t.Fatalf("err = %q", err)
	}
}

func TestIsNotFoundOnlyFor404(t *testing.T) {
	if IsNotFound(&APIError{Status: http.StatusConflict}) || IsNotFound(errors.New("x")) {
		t.Fatal("IsNotFound must hold for a 404 APIError only")
	}
}

func TestCallRefusesABodyItCannotEncode(t *testing.T) {
	c := apiClient(t, func(http.ResponseWriter, *http.Request) { t.Error("nothing must be sent") })
	_, err := c.Call(t.Context(), http.MethodPost, "/vms", nil, map[string]any{"x": func() {}})
	var unsupported *json.UnsupportedTypeError
	if !errors.As(err, &unsupported) || !strings.HasPrefix(err.Error(), "encode POST /api/v1/vms: ") {
		t.Fatalf("err = %v, want the encode error naming the call", err)
	}
}

// tasks answers GET /tasks/t1 with each body in turn, the last one for good.
func tasks(t *testing.T, bodies ...string) (*Client, *int) {
	t.Helper()
	polls := 0
	c := apiClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/tasks/t1" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"data":` + bodies[min(polls, len(bodies)-1)] + `}`))
		polls++
	})
	return c, &polls
}

func TestWaitTaskPollsUntilTheTaskIsDone(t *testing.T) {
	c, polls := tasks(t, `{"id":"t1","status":"running"}`, `{"id":"t1","status":"done","outcome":"warning","message":"restart to apply"}`)
	task, err := c.WaitTask(t.Context(), "t1")
	if err != nil {
		t.Fatalf("WaitTask: %v", err)
	}
	if *polls != 2 || task != (Task{ID: "t1", Status: "done", Outcome: "warning", Message: "restart to apply"}) {
		t.Fatalf("polls %d, task %+v", *polls, task)
	}
}

func TestWaitTaskReportsAFailedTask(t *testing.T) {
	for name, body := range map[string]string{
		"failed":         `{"id":"t1","status":"failed","outcome":"error","message":"no node fits"}`,
		"outcome error":  `{"id":"t1","status":"done","outcome":"error","message":"no node fits"}`,
		"failed, silent": `{"id":"t1","status":"failed"}`,
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := tasks(t, body)
			task, err := c.WaitTask(t.Context(), "t1")
			if task.ID != "t1" || task.Status == "" {
				t.Fatalf("task = %+v, want the failed task returned", task)
			}
			var failed *TaskError
			if !errors.As(err, &failed) || failed.ID != "t1" {
				t.Fatalf("err = %v, want a *TaskError for t1", err)
			}
			want := "task t1 failed: no node fits"
			if name == "failed, silent" {
				want = "task t1 failed"
			}
			if err.Error() != want {
				t.Fatalf("err = %q, want %q", err, want)
			}
		})
	}
}

func TestWaitTaskReportsAnUnreadableTask(t *testing.T) {
	c, _ := tasks(t, `"not a task"`)
	_, err := c.WaitTask(t.Context(), "t1")
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) || !strings.HasPrefix(err.Error(), "decode task t1: ") {
		t.Fatalf("err = %v", err)
	}
}

func TestWaitTaskReportsAFailedPoll(t *testing.T) {
	c := apiClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"no role"}`))
	})
	_, err := c.WaitTask(t.Context(), "t1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusForbidden {
		t.Fatalf("err = %v, want the 403", err)
	}
}

func TestWaitTaskGivesUpAtItsDeadline(t *testing.T) {
	c, polls := tasks(t, `{"id":"t1","status":"running"}`)
	c.taskTimeout = 20 * time.Millisecond
	if got := taskTimeoutOf(Config{TaskTimeout: time.Minute}); got != time.Minute {
		t.Fatalf("Config.TaskTimeout = %s, want it used", got)
	}
	_, err := c.WaitTask(t.Context(), "t1")
	if err == nil || err.Error() != "still waiting for task t1 to end after 20ms" {
		t.Fatalf("err = %v", err)
	}
	if *polls < 2 {
		t.Fatalf("polled %d times, want it to keep polling until the deadline", *polls)
	}
}

func TestWaitTaskStopsWhenTheContextEnds(t *testing.T) {
	c, _ := tasks(t, `{"id":"t1","status":"running"}`)
	c.poll = time.Hour
	ctx, cancel := context.WithCancel(t.Context())
	go func() { time.Sleep(20 * time.Millisecond); cancel() }()
	_, err := c.WaitTask(ctx, "t1")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestNewSetsTheTaskDefaults(t *testing.T) {
	srv := httptest.NewServer(&fakeControl{})
	defer srv.Close()
	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c.poll != time.Second || c.taskTimeout != TaskTimeout || TaskTimeout != 45*time.Minute {
		t.Fatalf("poll %s, task timeout %s", c.poll, c.taskTimeout)
	}
}

func TestUntilPollsUntilDoneAndPassesOnAnError(t *testing.T) {
	c := apiClient(t, func(http.ResponseWriter, *http.Request) {})
	n := 0
	if err := c.Until(t.Context(), "x", func() (bool, error) { n++; return n == 3, nil }); err != nil || n != 3 {
		t.Fatalf("err %v after %d checks, want nil after 3", err, n)
	}
	boom := errors.New("boom")
	if err := c.Until(t.Context(), "x", func() (bool, error) { return false, boom }); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want the check's error", err)
	}
	c.taskTimeout = 10 * time.Millisecond
	err := c.Until(t.Context(), "the datastore to mount", func() (bool, error) { return false, nil })
	if err == nil || err.Error() != "still waiting for the datastore to mount after 10ms" {
		t.Fatalf("err = %v", err)
	}
}

func TestUntilStopsWhenTheContextEnds(t *testing.T) {
	c := apiClient(t, func(http.ResponseWriter, *http.Request) {})
	c.poll, c.taskTimeout = time.Millisecond, time.Second
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	checks := 0
	err := c.Until(ctx, "x", func() (bool, error) { checks++; return false, nil })
	if !errors.Is(err, context.Canceled) || checks != 1 {
		t.Fatalf("err %v after %d checks, want context.Canceled after 1", err, checks)
	}
}

func TestA300IsAnAPIError(t *testing.T) {
	c := apiClient(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusMultipleChoices) })
	var apiErr *APIError
	if _, err := c.Call(t.Context(), http.MethodGet, "/x", nil, nil); !errors.As(err, &apiErr) || apiErr.Status != 300 {
		t.Fatalf("err = %v", err)
	}
}

func TestVersionRefusesDataOfAnotherShape(t *testing.T) {
	c := apiClient(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"data":"0.6.0"}`)) })
	_, err := c.Version(t.Context())
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) || !strings.HasPrefix(err.Error(), "decode GET /api/v1/version: ") {
		t.Fatalf("err = %v", err)
	}
}
