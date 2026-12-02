package install

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const (
	testVersion = "v9.8.7"
	testArchive = "wgpu-linux-x86_64-release.zip"
	testLibrary = "libwgpu_native.so"
)

// libraryBytes stands for the shared library; the installer never runs it.
var libraryBytes = []byte("\x7fELF not a real library, only bytes the installer copies")

// archiveEntries are the names of a real release archive, from unzip -Z1 of
// the one the Makefile fetches; directories end in a slash.
func archiveEntries(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("testdata/wgpu-linux-x86_64-release.entries")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(data))
}

// buildZip is a zip with the entries of a release, the library entry holding
// content, plus the extra entries.
func buildZip(t *testing.T, content []byte, extra map[string][]byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, name := range archiveEntries(t) {
		body := []byte("body of " + name)
		if name == "lib/"+testLibrary {
			body = content
		}
		if strings.HasSuffix(name, "/") {
			body = nil
		}
		add(t, writer, name, body)
	}
	for name, body := range extra {
		add(t, writer, name, body)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func add(t *testing.T, writer *zip.Writer, name string, body []byte) {
	t.Helper()
	entry, err := writer.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(body); err != nil {
		t.Fatal(err)
	}
}

// release is a fake download server and an Installer pointed at it.
type release struct {
	installer Installer
	requests  atomic.Int32
	progress  *bytes.Buffer
	dir       string
	server    *httptest.Server
}

// newRelease serves archive at /<version>/<archive> with handler's answer; a
// nil handler serves the bytes. The pin holds the digest of pinned.
func newRelease(t *testing.T, pinned []byte, handler func(http.ResponseWriter, *http.Request)) *release {
	t.Helper()
	fake := &release{progress: &bytes.Buffer{}, dir: filepath.Join(t.TempDir(), "install")}
	fake.server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		fake.requests.Add(1)
		if handler != nil {
			handler(writer, request)
			return
		}
		if request.URL.Path != "/"+testVersion+"/"+testArchive {
			http.NotFound(writer, request)
			return
		}
		writer.Write(pinned)
	}))
	t.Cleanup(fake.server.Close)
	fake.installer = Installer{
		Pin:      Pin{Version: testVersion, Digests: map[string]Digest{testArchive: sha256.Sum256(pinned)}},
		OS:       "linux",
		Arch:     "amd64",
		Dir:      fake.dir,
		BaseURL:  fake.server.URL,
		Client:   fake.server.Client(),
		Progress: fake.progress,
	}
	return fake
}

func (fake *release) library() string {
	return filepath.Join(fake.dir, testVersion, "linux-amd64", "lib", testLibrary)
}

// files lists every file under root, to see what a failure left behind.
func files(t *testing.T, root string) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			found = append(found, path)
		}
		return err
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return found
}

