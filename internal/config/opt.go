package config

import (
	"fmt"
	"strings"
)

// optLevels maps each accepted opt value to its compiler flag.
var optLevels = map[string]string{
	"0": "-O0",
	"1": "-O1",
	"2": "-O2",
	"3": "-O3",
	"s": "-Os",
	"z": "-Oz",
	"g": "-Og",
}

const optLevelList = "0, 1, 2, 3, s, z or g"

// OptFlags returns the compiler flags for the opt value of t.
func (t Target) OptFlags() []string {
	flags, _, _ := parseOpt(t.Opt)
	return flags
}

// parseOpt converts an opt value to compiler flags. The warning is not empty for a value in the old format.
func parseOpt(opt string) (flags []string, warning string, err error) {
	if opt == "" {
		return nil, "", nil
	}

	if flag, ok := optLevels[opt]; ok {
		return []string{flag}, "", nil
	}

	if !strings.HasPrefix(opt, "-") {
		return nil, "", fmt.Errorf("opt %q is not an accepted level; use %s", opt, optLevelList)
	}

	flags = strings.Fields(opt)

	level, others := splitOldOpt(flags)

	switch {
	case level == "":
		warning = fmt.Sprintf("opt %q uses the old format and has no accepted level; set opt to %s and move the other flags to cflags (compiler) or ldflags (linker)", opt, optLevelList)
	case len(others) == 0:
		warning = fmt.Sprintf("opt %q uses the old format; change it to \"opt: %s\"", opt, level)
	default:
		warning = fmt.Sprintf("opt %q uses the old format; change it to \"opt: %s\" and move %q to cflags (compiler) or ldflags (linker)", opt, level, strings.Join(others, " "))
	}

	return flags, warning, nil
}

// splitOldOpt returns the level of the last accepted -O flag and the flags that are not accepted -O flags.
func splitOldOpt(flags []string) (level string, others []string) {
	for _, f := range flags {
		l, ok := oldOptLevel(f)
		if !ok {
			others = append(others, f)
			continue
		}

		level = l
	}

	return level, others
}

// oldOptLevel returns the opt level for an old -O flag. A bare -O is level 1.
func oldOptLevel(flag string) (string, bool) {
	l, ok := strings.CutPrefix(flag, "-O")
	if !ok {
		return "", false
	}

	if l == "" {
		return "1", true
	}

	_, ok = optLevels[l]
	return l, ok
}
