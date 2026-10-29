package uru

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Task is what GET /api/v1/tasks/{id} reports about an asynchronous change.
type Task struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Outcome string `json:"outcome"`
	Message string `json:"message"`
}

// TaskError is a task that ended failed.
type TaskError struct {
	ID      string
	Message string
}

func (e *TaskError) Error() string {
	if e.Message == "" {
		return "task " + e.ID + " failed"
	}
	return "task " + e.ID + " failed: " + e.Message
}

// WaitTask polls a task until it ends and returns it. A task that ends with
// outcome warning is a success. A failed one is a *TaskError, and one still
// running after TaskTimeout is an error too.
func (c *Client) WaitTask(ctx context.Context, id string) (Task, error) {
	var task Task
	err := c.Until(ctx, "task "+id+" to end", func() (bool, error) {
		var err error
		task, err = c.task(ctx, id)
		return task.Status == "done", err
	})
	return task, err
}

// Until calls done at the task polling interval until it reports done or
// fails, for up to TaskTimeout. what names what it waits for in the error.
func (c *Client) Until(ctx context.Context, what string, done func() (bool, error)) error {
	deadline := time.Now().Add(c.taskTimeout)
	for {
		ok, err := done()
		if err != nil || ok {
			return err
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("still waiting for %s after %s", what, c.taskTimeout)
		}
		if err := c.pause(ctx); err != nil {
			return err
		}
	}
}

func (c *Client) pause(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(c.poll):
		return nil
	}
}

func (c *Client) task(ctx context.Context, id string) (Task, error) {
	res, err := c.Call(ctx, http.MethodGet, "/tasks/"+id, nil, nil)
	if err != nil {
		return Task{}, err
	}
	var task Task
	if err := json.Unmarshal(res.Data, &task); err != nil {
		return Task{}, fmt.Errorf("decode task %s: %w", id, err)
	}
	if task.Status == "failed" || task.Outcome == "error" {
		return task, &TaskError{ID: id, Message: task.Message}
	}
	return task, nil
}