func TestEnsureDownloadsVerifiesAndInstalls(t *testing.T) {
	fake := newRelease(t, buildZip(t, libraryBytes, nil), nil)
	path, err := fake.installer.Ensure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if path != fake.library() {
		t.Errorf("path = %s, want %s", path, fake.library())
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, libraryBytes) {
		t.Fatalf("installed bytes = %q, %v", got, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("mode = %v, %v, want 0755", info.Mode(), err)
	}
	if left := files(t, fake.dir); len(left) != 1 {
		t.Errorf("files left = %v, want only the library", left)
	}
	digest := fake.installer.Pin.Digests[testArchive].String()
	for _, want := range []string{
		"wgpu-native " + testVersion + ": downloading " + fake.server.URL + "/" + testVersion + "/" + testArchive + "\n",
		"wgpu-native " + testVersion + ": 100% of ",
		"wgpu-native " + testVersion + ": sha256 ok " + digest + "\n",
		"wgpu-native " + testVersion + ": installed " + path + "\n",
	} {
		if !strings.Contains(fake.progress.String(), want) {
			t.Errorf("progress lacks %q:\n%s", want, fake.progress)
		}
	}
	if strings.Contains(fake.progress.String(), "\r") {
		t.Errorf("progress has a carriage return")
	}
}

func TestEnsureTwiceMakesNoRequestAndNoOutput(t *testing.T) {
	fake := newRelease(t, buildZip(t, libraryBytes, nil), nil)
	if _, err := fake.installer.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	requests, output := fake.requests.Load(), fake.progress.Len()
	path, err := fake.installer.Ensure(context.Background())
	if err != nil || path != fake.library() {
		t.Fatalf("Ensure = %q, %v", path, err)
	}
	if fake.requests.Load() != requests || fake.progress.Len() != output {
		t.Errorf("second call: %d requests (was %d), %d bytes of output (was %d)",
			fake.requests.Load(), requests, fake.progress.Len(), output)
	}
	found, ok, err := fake.installer.Installed()
	if err != nil || !ok || found != path {
		t.Errorf("Installed = %q, %v, %v", found, ok, err)
	}
}

func TestInstalledIsFalseBeforeInstall(t *testing.T) {
	fake := newRelease(t, buildZip(t, libraryBytes, nil), nil)
	if path, ok, err := fake.installer.Installed(); ok || err != nil {
		t.Errorf("Installed = %q, %v, %v, want not installed", path, ok, err)
	}
}

func TestEnsureWithWrongHashInstallsNothing(t *testing.T) {
	fake := newRelease(t, buildZip(t, libraryBytes, nil), nil)
	fake.installer.Pin.Digests[testArchive] = sha256.Sum256([]byte("another archive"))
	_, err := fake.installer.Ensure(context.Background())
	if err == nil {
		t.Fatal("a wrong hash installed")
	}
	got := sha256.Sum256(buildZip(t, libraryBytes, nil))
	for _, want := range []string{Digest(got).String(), fake.installer.Pin.Digests[testArchive].String(), "nothing was installed"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	if left := files(t, fake.dir); len(left) != 0 {
		t.Errorf("files left: %v", left)
	}
	if strings.Contains(fake.progress.String(), "sha256 ok") {
		t.Errorf("progress says ok:\n%s", fake.progress)
	}
}

func TestEnsureBadDownloadsLeaveNoFile(t *testing.T) {
	good := buildZip(t, libraryBytes, nil)
	noLibrary := func() []byte {
		var buffer bytes.Buffer
		writer := zip.NewWriter(&buffer)
		add(t, writer, "include/webgpu/wgpu.h", []byte("x"))
		writer.Close()
		return buffer.Bytes()
	}()
	tests := []struct {
		name    string
		archive []byte
		handler func([]byte) func(http.ResponseWriter, *http.Request)
		small   func(*Installer)
	}{
		{name: "not found", archive: good, handler: func([]byte) func(http.ResponseWriter, *http.Request) {
			return func(writer http.ResponseWriter, _ *http.Request) { http.Error(writer, "gone", http.StatusNotFound) }
		}},
		{name: "truncated", archive: good, handler: func(archive []byte) func(http.ResponseWriter, *http.Request) {
			return func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Length", "100000")
				writer.Write(archive[:len(archive)/2])
			}
		}},
		{name: "length over the cap", archive: good, small: func(installer *Installer) { installer.maxArchive = 10 }},
		{name: "no length over the cap", archive: good, small: func(installer *Installer) { installer.maxArchive = 10 },
			handler: func(archive []byte) func(http.ResponseWriter, *http.Request) {
				return func(writer http.ResponseWriter, _ *http.Request) {
					writer.(http.Flusher).Flush() // chunked: no Content-Length
					writer.Write(archive)
				}
			}},
		{name: "no library entry", archive: noLibrary},
		{name: "library entry over the cap", archive: good, small: func(installer *Installer) { installer.maxLibrary = 8 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var handler func(http.ResponseWriter, *http.Request)
			if test.handler != nil {
				handler = test.handler(test.archive)
			}
			fake := newRelease(t, test.archive, handler)
			if test.small != nil {
				test.small(&fake.installer)
			}
			if _, err := fake.installer.Ensure(context.Background()); err == nil {
				t.Fatal("Ensure succeeded")
			}
			if left := files(t, fake.dir); len(left) != 0 {
				t.Errorf("files left: %v", left)
			}
		})
	}
}

// A zip entry's name is never a path: the installer takes the one entry it
// asks for by name and writes it where it chooses.
func TestEnsureIgnoresHostileEntryNames(t *testing.T) {
	archive := buildZip(t, libraryBytes, map[string][]byte{
		"../../evil": []byte("evil"), "/abs/evil": []byte("evil"), "lib/../../evil": []byte("evil"),
	})
	fake := newRelease(t, archive, nil)
	parent := filepath.Dir(fake.dir)
	if _, err := fake.installer.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, path := range files(t, parent) {
		if !strings.HasPrefix(path, fake.dir+string(filepath.Separator)) {
			t.Errorf("written outside Dir: %s", path)
		}
	}
	if left := files(t, fake.dir); len(left) != 1 {
		t.Errorf("files = %v, want only the library", left)
	}
	if _, err := os.Stat("/abs/evil"); err == nil {
		t.Error("an absolute entry was written")
	}
}

func TestEnsureOnAnUnpinnedPlatformMakesNoRequest(t *testing.T) {
	for _, platform := range [][2]string{{"windows", "amd64"}, {"darwin", "amd64"}} {
		t.Run(platform[0]+"-"+platform[1], func(t *testing.T) {
			fake := newRelease(t, buildZip(t, libraryBytes, nil), nil)
			fake.installer.OS, fake.installer.Arch = platform[0], platform[1]
			_, err := fake.installer.Ensure(context.Background())
			if !errors.Is(err, errors.ErrUnsupported) {
				t.Fatalf("error = %v, want ErrUnsupported", err)
			}
			want := "no wgpu-native release is pinned for " + platform[0] + "-" + platform[1]
			if !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "LibraryPath or UITOOLKIT_WGPU_LIB") {
				t.Errorf("error = %v", err)
			}
			if fake.requests.Load() != 0 {
				t.Errorf("%d requests", fake.requests.Load())
			}
		})
	}
}

