package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/metallosystems/terraform-provider-uru/internal/model"
	"github.com/metallosystems/terraform-provider-uru/internal/uru"
)

// create creates the resource from plan, then sets through the update
// operations what the create request cannot carry. A create whose task
// failed still returns what it left behind, so Terraform keeps it as tainted
// and replaces it on the next apply.
func (k *kind) create(ctx context.Context, c *uru.Client, plan tftypes.Value) (tftypes.Value, []string, error) {
	none := tftypes.NewValue(k.root.TFType(), nil)
	id, task, err := k.post(ctx, c, plan)
	if err != nil {
		return none, nil, err
	}
	warnings, err := wait(ctx, c, task)
	if err == nil {
		err = k.settle(ctx, c, id)
	}
	// Once Uru has the resource it goes in the state, even when the wait was
	// cancelled, so Terraform never loses track of what it made.
	state, rerr := k.readCreated(context.WithoutCancel(ctx), c, id, plan)
	if err == nil {
		err = rerr
	}
	if err != nil {
		return state, warnings, err
	}
	state, more, err := k.update(ctx, c, id, plan, state)
	return state, append(warnings, more...), err
}

func (k *kind) post(ctx context.Context, c *uru.Client, plan tftypes.Value) (id, task string, err error) {
	b, err := body(k.root.Writable(k.createReq), plan, plan, true)
	if err != nil {
		return "", "", err
	}
	res, err := c.Call(ctx, http.MethodPost, k.def.collection, nil, b)
	if err != nil {
		return "", "", err
	}
	return k.created(res)
}

// settle waits until a created resource is ready, when its kind says when.
// One that is gone is left to the read that follows to report.
func (k *kind) settle(ctx context.Context, c *uru.Client, id string) error {
	if k.def.ready == nil {
		return nil
	}
	return c.Until(ctx, k.typeName()+" "+id+" to be ready", func() (bool, error) {
		res, err := c.Call(ctx, http.MethodGet, at(k.item(), id), nil, nil)
		if uru.IsNotFound(err) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		v, err := model.Decode(res.Data)
		return err == nil && k.def.ready(v), err
	})
}

// readCreated reads what a create made. When the read fails, the plan with
// the id stands in for it, so the resource is still recorded.
func (k *kind) readCreated(ctx context.Context, c *uru.Client, id string, plan tftypes.Value) (tftypes.Value, error) {
	state, found, err := k.read(ctx, c, id, plan)
	switch {
	case err != nil:
		return recorded(plan, id), err
	case !found:
		return state, fmt.Errorf("%s %s was created, then could not be found", k.typeName(), id)
	}
	return state, nil
}

// recorded is plan with id set and every value it does not know made null,
// as a state must hold only known values.
func recorded(plan tftypes.Value, id string) tftypes.Value {
	idPath := tftypes.NewAttributePath().WithAttributeName("id")
	v, _ := tftypes.Transform(plan, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		switch {
		case p.Equal(idPath):
			return tftypes.NewValue(tftypes.String, id), nil
		case !v.IsKnown():
			return tftypes.NewValue(v.Type(), nil), nil
		}
		return v, nil
	})
	return v
}

// created is the new resource's id, and the task creating it when the API
// accepted the create to run it as one.
func (k *kind) created(res uru.Result) (id, task string, err error) {
	var data map[string]any
	_ = json.Unmarshal(res.Data, &data)
	field := k.def.idField
	if res.Status == http.StatusAccepted {
		field = k.def.createRef
		task, _ = data["task_id"].(string)
	}
	id, _ = data[field].(string)
	if id == "" {
		return "", "", fmt.Errorf("POST %s answered without the new resource's id", k.def.collection)
	}
	return id, task, nil
}

// update calls each update operation that carries a field plan changes from
// cur, then reads the result. A change no operation carries, a write-only
// field set after an import, only reaches the state. On a failure the state
// stays cur, so the next plan finds whatever is left to do.
func (k *kind) update(ctx context.Context, c *uru.Client, id string, plan, cur tftypes.Value) (tftypes.Value, []string, error) {
	var warnings []string
	for i, req := range k.updateReqs {
		fields := k.root.Writable(req)
		if !changed(fields, plan, cur) {
			continue
		}
		w, err := k.call(ctx, c, k.def.updates[i], id, fields, plan, cur)
		if err != nil {
			return cur, warnings, err
		}
		warnings = append(warnings, w...)
	}
	state, _, err := k.read(ctx, c, id, plan)
	if err != nil {
		return cur, warnings, err
	}
	return state, warnings, nil
}

