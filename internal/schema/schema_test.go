package schema

import (
	"encoding/json"
	"testing"
)

func TestGenerate(t *testing.T) {
	s := Generate()

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshaling schema: %v", err)
	}

	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}

	// Spot-check that the yaml-tag-based field names came through (not the
	// Go struct field names) and that required-ness follows omitempty.
	defs, ok := doc["$defs"].(map[string]any)
	if !ok {
		t.Fatalf("expected $defs in schema, got keys: %v", keys(doc))
	}
	target, ok := defs["Target"].(map[string]any)
	if !ok {
		t.Fatalf("expected $defs.Target in schema, got keys: %v", keys(defs))
	}
	props, ok := target["properties"].(map[string]any)
	if !ok {
		t.Fatalf("expected Target.properties, got: %v", target)
	}
	for _, want := range []string{"name", "type", "sources", "embed_irx"} {
		if _, ok := props[want]; !ok {
			t.Errorf("Target.properties missing %q, got: %v", want, keys(props))
		}
	}

	required, _ := target["required"].([]any)
	requiredSet := map[string]bool{}
	for _, r := range required {
		requiredSet[r.(string)] = true
	}
	for _, want := range []string{"name", "type", "sources"} {
		if !requiredSet[want] {
			t.Errorf("Target.required missing %q, got: %v", want, required)
		}
	}
	if requiredSet["embed_irx"] {
		t.Errorf("Target.required should not include optional field embed_irx, got: %v", required)
	}
}

func keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestGenerateHasSchemaVersion(t *testing.T) {
	data, err := json.Marshal(Generate())
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var props map[string]any
	if p, ok := doc["properties"].(map[string]any); ok {
		props = p
	} else if defs, ok := doc["$defs"].(map[string]any); ok {
		props, _ = defs["Config"].(map[string]any)["properties"].(map[string]any)
	}
	sv, ok := props["schema_version"].(map[string]any)
	if !ok {
		t.Fatalf("schema has no schema_version property, got: %v", keys(props))
	}
	if sv["type"] != "integer" || sv["minimum"] != float64(1) {
		t.Errorf("schema_version = %v, want an integer with minimum 1", sv)
	}
	if _, required := sv["required"]; required {
		t.Error("schema_version must stay optional: a missing one means 1")
	}
}

func TestOptAcceptsNumbersAndStrings(t *testing.T) {
	data, err := json.Marshal(Generate())
	if err != nil {
		t.Fatalf("marshaling schema: %v", err)
	}

	var doc struct {
		Defs map[string]struct {
			Properties map[string]struct {
				Type  string `json:"type"`
				AnyOf []struct {
					Type    string   `json:"type"`
					Minimum *float64 `json:"minimum"`
					Maximum *float64 `json:"maximum"`
				} `json:"anyOf"`
			} `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}

	opt := doc.Defs["Target"].Properties["opt"]
	if opt.Type != "" {
		t.Errorf("opt type = %q, want no type beside anyOf", opt.Type)
	}
	if len(opt.AnyOf) != 2 {
		t.Fatalf("opt anyOf = %+v, want an integer and a string", opt.AnyOf)
	}

	n, str := opt.AnyOf[0], opt.AnyOf[1]
	if n.Type != "integer" || n.Minimum == nil || *n.Minimum != 0 || n.Maximum == nil || *n.Maximum != 3 {
		t.Errorf("opt anyOf[0] = %+v, want an integer from 0 to 3", n)
	}
	if str.Type != "string" {
		t.Errorf("opt anyOf[1] type = %q, want string", str.Type)
	}
}