func TestLibraryPathPerPlatform(t *testing.T) {
	tests := []struct{ os, arch, want string }{
		{"linux", "amd64", "/d/v1/linux-amd64/lib/libwgpu_native.so"},
		{"linux", "arm64", "/d/v1/linux-arm64/lib/libwgpu_native.so"},
		{"darwin", "arm64", "/d/v1/darwin-arm64/lib/libwgpu_native.dylib"},
	}
	for _, test := range tests {
		installer := Installer{Pin: Pin{Version: "v1"}, OS: test.os, Arch: test.arch, Dir: "/d"}
		got, err := installer.path()
		if err != nil || filepath.ToSlash(got) != test.want {
			t.Errorf("%s-%s: path = %q, %v, want %s", test.os, test.arch, got, err, test.want)
		}
	}
}

func TestDataDir(t *testing.T) {
	tests := []struct {
		name    string
		goos    string
		env     map[string]string
		want    string
		wantErr bool
	}{
		{name: "linux xdg", goos: "linux", env: map[string]string{"XDG_DATA_HOME": "/x/data", "HOME": "/h"}, want: "/x/data/uitoolkit/wgpu-native"},
		{name: "linux home", goos: "linux", env: map[string]string{"HOME": "/h"}, want: "/h/.local/share/uitoolkit/wgpu-native"},
		{name: "linux relative xdg ignored", goos: "linux", env: map[string]string{"XDG_DATA_HOME": "rel", "HOME": "/h"}, want: "/h/.local/share/uitoolkit/wgpu-native"},
		{name: "darwin", goos: "darwin", env: map[string]string{"HOME": "/Users/u", "XDG_DATA_HOME": "/ignored"}, want: "/Users/u/Library/Application Support/uitoolkit/wgpu-native"},
		{name: "no home", goos: "linux", env: map[string]string{}, wantErr: true},
		{name: "relative home", goos: "linux", env: map[string]string{"HOME": "h"}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := dataDir(test.goos, func(name string) string { return test.env[name] })
			if (err != nil) != test.wantErr || filepath.ToSlash(got) != test.want {
				t.Errorf("dataDir = %q, %v, want %q (error %v)", got, err, test.want, test.wantErr)
			}
		})
	}
}

func TestDefaultUsesTheHostPlatformAndTheEmbeddedPin(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", "")
	installer, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if installer.Pin.Version != Pinned().Version || installer.OS == "" || installer.BaseURL == "" || installer.Progress == nil {
		t.Errorf("Default = %+v", installer)
	}
}

// bundleFiles are what the Makefile reads from a fetched release, relative to
// <Dir>/<version>/<os>-<arch>.
var bundleFiles = []string{
	"include/webgpu/webgpu.h",
	"include/webgpu/wgpu.h",
	"lib/" + testLibrary,
	"wgpu-native-meta/wgpu-native-git-tag",
}

func TestFetchUnpacksHeadersLibraryAndTag(t *testing.T) {
	fake := newRelease(t, buildZip(t, libraryBytes, nil), nil)
	root, err := fake.installer.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(fake.dir, testVersion, "linux-amd64"); root != want {
		t.Errorf("root = %s, want %s", root, want)
	}
	for _, name := range bundleFiles {
		want := "body of " + name
		if name == "lib/"+testLibrary {
			want = string(libraryBytes)
		}
		got, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v, want %q", name, got, err, want)
		}
	}
	info, err := os.Stat(filepath.Join(root, "lib", testLibrary))
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("library mode = %v, %v, want 0755", info.Mode(), err)
	}
	if left := files(t, fake.dir); len(left) != len(bundleFiles) {
		t.Errorf("files = %v, want only %v", left, bundleFiles)
	}
	if !strings.Contains(fake.progress.String(), "unpacked into "+root+"\n") {
		t.Errorf("progress lacks the unpacked line:\n%s", fake.progress)
	}
}

func TestFetchReplacesAnEarlierUnpack(t *testing.T) {
	fake := newRelease(t, buildZip(t, libraryBytes, nil), nil)
	stale := filepath.Join(fake.dir, testVersion, "linux-amd64", "stale.txt")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := fake.installer.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a file of the earlier unpack is still there (stat: %v)", err)
	}
}

func TestFetchWithWrongHashInstallsNothing(t *testing.T) {
	fake := newRelease(t, buildZip(t, libraryBytes, nil), nil)
	fake.installer.Pin.Digests[testArchive] = sha256.Sum256([]byte("another archive"))
	if _, err := fake.installer.Fetch(context.Background()); err == nil || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("err = %v, want a sha256 refusal", err)
	}
	if left := files(t, fake.dir); len(left) != 0 {
		t.Errorf("files left = %v, want none", left)
	}
}

func TestFetchWithAMissingEntryFailsAndKeepsEarlierUnpack(t *testing.T) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, name := range bundleFiles[:3] { // no git tag
		add(t, writer, name, []byte("x"))
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	fake := newRelease(t, buffer.Bytes(), nil)
	_, err := fake.installer.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "wgpu-native-meta/wgpu-native-git-tag") {
		t.Fatalf("err = %v, want the missing entry named", err)
	}
	if left := files(t, fake.dir); len(left) != 0 {
		t.Errorf("files left = %v, want none", left)
	}
}
