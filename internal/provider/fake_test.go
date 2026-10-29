package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/metallosystems/terraform-provider-uru/internal/model"
	"github.com/metallosystems/terraform-provider-uru/internal/uru"
)

// thingSpec describes uru_thing, a resource with every shape the provider
// handles: a create that may answer 200 or 202, an update of some fields, a
// rename, a call whose field has another name, a read-only field and a
// write-only one.
const thingSpec = `{
  "paths": {
    "/things": {
      "get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/ThingList"}}}}}},
      "post": {
        "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/createThing"}}}},
        "responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/ThingEnvelope"}}}}}
      }
    },
    "/things/{id}": {
      "get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/ThingEnvelope"}}}}}},
      "patch": {"requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/resizeThing"}}}}}
    },
    "/things/{id}/name": {"patch": {"requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/renameThing"}}}}}},
    "/things/{id}/label": {"put": {"requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/labelThing"}}}}}}
  },
  "components": {"schemas": {
    "createThing": {"type": "object", "required": ["name"], "properties": {
      "name": {"type": "string", "description": "The thing's name."}, "size": {"type": "integer"}, "zone": {"type": "string"}, "token": {"type": "string"}
    }},
    "resizeThing": {"type": "object", "required": ["size"], "properties": {"size": {"type": "integer"}, "tags": {"type": "array", "items": {"type": "string"}}, "note": {"type": "string"}}},
    "renameThing": {"type": "object", "required": ["name"], "properties": {"name": {"type": "string"}}},
    "labelThing": {"type": "object", "required": ["text"], "properties": {"text": {"type": "string"}}},
    "ThingEnvelope": {"type": "object", "properties": {"data": {"$ref": "#/components/schemas/Thing"}}},
    "ThingList": {"type": "object", "properties": {"data": {"type": "array", "items": {"$ref": "#/components/schemas/Thing"}}}},
    "Thing": {"type": "object", "properties": {
      "id": {"type": "string"}, "name": {"type": "string"}, "size": {"type": "integer"}, "zone": {"type": "string"},
      "state": {"type": "string", "description": "What the thing is doing."}, "label": {"type": "string"},
      "tags": {"type": "array", "items": {"type": "string"}}
    }}
  }}
}`

var thingDefinition = definition{
	name:        "thing",
	description: "A thing.",
	collection:  "/things",
	idField:     "id",
	createRef:   "thing_id",
	deleteQuery: map[string][]string{"wipe": {"true"}},
	updates: []operation{
		{method: http.MethodPatch, path: "/things/{id}"},
		{method: http.MethodPatch, path: "/things/{id}/name"},
		{method: http.MethodPut, path: "/things/{id}/label", renames: map[string]string{"text": "label"}},
	},
	sensitive: []string{"token"},
	ready:     func(v any) bool { return v.(map[string]any)["state"] != "pending" },
}

func thingKind(t *testing.T) *kind {
	t.Helper()
	ks, err := buildKinds([]byte(thingSpec), []definition{thingDefinition})
	if err != nil {
		t.Fatalf("buildKinds: %v", err)
	}
	return ks[0]
}

// fakeThings is a control plane serving uru_thing. With async set, a create,
// a resize and a delete answer 202 and run as a task. The next task fails
// with failTask as its message when that is set. vanish loses what a create made,
// refuse refuses every create with that message, and noID answers a create
// without an id.
type fakeThings struct {
	mu       sync.Mutex
	things   map[string]map[string]any
	tasks    map[string]map[string]any
	next     int
	async    bool
	failTask string
	warning  string
	vanish   bool
	refuse   string
	noID     bool
	// broken answers that path with 500, garbled a GET with data that is
	// not what the spec says.
	broken, garbled string
	// empty answers GET of that path with no data, refuseLabel every label.
	empty, refuseLabel string
	taskPolls          int
	// running keeps every task running.
	running bool
	// pending is how many reads a new thing answers with state pending.
	pending int
	calls   []string
	bodies  []map[string]any
}

func newFakeThings() *fakeThings {
	return &fakeThings{things: map[string]map[string]any{}, tasks: map[string]map[string]any{}}
}

