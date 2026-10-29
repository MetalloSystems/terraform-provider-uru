package provider

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/metallosystems/terraform-provider-uru/internal/model"
	"github.com/metallosystems/terraform-provider-uru/internal/uru"
)

func str(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
func num(v int64) tftypes.Value  { return tftypes.NewValue(tftypes.Number, big.NewFloat(float64(v))) }
func unknownStr() tftypes.Value  { return tftypes.NewValue(tftypes.String, tftypes.UnknownValue) }

func createPlan(k *kind) tftypes.Value {
	return thingValue(k, map[string]tftypes.Value{
		"id": unknownStr(), "name": str("box"), "size": num(3), "zone": str("eu"), "token": str("t0k"),
		"state": unknownStr(), "label": str("blue"),
		"tags": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, tftypes.UnknownValue),
	})
}

func TestCreateSendsThePlanReadsBackAndAppliesWhatTheCreateCannotSet(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)

	state, warnings, err := k.create(t.Context(), c, createPlan(k))
	if err != nil || len(warnings) != 0 || f.taskPolls != 0 {
		t.Fatalf("create: %v %v, %d task polls for calls that ran no task", err, warnings, f.taskPolls)
	}
	if got, want := f.callLog(), []string{"POST /api/v1/things", "GET /api/v1/things/th-1", "GET /api/v1/things/th-1", "PUT /api/v1/things/th-1/label", "GET /api/v1/things/th-1"}; !slices.Equal(got, want) {
		t.Fatalf("calls = %v, want %v", got, want)
	}
	if want := map[string]any{"name": "box", "size": float64(3), "zone": "eu", "token": "t0k"}; !reflect.DeepEqual(f.bodies[0], want) {
		t.Fatalf("create body = %v, want %v", f.bodies[0], want)
	}
	if want := map[string]any{"text": "blue"}; !reflect.DeepEqual(f.bodies[3], want) {
		t.Fatalf("label body = %v, want %v", f.bodies[3], want)
	}
	for name, want := range map[string]tftypes.Value{
		"id": str("th-1"), "name": str("box"), "state": str("ready"), "label": str("blue"), "token": str("t0k"), "size": num(3),
	} {
		if got := get(t, state, name); !got.Equal(want) {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

func TestCreateWaitsForTheTaskAndPassesOnItsWarning(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.async, f.warning = true, "restart to apply"
	c := f.serve(t)

	plan := createPlan(k)
	state, warnings, err := k.create(t.Context(), c, plan)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !slices.Equal(warnings, []string{"restart to apply"}) {
		t.Fatalf("warnings = %v", warnings)
	}
	if got := get(t, state, "id"); !got.Equal(str("th-1")) {
		t.Fatalf("id = %s", got)
	}
}

func TestCreateWithAFailedTaskKeepsWhatWasCreated(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.async, f.failTask = true, "no node fits"
	c := f.serve(t)

	state, _, err := k.create(t.Context(), c, createPlan(k))
	var failed *uru.TaskError
	if !errors.As(err, &failed) || failed.Message != "no node fits" {
		t.Fatalf("err = %v, want the failed task", err)
	}
	if got := get(t, state, "id"); !got.Equal(str("th-1")) {
		t.Fatalf("state id = %s, want the created thing kept, so Terraform taints it", got)
	}
}

func TestCreateWithAFailedTaskAndNothingLeftReturnsNoState(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.async, f.failTask, f.vanish = true, "no node fits", true
	c := f.serve(t)

	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err == nil || err.Error() != "task task-1 failed: no node fits" || !state.IsNull() {
		t.Fatalf("state %s, err %v, want no state and the failed task", state, err)
	}
}

func TestCreateReportsARefusal(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	plan := thingValue(k, map[string]tftypes.Value{"id": unknownStr(), "name": str("")})
	f.refuse = "name must not be empty"
	state, _, err := k.create(t.Context(), c, plan)
	var apiErr *uru.APIError
	if !errors.As(err, &apiErr) || apiErr.Message != "name must not be empty" || !state.Equal(tftypes.NewValue(k.root.TFType(), nil)) {
		t.Fatalf("state %s, err %v", state, err)
	}
}

func TestCreateRefusesAnAnswerWithoutAnID(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.noID = true
	c := f.serve(t)
	_, _, err := k.create(t.Context(), c, createPlan(k))
	if err == nil || err.Error() != "POST /things answered without the new resource's id" {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateCallsOnlyTheOperationsWhoseFieldsChanged(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.calls, f.bodies = nil, nil
	f.mu.Unlock()

	plan := thingValue(k, map[string]tftypes.Value{
		"id": str("th-1"), "name": str("crate"), "size": num(3), "zone": str("eu"), "token": str("t0k"),
		"state": unknownStr(), "label": str("blue"), "tags": get(t, state, "tags"),
	})
	got, _, err := k.update(t.Context(), c, "th-1", plan, state)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if calls, want := f.callLog(), []string{"PATCH /api/v1/things/th-1/name", "GET /api/v1/things/th-1"}; !slices.Equal(calls, want) {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
	if !get(t, got, "name").Equal(str("crate")) {
		t.Fatalf("name = %s", get(t, got, "name"))
	}
}

func TestUpdateSendsTheRequiredFieldsWithTheChangedOnes(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.async, f.warning = true, "applies at restart"
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.calls, f.bodies = nil, nil
	f.mu.Unlock()

	tags := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{str("a")})
	plan := thingValue(k, map[string]tftypes.Value{
		"id": str("th-1"), "name": str("box"), "size": tftypes.NewValue(tftypes.Number, tftypes.UnknownValue), "zone": str("eu"),
		"token": str("t0k"), "state": unknownStr(), "label": str("blue"), "tags": tags,
	})
	got, warnings, err := k.update(t.Context(), c, "th-1", plan, state)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if want := map[string]any{"size": float64(3), "tags": []any{"a"}}; !reflect.DeepEqual(f.bodies[0], want) {
		t.Fatalf("body = %v, want the unknown size taken from the state", f.bodies[0])
	}
	if !slices.Equal(warnings, []string{"applies at restart"}) || !get(t, got, "tags").Equal(tags) {
		t.Fatalf("warnings %v, tags %s", warnings, get(t, got, "tags"))
	}
}

// A change no update operation carries, such as a write-only field set
// after an import, changes nothing at Uru: the update only reads the
// resource back with the planned value kept.
func TestUpdateWithNoOperationToCallOnlyReads(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	n := len(f.callLog())
	plan := thingValue(k, map[string]tftypes.Value{"id": str("th-1"), "name": str("box"), "size": num(3), "zone": str("eu"),
		"token": str("n3w"), "state": unknownStr(), "label": str("blue"), "tags": get(t, state, "tags")})
	got, _, err := k.update(t.Context(), c, "th-1", plan, state)
	if calls := f.callLog()[n:]; err != nil || !slices.Equal(calls, []string{"GET /api/v1/things/th-1"}) {
		t.Fatalf("update: %v, calls %v", err, calls)
	}
	if !get(t, got, "token").Equal(str("n3w")) || !get(t, got, "state").Equal(str("ready")) {
		t.Fatalf("state = %s", got)
	}
}

func TestUpdateReportsAFailedTask(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	f.async, f.failTask = true, "the node is full"
	plan := thingValue(k, map[string]tftypes.Value{
		"id": str("th-1"), "name": str("box"), "size": num(9), "zone": str("eu"), "token": str("t0k"),
		"state": unknownStr(), "label": str("blue"), "tags": get(t, state, "tags"),
	})
	_, _, err = k.update(t.Context(), c, "th-1", plan, state)
	if err == nil || err.Error() != "task task-1 failed: the node is full" {
		t.Fatalf("err = %v", err)
	}
}

func TestReadKeepsWriteOnlyAttributesAndReportsAMissingResource(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	got, found, err := k.read(t.Context(), c, "th-1", state)
	if err != nil || !found || !got.Equal(state) {
		t.Fatalf("read: %v %v\n%s\nwant\n%s", found, err, got, state)
	}
	_, found, err = k.read(t.Context(), c, "th-404", state)
	if err != nil || found {
		t.Fatalf("read of a missing thing: found %v, err %v", found, err)
	}
	f.mu.Lock()
	f.things["th-1"]["size"] = "big"
	f.mu.Unlock()
	if _, _, err = k.read(t.Context(), c, "th-1", state); err == nil || !strings.Contains(err.Error(), "size: want a number") {
		t.Fatalf("err = %v", err)
	}
}

func TestDeleteSendsTheQueryAndWaitsForTheTask(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.async = true
	c := f.serve(t)
	if _, _, err := k.create(t.Context(), c, createPlan(k)); err != nil {
		t.Fatal(err)
	}
	f.failTask = "the disks are busy"
	err := k.delete(t.Context(), c, "th-1")
	if err == nil || err.Error() != "task task-2 failed: the disks are busy" {
		t.Fatalf("err = %v", err)
	}
	if calls := f.callLog(); calls[len(calls)-1] != "DELETE /api/v1/things/th-1?wipe=true" {
		t.Fatalf("calls = %v", calls)
	}
	if err := k.delete(t.Context(), c, "th-1"); err != nil {
		t.Fatalf("deleting what is already gone: %v", err)
	}
}

func TestLookupFindsByIDOrByName(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	for _, name := range []string{"box", "crate", "crate"} {
		plan := thingValue(k, map[string]tftypes.Value{"id": unknownStr(), "name": str(name)})
		if _, _, err := k.create(t.Context(), c, plan); err != nil {
			t.Fatal(err)
		}
	}
	byID, err := k.lookup(t.Context(), c, "th-1", "")
	if err != nil || !get(t, byID, "name").Equal(str("box")) {
		t.Fatalf("by id: %s, %v", byID, err)
	}
	byName, err := k.lookup(t.Context(), c, "", "box")
	if err != nil || !get(t, byName, "id").Equal(str("th-1")) || get(t, byName, "token").Type() != nil {
		t.Fatalf("by name: %s, %v", byName, err)
	}
	for _, tc := range []struct{ id, name, want string }{
		{"", "crate", `2 uru_thing resources are named "crate": give the id instead`},
		{"", "pallet", `no uru_thing is named "pallet"`},
		{"th-9", "", "GET /api/v1/things/th-9: 404: thing not found"},
	} {
		if _, err := k.lookup(t.Context(), c, tc.id, tc.name); err == nil || err.Error() != tc.want {
			t.Errorf("lookup(%q, %q) = %v, want %q", tc.id, tc.name, err, tc.want)
		}
	}
}

// A full operation replaces what it is sent, as a VM's reconfigure replaces
// its disks and NICs, so it is sent every field it carries.
func TestAFullUpdateSendsEveryField(t *testing.T) {
	def := thingDefinition
	def.updates = append([]operation(nil), def.updates...)
	def.updates[0].full = true
	ks, err := buildKinds([]byte(thingSpec), []definition{def})
	if err != nil {
		t.Fatal(err)
	}
	k := ks[0]
	f := newFakeThings()
	c := f.serve(t)
	tags := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{str("a")})
	plan := thingValue(k, map[string]tftypes.Value{"id": unknownStr(), "name": str("box"), "tags": tags})
	state, _, err := k.create(t.Context(), c, plan)
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.calls, f.bodies = nil, nil
	f.mu.Unlock()

	plan = thingValue(k, map[string]tftypes.Value{"id": str("th-1"), "name": str("box"), "size": num(7), "tags": tags,
		"label": get(t, state, "label"), "state": get(t, state, "state")})
	if _, _, err := k.update(t.Context(), c, "th-1", plan, state); err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"size": float64(7), "tags": []any{"a"}}; !reflect.DeepEqual(f.bodies[0], want) {
		t.Fatalf("body = %v, want every field", f.bodies[0])
	}
}

// badPlan is a plan whose size is a string, which no request can carry.
func badPlan() tftypes.Value {
	typ := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String, "name": tftypes.String, "size": tftypes.String}}
	return tftypes.NewValue(typ, map[string]tftypes.Value{"id": str("th-1"), "name": str("box"), "size": str("big")})
}

