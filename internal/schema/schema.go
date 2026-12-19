package schema

import (
	"github.com/invopop/jsonschema"

	"github.com/ps2build/ps2build/internal/config"
)

func Generate() *jsonschema.Schema {
	r := &jsonschema.Reflector{
		FieldNameTag: "yaml",
	}
	s := r.Reflect(&config.Config{})
	allowOptNumbers(s)
	return s
}

// allowOptNumbers lets opt be a number from 0 to 3, because YAML reads "opt: 2" as a number.
func allowOptNumbers(s *jsonschema.Schema) {
	target, ok := s.Definitions["Target"]
	if !ok {
		return
	}

	opt, ok := target.Properties.Get("opt")
	if !ok {
		return
	}

	opt.Type = ""
	opt.AnyOf = []*jsonschema.Schema{
		{Type: "integer", Minimum: "0", Maximum: "3"},
		{Type: "string"},
	}
}
