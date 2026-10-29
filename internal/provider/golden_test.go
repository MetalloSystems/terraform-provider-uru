package provider

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/metallosystems/terraform-provider-uru/internal/model"
)

// The golden files hold each kind's schema as the spec derives it, so a spec
// bump shows a reviewer what it changes, such as a field that now forces a
// new resource. UPDATE_GOLDEN=1 rewrites them.
func TestSchemasMatchTheirGoldenFiles(t *testing.T) {
	for name, k := range builtKinds(t) {
		lines := describe(k.root, "", true)
		if k.deprecatedLookup != "" {
			lines = append([]string{"the data source is deprecated by " + k.deprecatedLookup}, lines...)
		}
		if k.deprecatedOp != "" {
			lines = append([]string{"the resource is deprecated by " + k.deprecatedOp}, lines...)
		}
		got := strings.Join(lines, "\n") + "\n"
		file := filepath.Join("testdata", "schemas", name+".txt")
		if os.Getenv("UPDATE_GOLDEN") != "" {
			if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("%s: %v (UPDATE_GOLDEN=1 writes it)", name, err)
		}
		if got != string(want) {
			t.Errorf("%s: the schema differs from %s. Review it and rerun with UPDATE_GOLDEN=1:\n%s", name, file, got)
		}
	}
}

func TestNoKindLeavesAFieldOut(t *testing.T) {
	for name, k := range builtKinds(t) {
		if len(k.root.Skipped) != 0 {
			t.Errorf("%s: the spec gives %v no shape the provider can hold", name, k.root.Skipped)
		}
	}
}

func describe(a *model.Attr, prefix string, top bool) []string {
	var out []string
	for _, c := range a.Attrs {
		p := prefix + c.Name
		f := flagsOf(c, top)
		line := []string{p, typeName(c)}
		for flag, on := range map[string]bool{"required": f.required, "optional": f.optional, "computed": f.computed,
			"replace": c.Replace, "sensitive": c.Sensitive, "deprecated": c.Deprecated} {
			if on {
				line = append(line, flag)
			}
		}
		slices.Sort(line[2:])
		if c.Key != "" {
			line = append(line, "key="+c.Key)
		}
		out = append(out, strings.Join(line, " "))
		switch {
		case c.Type == "object":
			out = append(out, describe(c, p+".", false)...)
		case c.Elem != nil && c.Elem.Type == "object":
			out = append(out, describe(c.Elem, p+"[].", false)...)
		}
	}
	slices.Sort(out)
	return out
}

func typeName(a *model.Attr) string {
	if a.Elem != nil {
		return fmt.Sprintf("list(%s)", typeName(a.Elem))
	}
	return a.Type
}
