package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ps2build/ps2build/internal/utils"
)

// versionSDK points the cli at an sdk root whose versions.yaml holds yaml, or none if yaml is empty, and sets the
// running executable's version to running.
func versionSDK(t *testing.T, running, yaml string) string {
	t.Helper()
	root := t.TempDir()
	if yaml != "" {
		if err := os.WriteFile(filepath.Join(root, "versions.yaml"), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(utils.SetSDKRootOverride(root))
	orig := version
	version = running
	t.Cleanup(func() { version = orig })
	return filepath.ToSlash(root)
}

const versionHeader = "ps2build v1.0.0\n" + thirdPartyNoticePointer

func TestVersion_MatchingTagHasNoNote(t *testing.T) {
	versionSDK(t, "v1.0.0", "components:\n    ps2build: v1.0.0\n    ninja: v1.13.2\n")
	out, errOut, err := runCLI(t, "version")
	if err != nil {
		t.Fatal(err)
	}
	want := versionHeader + "\nInstalled components:\n" +
		"  ninja     v1.13.2\n" +
		"  ps2build  v1.0.0\n"
	if out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if errOut != "" {
		t.Errorf("stderr = %q, want empty", errOut)
	}
}

func TestVersion_DifferentTagIsNoted(t *testing.T) {
	versionSDK(t, "v1.0.0-trial", "components:\n    ps2build: v2026.11.11\n    sdk-core: v2026.11.11\n    cmake: v1.0.0\n")
	out, errOut, err := runCLI(t, "version")
	if err != nil {
		t.Fatal(err)
	}
	want := "ps2build v1.0.0-trial\n" + thirdPartyNoticePointer + "\nInstalled components:\n" +
		"  cmake     v1.0.0\n" +
		"  ps2build  v2026.11.11  (recorded by the last update; this executable is v1.0.0-trial)\n" +
		"  sdk-core  v2026.11.11\n"
	if out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if errOut != "" {
		t.Errorf("stderr = %q, want empty", errOut)
	}
}

func TestVersion_DevBuildIsNoted(t *testing.T) {
	versionSDK(t, "dev", "components:\n    ps2build: v2026.11.11\n")
	out, _, err := runCLI(t, "version")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "  ps2build  v2026.11.11  (recorded by the last update; this executable is dev)\n") {
		t.Errorf("stdout = %q, want the ps2build row noted as differing from dev", out)
	}
}

func TestVersion_NoPS2BuildEntry(t *testing.T) {
	versionSDK(t, "v1.0.0", "components:\n    ninja: v1.13.2\n")
	out, errOut, err := runCLI(t, "version")
	if err != nil {
		t.Fatal(err)
	}
	want := versionHeader + "\nInstalled components:\n  ninja  v1.13.2\n"
	if out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if errOut != "" {
		t.Errorf("stderr = %q, want empty", errOut)
	}
}

func TestVersion_MissingVersionsYAML(t *testing.T) {
	root := versionSDK(t, "v1.0.0", "")
	out, errOut, err := runCLI(t, "version")
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if out != versionHeader {
		t.Errorf("stdout = %q, want %q", out, versionHeader)
	}
	want := "ps2build: no versions.yaml in " + root + "; no installed components recorded\n"
	if errOut != want {
		t.Errorf("stderr = %q, want %q", errOut, want)
	}
}

func TestVersion_UnreadableVersionsYAML(t *testing.T) {
	root := versionSDK(t, "v1.0.0", "components: [not, a, map\n")
	out, errOut, err := runCLI(t, "version")
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if out != versionHeader {
		t.Errorf("stdout = %q, want %q", out, versionHeader)
	}
	want := "ps2build: cannot read versions.yaml: parsing " + root + "/versions.yaml: "
	if !strings.HasPrefix(errOut, want) || strings.Count(errOut, "\n") != 1 {
		t.Errorf("stderr = %q, want one line starting %q", errOut, want)
	}
	if n := strings.Count(errOut, root); n != 1 {
		t.Errorf("stderr = %q names the sdk root %d times, want once", errOut, n)
	}
}

func TestVersion_VersionsYAMLNotAFile(t *testing.T) {
	root := versionSDK(t, "v1.0.0", "")
	if err := os.Mkdir(filepath.Join(root, "versions.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, errOut, err := runCLI(t, "version")
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if out != versionHeader {
		t.Errorf("stdout = %q, want %q", out, versionHeader)
	}
	if !strings.HasPrefix(errOut, "ps2build: cannot read versions.yaml: ") {
		t.Errorf("stderr = %q, want the cannot-read message", errOut)
	}
	if n := strings.Count(errOut, root); n != 1 {
		t.Errorf("stderr = %q names the sdk root %d times, want once", errOut, n)
	}
}