func (k *kind) call(ctx context.Context, c *uru.Client, op operation, id string, fields []model.Field, plan, cur tftypes.Value) ([]string, error) {
	b, err := body(fields, plan, cur, op.full)
	if err != nil {
		return nil, err
	}
	res, err := c.Call(ctx, op.method, at(op.path, id), nil, b)
	if err != nil {
		return nil, err
	}
	return wait(ctx, c, taskOf(res))
}

func changed(fields []model.Field, plan, cur tftypes.Value) bool {
	for _, f := range fields {
		if model.Differs(model.Get(plan, f.Attr.Name), model.Get(cur, f.Attr.Name)) {
			return true
		}
	}
	return false
}

// body is a request's fields: with all, every one plan knows, else the
// required ones and those plan changes from cur. A value plan does not know
// yet is taken from cur.
func body(fields []model.Field, plan, cur tftypes.Value, all bool) (map[string]any, error) {
	out := map[string]any{}
	for _, f := range fields {
		p, c := model.Get(plan, f.Attr.Name), model.Get(cur, f.Attr.Name)
		if !all && !sends(f, p, c) {
			continue
		}
		v, ok, err := f.Attr.ToJSON(f.Attr.Fill(p, c))
		if err != nil {
			return nil, err
		}
		if ok {
			out[f.Field] = v
		}
	}
	return out, nil
}

// sends reports whether a partial update sends field f: when it is required,
// or plan changes it.
func sends(f model.Field, plan, cur tftypes.Value) bool {
	return f.Required || model.Differs(plan, cur)
}

// read reads the resource, keeping from prior what the API never returns.
// found is false when it no longer exists.
func (k *kind) read(ctx context.Context, c *uru.Client, id string, prior tftypes.Value) (tftypes.Value, bool, error) {
	none := tftypes.NewValue(k.root.TFType(), nil)
	res, err := c.Call(ctx, http.MethodGet, at(k.item(), id), nil, nil)
	if uru.IsNotFound(err) {
		return none, false, nil
	}
	if err != nil {
		return tftypes.Value{}, false, err
	}
	v, err := fromData(k.root, res.Data, prior)
	return v, err == nil, err
}

func fromData(root *model.Attr, data json.RawMessage, prior tftypes.Value) (tftypes.Value, error) {
	v, err := model.Decode(data)
	if err != nil {
		return tftypes.Value{}, err
	}
	return root.FromJSON(v, prior)
}

func (k *kind) delete(ctx context.Context, c *uru.Client, id string) error {
	res, err := c.Call(ctx, http.MethodDelete, at(k.item(), id), k.def.deleteQuery, nil)
	if uru.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = wait(ctx, c, taskOf(res))
	return err
}

// lookup reads a resource for a data source, by its id when given, else by
// its name, which must match exactly one.
func (k *kind) lookup(ctx context.Context, c *uru.Client, id, name string) (tftypes.Value, error) {
	root := k.root.Readable()
	if id != "" {
		res, err := c.Call(ctx, http.MethodGet, at(k.item(), id), nil, nil)
		if err != nil {
			return tftypes.Value{}, err
		}
		return fromData(root, res.Data, tftypes.NewValue(root.TFType(), nil))
	}
	res, err := c.Call(ctx, http.MethodGet, k.def.collection, nil, nil)
	if err != nil {
		return tftypes.Value{}, err
	}
	var items []json.RawMessage
	if err := json.Unmarshal(res.Data, &items); err != nil {
		return tftypes.Value{}, fmt.Errorf("decode GET %s: %w", k.def.collection, err)
	}
	return k.named(root, items, name)
}

func (k *kind) named(root *model.Attr, items []json.RawMessage, name string) (tftypes.Value, error) {
	var matches []json.RawMessage
	for _, item := range items {
		var named struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(item, &named) == nil && named.Name == name {
			matches = append(matches, item)
		}
	}
	switch len(matches) {
	case 0:
		return tftypes.Value{}, fmt.Errorf("no %s is named %q", k.typeName(), name)
	case 1:
		return fromData(root, matches[0], tftypes.NewValue(root.TFType(), nil))
	}
	return tftypes.Value{}, fmt.Errorf("%d %s resources are named %q: give the id instead", len(matches), k.typeName(), name)
}

// wait waits for task, when there is one, and returns its warning.
func wait(ctx context.Context, c *uru.Client, task string) ([]string, error) {
	if task == "" {
		return nil, nil
	}
	t, err := c.WaitTask(ctx, task)
	if err != nil {
		return nil, err
	}
	if t.Outcome != "warning" {
		return nil, nil
	}
	return []string{t.Message}, nil
}

func taskOf(res uru.Result) string {
	var ref struct {
		TaskID string `json:"task_id"`
	}
	_ = json.Unmarshal(res.Data, &ref)
	return ref.TaskID
}

func at(path, id string) string {
	return strings.ReplaceAll(path, "{id}", url.PathEscape(id))
}
