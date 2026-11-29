package versions

import (
	"fmt"
	"os"
	"path"

	"gopkg.in/yaml.v3"
)

// File is one versions.yaml.
type File struct {
	Suite      string            `yaml:"suite"`
	Components map[string]string `yaml:"components"`
}

func Load(sdkRoot string) (File, error) {
	p := path.Join(sdkRoot, "versions.yaml")
	data, err := os.ReadFile(p)
	if err != nil {
		return File{}, err
	}
	var f File
	if err := yaml.Unmarshal(data, &f); err != nil {
		return File{}, fmt.Errorf("parsing %s: %w", p, err)
	}
	return f, nil
}

// Save writes f to <sdk>/versions.yaml verbatim, replacing whatever
// was there.
func Save(sdkRoot string, f File) error {
	data, err := yaml.Marshal(f)
	if err != nil {
		return err
	}
	return os.WriteFile(path.Join(sdkRoot, "versions.yaml"), data, 0o644)
}

func SaveComponent(sdkRoot, name, tag string) error {
	f, err := Load(sdkRoot)
	if err != nil {
		f = File{}
	}
	if f.Components == nil {
		f.Components = map[string]string{}
	}
	f.Components[name] = tag
	return Save(sdkRoot, f)
}