func TestCreateRefusesAPlanItCannotSend(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	_, _, err := k.create(t.Context(), f.serve(t), badPlan())
	if err == nil || !strings.HasPrefix(err.Error(), "size: ") || len(f.callLog()) != 0 {
		t.Fatalf("err = %v, calls %v", err, f.callLog())
	}
}

func TestCreateReportsWhatItCannotReadBack(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.vanish = true
	c := f.serve(t)
	_, _, err := k.create(t.Context(), c, createPlan(k))
	if err == nil || err.Error() != "uru_thing th-1 was created, then could not be found" {
		t.Fatalf("err = %v", err)
	}
	f.vanish, f.broken = false, "/things/th-2"
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err == nil || err.Error() != "GET /api/v1/things/th-2: 500: database is down" || !get(t, state, "id").Equal(str("th-2")) {
		t.Fatalf("state %s, err %v", state, err)
	}
}

func TestUpdateReportsARefusedOrUnsendableCall(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := k.update(t.Context(), c, "th-1", badPlan(), state); err == nil || !strings.HasPrefix(err.Error(), "size: ") {
		t.Fatalf("unsendable: err = %v", err)
	}
	renamed := thingValue(k, map[string]tftypes.Value{"id": str("th-9"), "name": str("crate")})
	got, _, err := k.update(t.Context(), c, "th-9", renamed, state)
	if err == nil || err.Error() != "PATCH /api/v1/things/th-9: 404: thing not found" || !got.Equal(state) {
		t.Fatalf("refused: err = %v, state %s", err, got)
	}
}

