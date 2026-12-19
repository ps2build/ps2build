package config

import (
	"slices"
	"testing"
)

func TestParseOpt(t *testing.T) {
	tests := []struct {
		opt     string
		flags   []string
		warning string
		err     string
	}{
		{opt: "", flags: nil},
		{opt: "0", flags: []string{"-O0"}},
		{opt: "1", flags: []string{"-O1"}},
		{opt: "2", flags: []string{"-O2"}},
		{opt: "3", flags: []string{"-O3"}},
		{opt: "s", flags: []string{"-Os"}},
		{opt: "z", flags: []string{"-Oz"}},
		{opt: "g", flags: []string{"-Og"}},
		{
			opt:     "-O2",
			flags:   []string{"-O2"},
			warning: `opt "-O2" uses the old format; change it to "opt: 2"`,
		},
		{
			opt:     "-O",
			flags:   []string{"-O"},
			warning: `opt "-O" uses the old format; change it to "opt: 1"`,
		},
		{
			opt:     "-O2 -flto",
			flags:   []string{"-O2", "-flto"},
			warning: `opt "-O2 -flto" uses the old format; change it to "opt: 2" and move "-flto" to cflags (compiler) or ldflags (linker)`,
		},
		{
			opt:     "-O1 -O3",
			flags:   []string{"-O1", "-O3"},
			warning: `opt "-O1 -O3" uses the old format; change it to "opt: 3"`,
		},
		{
			opt:     "-Ofast",
			flags:   []string{"-Ofast"},
			warning: `opt "-Ofast" uses the old format and has no accepted level; set opt to 0, 1, 2, 3, s, z or g and move the other flags to cflags (compiler) or ldflags (linker)`,
		},
		{
			opt:     "-flto",
			flags:   []string{"-flto"},
			warning: `opt "-flto" uses the old format and has no accepted level; set opt to 0, 1, 2, 3, s, z or g and move the other flags to cflags (compiler) or ldflags (linker)`,
		},
		{opt: "4", err: `opt "4" is not an accepted level; use 0, 1, 2, 3, s, z or g`},
		{opt: "fast", err: `opt "fast" is not an accepted level; use 0, 1, 2, 3, s, z or g`},
		{opt: "02", err: `opt "02" is not an accepted level; use 0, 1, 2, 3, s, z or g`},
		{opt: "S", err: `opt "S" is not an accepted level; use 0, 1, 2, 3, s, z or g`},
	}

	for _, tt := range tests {
		flags, warning, err := parseOpt(tt.opt)

		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}

		if gotErr != tt.err {
			t.Errorf("parseOpt(%q) error = %q, want %q", tt.opt, gotErr, tt.err)
		}
		if !slices.Equal(flags, tt.flags) {
			t.Errorf("parseOpt(%q) flags = %q, want %q", tt.opt, flags, tt.flags)
		}
		if warning != tt.warning {
			t.Errorf("parseOpt(%q) warning = %q, want %q", tt.opt, warning, tt.warning)
		}
	}
}

func TestLoadOpt(t *testing.T) {
	tests := []struct {
		opt     string
		flags   []string
		warning string
		err     string
	}{
		{opt: "2", flags: []string{"-O2"}},
		{opt: `"2"`, flags: []string{"-O2"}},
		{opt: "s", flags: []string{"-Os"}},
		{
			opt:     "-O2 -flto",
			flags:   []string{"-O2", "-flto"},
			warning: `target "game": opt "-O2 -flto" uses the old format; change it to "opt: 2" and move "-flto" to cflags (compiler) or ldflags (linker)`,
		},
		{opt: "02", err: `target "game": opt "02" is not an accepted level; use 0, 1, 2, 3, s, z or g`},
	}

	for _, tt := range tests {
		path := writeConfig(t, `project: t
targets:
  - name: game
    type: ee
    sources: [src/main.c]
    opt: `+tt.opt+`
`)

		cfg, warnings, err := LoadWithWarnings(path)

		if tt.err != "" {
			if err == nil || err.Error() != path+": "+tt.err {
				t.Errorf("opt: %s: error = %v, want %q", tt.opt, err, path+": "+tt.err)
			}
			continue
		}

		if err != nil {
			t.Errorf("opt: %s: %v", tt.opt, err)
			continue
		}

		var want []string
		if tt.warning != "" {
			want = []string{path + ": " + tt.warning}
		}

		if !slices.Equal(warnings, want) {
			t.Errorf("opt: %s: warnings = %q, want %q", tt.opt, warnings, want)
		}
		if got := cfg.Targets[0].OptFlags(); !slices.Equal(got, tt.flags) {
			t.Errorf("opt: %s: OptFlags() = %q, want %q", tt.opt, got, tt.flags)
		}
	}
}
