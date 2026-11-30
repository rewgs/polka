package dot

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// schemaAt returns the property names of the object at path in schema/dot.schema.json.
func schemaAt(t *testing.T, path ...string) []string {
	t.Helper()
	data, err := os.ReadFile("../../schema/dot.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var node any
	if err := json.Unmarshal(data, &node); err != nil {
		t.Fatal(err)
	}
	for _, key := range path {
		node = node.(map[string]any)[key]
	}
	var names []string
	for name := range node.(map[string]any)["properties"].(map[string]any) {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func fields(v any) []string {
	var names []string
	typ := reflect.TypeOf(v)
	for i := range typ.NumField() {
		if name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ","); name != "-" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// The published schema has the same keys as the code.
func TestSchemaMatchesCode(t *testing.T) {
	tests := []struct {
		v    any
		path []string
	}{
		{Config{}, nil},
		{Entry{}, []string{"$defs", "entry"}},
		{Dependency{}, []string{"properties", "dependencies", "items"}},
		{Scripts{}, []string{"properties", "scripts"}},
		{Theme{}, []string{"properties", "theme"}},
		{Layers{}, []string{"properties", "theme", "properties", "layers"}},
	}
	for _, tt := range tests {
		if got, want := schemaAt(t, tt.path...), fields(tt.v); !slices.Equal(got, want) {
			t.Errorf("%T: schema has %v, code has %v", tt.v, got, want)
		}
	}
}