func TestReadReportsAnAnswerWithoutData(t *testing.T) {
	root := thingKind(t).root
	if _, err := fromData(root, nil, tftypes.NewValue(root.TFType(), nil)); err == nil {
		t.Fatal("an answer without data must fail")
	}
}

func TestLookupReportsAFailedList(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	f.garbled = "/things"
	var typeErr *json.UnmarshalTypeError
	if _, err := k.lookup(t.Context(), c, "", "box"); !errors.As(err, &typeErr) || !strings.HasPrefix(err.Error(), "decode GET /things: ") {
		t.Fatalf("err = %v", err)
	}
	f.garbled, f.broken = "", "/things"
	if _, err := k.lookup(t.Context(), c, "", "box"); err == nil || err.Error() != "GET /api/v1/things: 500: database is down" {
		t.Fatalf("err = %v", err)
	}
}

func TestCreateWaitsUntilTheResourceIsReady(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.pending = 3
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	if got := get(t, state, "state"); !got.Equal(str("ready")) {
		t.Fatalf("state = %s, want the create to wait until it is ready", got)
	}
	if calls := f.callLog(); !slices.Equal(calls[:4], []string{"POST /api/v1/things", "GET /api/v1/things/th-1", "GET /api/v1/things/th-1", "GET /api/v1/things/th-1"}) {
		t.Fatalf("calls = %v", calls)
	}
}

