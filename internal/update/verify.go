package update

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

const sha256Prefix = "sha256:"

// checkAssetURLs makes sure that each asset is a download of this release on github.com. The release manifest supplies
// both the URL and the SHA-256, so the SHA-256 alone does not show that `repo` published the file.
func (rel releaseInfo) checkAssetURLs(repo string) error {
	for _, a := range rel.Assets {
		want := fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", repo, rel.TagName, a.Name)
		if a.BrowserDownloadURL != want {
			return fmt.Errorf("refusing to download %s from %q: the release publishes it at %q", a.Name, a.BrowserDownloadURL, want)
		}
	}

	return nil
}

// expectedSHA256 returns the SHA-256 that the release publishes for the asset, as lowercase hex.
func (a releaseAsset) expectedSHA256() (string, error) {
	sum, ok := strings.CutPrefix(strings.ToLower(a.Digest), sha256Prefix)
	if !ok {
		return "", fmt.Errorf("the release publishes no SHA-256 for %s, so it cannot be verified", a.Name)
	}

	if raw, err := hex.DecodeString(sum); err != nil || len(raw) != sha256.Size {
		return "", fmt.Errorf("the release publishes a malformed SHA-256 for %s: %q", a.Name, a.Digest)
	}

	return sum, nil
}

// copyVerified copies `src` to `dst`. It fails if the copied bytes do not have the SHA-256 `want`.
func copyVerified(dst io.Writer, src io.Reader, asset releaseAsset, want string) error {
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(dst, hash), src); err != nil {
		return fmt.Errorf("saving download: %w", err)
	}

	got := hex.EncodeToString(hash.Sum(nil))
	if got != want {
		source := "release"
		if asset.FromManifest {
			source = "release manifest"
		}
		return fmt.Errorf("%s failed verification: the %s lists SHA-256 %s, the download has %s", asset.Name, source, want, got)
	}

	return nil
}

func reportVerified(label, sum string) {
	fmt.Fprintf(os.Stderr, "%s: verified sha256 %s\n", label, sum)
}
