package update

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyLayer_RefusesDownloadWithWrongHash(t *testing.T) {
	root := t.TempDir()
	mustApply(t, root, "sdk-core", map[string]string{"packages/core/a.h": "a"})

	replaced := serve(t, map[string]string{"packages/core/a.h": "tampered", "packages/core/evil.h": "x"})
	asset := replaced.asset(t)
	asset.Digest = digestOf([]byte("the archive that the release published"))

	err := applyLayer(root, "sdk-core", asset)
	if err == nil || !strings.Contains(err.Error(), "failed verification") {
		t.Fatalf("applyLayer = %v, want a verification failure", err)
	}
	if read(t, root, "packages/core/a.h") != "a" || exists(root, "packages/core/evil.h") {
		t.Error("a download with the wrong hash changed the install")
	}
	if exists(root, ".update-staging/sdk-core") {
		t.Error("a download with the wrong hash was unpacked")
	}
}

func TestApplyLayer_RefusesAssetWithoutHash(t *testing.T) {
	for _, digest := range []string{"", "sha256:", "sha256:abc", "md5:d41d8cd98f00b204e9800998ecf8427e", "sha256:" + strings.Repeat("z", 64)} {
		root := t.TempDir()
		requested := false
		layer := serve(t, map[string]string{"packages/core/a.h": "a"})
		asset := layer.asset(t)
		asset.Digest = digest
		layer.onRequest = func() { requested = true }

		if err := applyLayer(root, "sdk-core", asset); err == nil {
			t.Errorf("digest %q: applyLayer succeeded, want it refused", digest)
		}
		if requested {
			t.Errorf("digest %q: the asset was downloaded although it cannot be verified", digest)
		}
		if exists(root, "packages/core/a.h") {
			t.Errorf("digest %q: an unverified asset was installed", digest)
		}
	}
}

func TestExpectedSHA256_AcceptsUpperCase(t *testing.T) {
	want := strings.TrimPrefix(digestOf([]byte("x")), sha256Prefix)
	asset := releaseAsset{Name: "a.zip", Digest: "SHA256:" + strings.ToUpper(want)}
	if got, err := asset.expectedSHA256(); err != nil || got != want {
		t.Errorf("expectedSHA256 = %q, %v, want %q", got, err, want)
	}
}

func TestDownloadToFile_VerifiesHash(t *testing.T) {
	dir := t.TempDir()
	binary := serve(t, nil)
	binary.raw = []byte("new ps2build executable")

	good := filepath.Join(dir, "good")
	if err := downloadToFile("ps2build", binary.asset(t), good); err != nil {
		t.Fatalf("downloadToFile with the right hash: %v", err)
	}
	if data, _ := os.ReadFile(good); string(data) != "new ps2build executable" {
		t.Errorf("downloaded file = %q", data)
	}

	wrong := binary.asset(t)
	wrong.Digest = digestOf([]byte("another executable"))
	if err := downloadToFile("ps2build", wrong, filepath.Join(dir, "bad")); err == nil {
		t.Error("downloadToFile succeeded with the wrong hash")
	}
}

func TestLatestFromManifest_CarriesHash(t *testing.T) {
	manifestOnce.Do(func() {})
	previous := manifestData
	t.Cleanup(func() { manifestData = previous })

	var withHashes, withoutHashes manifestEntry
	body := `{"tag":"v1","assets":[{"name":"a.zip","url":"u","sha256":"abc"}]}`
	if err := json.Unmarshal([]byte(body), &withHashes); err != nil {
		t.Fatal(err)
	}
	body = `{"tag":"v1","assets":[{"name":"a.zip","url":"u","sha256":"abc"},{"name":"b.zip","url":"u"}]}`
	if err := json.Unmarshal([]byte(body), &withoutHashes); err != nil {
		t.Fatal(err)
	}
	manifestData = manifestFile{Version: 1, Components: map[string]manifestEntry{"sdk-core": withHashes, "ogg": withoutHashes}}

	rel, ok := latestFromManifest("ps2build/sdk-core")
	if !ok || len(rel.Assets) != 1 || rel.Assets[0].Digest != "sha256:abc" {
		t.Errorf("latestFromManifest(sdk-core) = %+v, %v", rel, ok)
	}
	if _, ok := latestFromManifest("ps2build/ogg"); ok {
		t.Error("a manifest entry with an asset that has no hash was used")
	}
}

func TestApplySDKTier_BadSecondArchiveChangesNothing(t *testing.T) {
	root := t.TempDir()
	gcc := serve(t, map[string]string{"packages/core/g.h": "new"})
	llvm := serve(t, map[string]string{"packages-llvm/core/l.h": "new"})
	gccAsset, llvmAsset := gcc.asset(t), llvm.asset(t)
	gccAsset.Name, llvmAsset.Name = "sdk-core-v2-gcc.zip", "sdk-core-v2-llvm.zip"
	llvmAsset.Digest = digestOf([]byte("another archive"))
	llvmAsset.FromManifest = true
	rel := releaseInfo{TagName: "v2", Assets: []releaseAsset{gccAsset, llvmAsset}}
	c := component{Name: "sdk-core", AssetPrefix: "sdk-core-", AssetSuffix: ".zip", Tier: "core"}

	err := applySDKTier(root, c, rel)
	if err == nil || !strings.Contains(err.Error(), "the release manifest lists") {
		t.Fatalf("applySDKTier = %v, want a verification failure that names the manifest", err)
	}
	if exists(root, "packages/core/g.h") || exists(root, "packages-llvm/core/l.h") {
		t.Error("a tier with one bad archive was partly installed")
	}
}