func (f *fakeThings) serve(t *testing.T) *uru.Client {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c, err := uru.New(t.Context(), uru.Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret", TaskPoll: time.Millisecond})
	if err != nil {
		t.Fatalf("uru.New: %v", err)
	}
	return c
}

func (f *fakeThings) url(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return srv.URL
}

func (f *fakeThings) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/oauth2/token" {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer","expires_in":3600}`))
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	call := r.Method + " " + r.URL.Path
	if r.URL.RawQuery != "" {
		call += "?" + r.URL.RawQuery
	}
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	if strings.HasPrefix(r.URL.Path, "/api/v1/tasks") {
		f.taskPolls++
	} else {
		f.calls = append(f.calls, call)
		f.bodies = append(f.bodies, body)
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/v1"+f.garbled {
		_, _ = w.Write([]byte(`{"data":{"not":"a list"}}`))
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/v1"+f.empty {
		_, _ = w.Write([]byte(`{}`))
		return
	}
	if r.Method == http.MethodPut && f.refuseLabel != "" {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"` + f.refuseLabel + `"}`))
		return
	}
	if r.URL.Path == "/api/v1"+f.broken {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"database is down"}`))
		return
	}
	status, data := f.handle(r.Method, strings.TrimPrefix(r.URL.Path, "/api/v1"), body)
	w.WriteHeader(status)
	if status >= 300 {
		_ = json.NewEncoder(w).Encode(map[string]any{"error": data})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}

func (f *fakeThings) handle(method, path string, body map[string]any) (int, any) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	switch {
	case parts[0] == "tasks":
		return http.StatusOK, f.tasks[parts[1]]
	case len(parts) == 1 && method == http.MethodGet:
		var out []any
		for _, th := range f.things {
			out = append(out, th)
		}
		return http.StatusOK, out
	case len(parts) == 1:
		return f.create(body)
	}
	th := f.things[parts[1]]
	if th == nil {
		return http.StatusNotFound, "thing not found"
	}
	return f.change(method, parts, th, body)
}

func (f *fakeThings) create(body map[string]any) (int, any) {
	if f.refuse != "" {
		return http.StatusUnprocessableEntity, f.refuse
	}
	if f.noID {
		return http.StatusOK, map[string]any{}
	}
	f.next++
	id := fmt.Sprintf("th-%d", f.next)
	th := map[string]any{"id": id, "name": body["name"], "size": body["size"], "zone": body["zone"], "state": "ready", "label": "", "tags": []any{}}
	if f.pending > 0 {
		th["state"], th["pending"] = "pending", f.pending
	}
	if th["size"] == nil {
		th["size"] = 1
	}
	if !f.vanish {
		f.things[id] = th
	}
	if !f.async {
		return http.StatusOK, th
	}
	return http.StatusAccepted, map[string]any{"task_id": f.task(), "thing_id": id}
}

func (f *fakeThings) task() string {
	id := fmt.Sprintf("task-%d", len(f.tasks)+1)
	switch {
	case f.running:
		f.tasks[id] = map[string]any{"id": id, "status": "running"}
	case f.failTask != "":
		f.tasks[id] = map[string]any{"id": id, "status": "failed", "outcome": "error", "message": f.failTask}
		f.failTask = ""
	case f.warning != "":
		f.tasks[id] = map[string]any{"id": id, "status": "done", "outcome": "warning", "message": f.warning}
	default:
		f.tasks[id] = map[string]any{"id": id, "status": "done", "outcome": "ok"}
	}
	return id
}

func (f *fakeThings) change(method string, parts []string, th map[string]any, body map[string]any) (int, any) {
	switch {
	case method == http.MethodGet:
		return http.StatusOK, settle(th)
	case method == http.MethodDelete:
		delete(f.things, parts[1])
	case len(parts) == 2:
		th["size"] = body["size"]
		if tags, ok := body["tags"]; ok {
			th["tags"] = tags
		}
	case parts[2] == "name":
		th["name"] = body["name"]
	case parts[2] == "label":
		th["label"] = body["text"]
	}
	if f.async && (method == http.MethodDelete || len(parts) == 2) {
		return http.StatusAccepted, map[string]any{"task_id": f.task()}
	}
	return http.StatusOK, th
}

// settle counts one read of a pending thing, which is ready after its last.
func settle(th map[string]any) map[string]any {
	if n, ok := th["pending"].(int); ok {
		th["pending"] = n - 1
		if n == 1 {
			th["state"] = "ready"
			delete(th, "pending")
		}
	}
	return th
}

func (f *fakeThings) polls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.taskPolls
}

func (f *fakeThings) callLog() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

// thingValue is a uru_thing value with the given attributes and the others null.
func thingValue(k *kind, set map[string]tftypes.Value) tftypes.Value {
	typ := k.root.TFType().(tftypes.Object)
	v := map[string]tftypes.Value{}
	for name, at := range typ.AttributeTypes {
		v[name] = tftypes.NewValue(at, nil)
	}
	for name, x := range set {
		v[name] = x
	}
	return tftypes.NewValue(typ, v)
}

func get(t *testing.T, v tftypes.Value, name string) tftypes.Value {
	t.Helper()
	return model.Get(v, name)
}
