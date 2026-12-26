package launcher

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/jsonschema"
)

// TestPluginManifestSchemaMatchesType checks that the published schema has exactly the fields of PluginManifest.
func TestPluginManifestSchemaMatchesType(t *testing.T) {
	want, err := jsonschema.Reflect(reflect.TypeFor[PluginManifest](), jsonschema.Options{ID: PluginManifestSchemaURL})
	if err != nil {
		t.Fatal(err)
	}
	data, err := want.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	published, err := os.ReadFile(filepath.Join("..", "..", "docs", "public", "schemas", filepath.Base(PluginManifestSchemaURL)))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := schemaFields(t, published), schemaFields(t, data); !slices.Equal(got, want) {
		t.Errorf("published schema fields = %q\nwant %q", got, want)
	}
}

// schemaFields lists the path of every property in a JSON Schema document.
func schemaFields(t *testing.T, data []byte) []string {
	t.Helper()
	var doc any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var fields []string
	var walk func(path string, v any)
	walk = func(path string, v any) {
		m, ok := v.(map[string]any)
		if !ok {
			return
		}
		for key, child := range m {
			if props, ok := child.(map[string]any); ok && key == "properties" {
				for name, prop := range props {
					fields = append(fields, path+"."+name)
					walk(path+"."+name, prop)
				}
				continue
			}
			walk(path+"/"+key, child)
		}
	}
	walk("", doc)
	slices.Sort(fields)
	return fields
}