func TestCreateKeepsAResourceThatNeverGotReady(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.pending = 1 << 30
	srv := f.url(t)
	c, err := uru.New(t.Context(), uru.Config{Endpoint: srv, ClientID: "ci", ClientSecret: "s3cret", TaskPoll: time.Millisecond, TaskTimeout: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err == nil || err.Error() != "still waiting for uru_thing th-1 to be ready after 20ms" {
		t.Fatalf("err = %v", err)
	}
	if got := get(t, state, "id"); !got.Equal(str("th-1")) {
		t.Fatalf("state id = %s, want the thing kept, so Terraform taints it", got)
	}
	f.broken = "/things/th-1"
	if err := k.settle(t.Context(), c, "th-1"); err == nil || err.Error() != "GET /api/v1/things/th-1: 500: database is down" {
		t.Fatalf("settle: err = %v", err)
	}
}

func TestADatastoreIsReadyOnceEveryNodeReportedIt(t *testing.T) {
	ready := builtKinds(t)["datastore"].def.ready
	for name, tc := range map[string]struct {
		doc  string
		want bool
	}{
		"no nodes":       {`{"nodes": []}`, true},
		"all reported":   {`{"nodes": [{"state": "mounted"}, {"state": "offline"}]}`, true},
		"one unreported": {`{"nodes": [{"state": "mounted"}, {"state": "unreported"}]}`, false},
	} {
		v, err := model.Decode(json.RawMessage(tc.doc))
		if err != nil {
			t.Fatal(err)
		}
		if got := ready(v); got != tc.want {
			t.Errorf("%s: ready = %v, want %v", name, got, tc.want)
		}
	}
}

func TestCreateWithAnOKTaskWarnsOfNothing(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.async = true
	_, warnings, err := k.create(t.Context(), f.serve(t), createPlan(k))
	if err != nil || warnings != nil {
		t.Fatalf("warnings %q, err %v", warnings, err)
	}
}

func TestCreateKeepsTheTaskWarningWhenItCannotReadBack(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.async, f.warning, f.vanish = true, "slow disk", true
	state, warnings, err := k.create(t.Context(), f.serve(t), createPlan(k))
	if err == nil || !slices.Equal(warnings, []string{"slow disk"}) || !state.Equal(tftypes.NewValue(k.root.TFType(), nil)) {
		t.Fatalf("state %s, warnings %q, err %v", state, warnings, err)
	}
}

func TestCreateReportsAFailedFollowUpCall(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.refuseLabel = "labels are locked"
	state, _, err := k.create(t.Context(), f.serve(t), createPlan(k))
	if err == nil || err.Error() != "PUT /api/v1/things/th-1/label: 409: labels are locked" {
		t.Fatalf("err = %v", err)
	}
	if !get(t, state, "id").Equal(str("th-1")) {
		t.Fatalf("state = %s, want the created thing kept", state)
	}
}

func TestSettleReportsAnAnswerWithoutData(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	if _, _, err := k.create(t.Context(), c, createPlan(k)); err != nil {
		t.Fatal(err)
	}
	f.empty = "/things/th-1"
	if err := k.settle(t.Context(), c, "th-1"); err == nil || err.Error() != "EOF" {
		t.Fatalf("err = %v", err)
	}
}

func TestReadCreatedPassesOnTheReadError(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	if _, _, err := k.create(t.Context(), c, createPlan(k)); err != nil {
		t.Fatal(err)
	}
	f.broken = "/things/th-1"
	if _, err := k.readCreated(t.Context(), c, "th-1", createPlan(k)); err == nil || err.Error() != "GET /api/v1/things/th-1: 500: database is down" {
		t.Fatalf("err = %v", err)
	}
}

func TestDeleteReportsARefusal(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	if _, _, err := k.create(t.Context(), c, createPlan(k)); err != nil {
		t.Fatal(err)
	}
	f.broken = "/things/th-1"
	if err := k.delete(t.Context(), c, "th-1"); err == nil || err.Error() != "DELETE /api/v1/things/th-1: 500: database is down" {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateKeepsTheWarningsOfWhatRanBeforeAFailure(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	f.async, f.warning, f.refuseLabel = true, "applies at restart", "labels are locked"
	plan := thingValue(k, map[string]tftypes.Value{"id": str("th-1"), "name": str("box"), "size": num(9), "zone": str("eu"),
		"token": str("t0k"), "state": unknownStr(), "label": str("red"), "tags": get(t, state, "tags")})
	_, warnings, err := k.update(t.Context(), c, "th-1", plan, state)
	if err == nil || !slices.Equal(warnings, []string{"applies at restart"}) {
		t.Fatalf("warnings %q, err %v", warnings, err)
	}
}

func TestUpdateKeepsTheStateWhenTheReadBackFails(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	f.broken = "/things/th-1"
	plan := thingValue(k, map[string]tftypes.Value{"id": str("th-1"), "name": str("box"), "size": num(3), "zone": str("eu"),
		"token": str("t0k"), "state": unknownStr(), "label": str("red"), "tags": get(t, state, "tags")})
	got, _, err := k.update(t.Context(), c, "th-1", plan, state)
	if err == nil || !got.Equal(state) {
		t.Fatalf("err %v, state %s, want the prior state and the error", err, got)
	}
}

func TestACreateWhoseTaskFailsAndCannotBeReadKeepsItsID(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.async, f.failTask, f.broken = true, "no node fits", "/things/th-1"
	state, _, err := k.create(t.Context(), f.serve(t), createPlan(k))
	if err == nil || err.Error() != "task task-1 failed: no node fits" {
		t.Fatalf("err = %v", err)
	}
	if !get(t, state, "id").Equal(str("th-1")) || !get(t, state, "name").Equal(str("box")) || !get(t, state, "state").IsNull() {
		t.Fatalf("state = %s, want the plan with the id and nothing unknown", state)
	}
}

func TestACreateCancelledWhileWaitingIsStillRecorded(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	f.async, f.running = true, true
	c := f.serve(t)
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		for len(f.callLog()) == 0 || f.polls() < 2 {
			time.Sleep(time.Millisecond)
		}
		cancel()
	}()
	state, _, err := k.create(ctx, c, createPlan(k))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if !get(t, state, "id").Equal(str("th-1")) || !get(t, state, "state").Equal(str("ready")) {
		t.Fatalf("state = %s, want the thing read back despite the cancel", state)
	}
}

func TestBodyPairsKeyedElementsByKey(t *testing.T) {
	vm := builtKinds(t)["vm"]
	disks := vm.root.Child("disks")
	typ := disks.Elem.TFType().(tftypes.Object)
	disk := func(set map[string]tftypes.Value) tftypes.Value {
		v := map[string]tftypes.Value{}
		for name, at := range typ.AttributeTypes {
			v[name] = tftypes.NewValue(at, nil)
		}
		for k, x := range set {
			v[k] = x
		}
		return tftypes.NewValue(typ, v)
	}
	list := func(v ...tftypes.Value) tftypes.Value { return tftypes.NewValue(tftypes.List{ElementType: typ}, v) }
	cur := list(disk(map[string]tftypes.Value{"serial": str("a"), "id": str("d1")}), disk(map[string]tftypes.Value{"serial": str("b"), "id": str("d2")}))
	plan := list(disk(map[string]tftypes.Value{"serial": str("b"), "id": unknownStr()}))
	b, err := body([]model.Field{{Field: "disks", Attr: disks, Required: true}},
		tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"disks": tftypes.List{ElementType: typ}}}, map[string]tftypes.Value{"disks": plan}),
		tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"disks": tftypes.List{ElementType: typ}}}, map[string]tftypes.Value{"disks": cur}), true)
	if err != nil {
		t.Fatal(err)
	}
	if want := []any{map[string]any{"serial": "b", "id": "d2"}}; !reflect.DeepEqual(b["disks"], want) {
		t.Fatalf("disks = %#v, want disk b with its own id", b["disks"])
	}
}

