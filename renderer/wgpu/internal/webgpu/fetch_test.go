//go:build darwin || linux

package webgpu

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFetchRefusesAnArchiveWithAnotherHash(t *testing.T) {
	cache := t.TempDir()
	version := pinnedVersion(t)
	download := filepath.Join(cache, version, "download")
	if err := os.MkdirAll(download, 0o700); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(download, "wgpu-linux-x86_64-release.zip")
	if err := os.WriteFile(archive, []byte("not the pinned bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	output, err := exec.Command("sh", "../../fetch-wgpu-native.sh", pinPath, cache, "linux", "amd64").CombinedOutput()

	if err == nil || !strings.Contains(string(output), "sha256 mismatch") {
		t.Errorf("fetch of a wrong archive: error %v, output %q; want a sha256 mismatch", err, output)
	}
	if _, err := os.Stat(filepath.Join(cache, version, "linux-amd64")); !os.IsNotExist(err) {
		t.Errorf("a refused archive was unpacked (stat: %v)", err)
	}
}