func TestUpdateKeepsItsWarningsWhenTheReadBackFails(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	f.async, f.warning, f.empty = true, "applies at restart", "/things/th-1"
	plan := thingValue(k, map[string]tftypes.Value{"id": str("th-1"), "name": str("box"), "size": num(9), "zone": str("eu"),
		"token": str("t0k"), "state": unknownStr(), "label": str("blue"), "tags": get(t, state, "tags")})
	_, warnings, err := k.update(t.Context(), c, "th-1", plan, state)
	if err == nil || !slices.Equal(warnings, []string{"applies at restart"}) {
		t.Fatalf("warnings %q, err %v", warnings, err)
	}
}

func TestAKindWithoutAReadinessCheckIsNotPolled(t *testing.T) {
	def := thingDefinition
	def.ready = nil
	ks, err := buildKinds([]byte(thingSpec), []definition{def})
	if err != nil {
		t.Fatal(err)
	}
	f := newFakeThings()
	c := f.serve(t)
	if _, _, err := ks[0].create(t.Context(), c, createPlan(ks[0])); err != nil {
		t.Fatal(err)
	}
	if got, want := f.callLog(), []string{"POST /api/v1/things", "GET /api/v1/things/th-1", "PUT /api/v1/things/th-1/label", "GET /api/v1/things/th-1"}; !slices.Equal(got, want) {
		t.Fatalf("calls = %v, want %v", got, want)
	}
}
