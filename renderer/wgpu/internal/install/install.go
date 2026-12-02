package install

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const (
	// DefaultBaseURL is where the releases of wgpu-native are published; the
	// archive is at <base>/<version>/<archive>.
	DefaultBaseURL = "https://github.com/gfx-rs/wgpu-native/releases/download"
	// defaultMaxBytes caps the archive and the library inside it. The release
	// archive is about 15 MB, so the cap stops a hostile server, not a release.
	defaultMaxBytes = 256 << 20
	// libraryMode is the mode of the installed file, which dlopen maps.
	libraryMode = 0o755
)

// Installer finds and downloads one release of wgpu-native into Dir. Its fields
// are what a test points elsewhere; Default has the real ones.
type Installer struct {
	// Pin is the release and the sha256 of its archives.
	Pin Pin
	// OS and Arch are the platform the library is for, in GOOS and GOARCH names.
	OS, Arch string
	// Dir holds every installed version: <Dir>/<version>/<os>-<arch>/lib/<file>.
	// Versions that are not pinned any more stay; the code never deletes one.
	Dir string
	// BaseURL is where the archives are, without the version.
	BaseURL string
	// Client makes the request; nil is http.DefaultClient. No timeout is set on
	// it: the context of Ensure bounds the download.
	Client *http.Client
	// Progress receives one line at a time and no carriage returns, for it is a
	// log and not a terminal; nil discards.
	Progress io.Writer

	// maxArchive and maxLibrary cap the download and the library inside it;
	// zero is defaultMaxBytes. Tests lower them.
	maxArchive, maxLibrary int64
}

// Default is the Installer of the platform the program runs on: the embedded
// pin, the data directory of the user and the GitHub release URL, with progress
// on standard output. An unpinned platform and a missing home directory are
// errors.
func Default() (Installer, error) {
	return defaultFor(runtime.GOOS, runtime.GOARCH, os.Getenv)
}

func defaultFor(goos, goarch string, getenv func(string) string) (Installer, error) {
	installer := Installer{Pin: Pinned(), OS: goos, Arch: goarch, BaseURL: DefaultBaseURL, Progress: os.Stdout}
	if _, err := installer.target(); err != nil {
		return Installer{}, err
	}
	dir, err := dataDir(goos, getenv)
	if err != nil {
		return Installer{}, err
	}
	installer.Dir = dir
	return installer, nil
}

// dataDir is the directory of all installed releases: the user's data
// directory (XDG_DATA_HOME if absolute, else ~/.local/share; on macOS
// ~/Library/Application Support) and uitoolkit/wgpu-native below it. It is
// data, not cache: the library is needed to run, and a program that cleans
// caches must not take the next start offline.
func dataDir(goos string, getenv func(string) string) (string, error) {
	home := getenv("HOME")
	if !filepath.IsAbs(home) {
		return "", fmt.Errorf("no absolute HOME to place the wgpu-native install in (HOME=%q): give LibraryPath or UITOOLKIT_WGPU_LIB", home)
	}
	var base string
	switch goos {
	case "darwin":
		base = filepath.Join(home, "Library", "Application Support")
	case "linux":
		base = getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(base) {
			base = filepath.Join(home, ".local", "share")
		}
	default:
		return "", fmt.Errorf("no data directory for %s: %w", goos, errors.ErrUnsupported)
	}
	return filepath.Join(base, "uitoolkit", "wgpu-native"), nil
}

// target is the row of the installer's platform.
func (installer Installer) target() (target, error) {
	index := slices.IndexFunc(targets, func(row target) bool { return row.os == installer.OS && row.arch == installer.Arch })
	if index < 0 {
		return target{}, fmt.Errorf("no wgpu-native release is pinned for %s-%s; give its path with LibraryPath or UITOOLKIT_WGPU_LIB: %w",
			installer.OS, installer.Arch, errors.ErrUnsupported)
	}
	return targets[index], nil
}

// root is the directory of this version and platform.
func (installer Installer) root() string {
	return filepath.Join(installer.Dir, installer.Pin.Version, installer.OS+"-"+installer.Arch)
}

// path is where the library is, or would be, installed.
func (installer Installer) path() (string, error) {
	row, err := installer.target()
	if err != nil {
		return "", err
	}
	return filepath.Join(installer.root(), "lib", row.library), nil
}

// Installed is the path of the library and true when it is installed. It makes
// no request.
func (installer Installer) Installed() (string, bool, error) {
	path, err := installer.path()
	if err != nil {
		return "", false, err
	}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return path, false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("look for the installed wgpu-native: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", false, fmt.Errorf("installed wgpu-native %s is not a regular file", path)
	}
	return path, true, nil
}

// Ensure is the path of the installed library, which it downloads first when
// it is not there. The archive is checked against the sha256 of the pin before
// anything of it is read, only the library is taken out of it, and the file
// appears in one rename, so a failure leaves nothing behind that a later call
// would take for an install. A failed download is an error; there is no
// fallback to another library.
func (installer Installer) Ensure(ctx context.Context) (string, error) {
	path, installed, err := installer.Installed()
	if err != nil || installed {
		return path, err
	}
	row, _ := installer.target() // Installed found it
	libraryDir := filepath.Dir(path)
	if err := os.MkdirAll(libraryDir, 0o755); err != nil {
		return "", fmt.Errorf("install wgpu-native: %w", err)
	}
	archive, err := installer.download(ctx, row, installer.root())
	if archive != "" {
		defer os.Remove(archive)
	}
	if err != nil {
		return "", err
	}
	if err := installer.extract(archive, row.library, path); err != nil {
		return "", fmt.Errorf("install wgpu-native %s from %s: %w", installer.Pin.Version, row.archive, err)
	}
	installer.say("installed %s", path)
	return path, nil
}

func (installer Installer) say(format string, arguments ...any) {
	if installer.Progress == nil {
		return
	}
	fmt.Fprintf(installer.Progress, "wgpu-native %s: %s\n", installer.Pin.Version, fmt.Sprintf(format, arguments...))
}

func (installer Installer) archiveCap() int64 { return capOr(installer.maxArchive) }
func (installer Installer) libraryCap() int64 { return capOr(installer.maxLibrary) }

func capOr(limit int64) int64 {
	if limit > 0 {
		return limit
	}
	return defaultMaxBytes
}

// download fetches the archive of row into a temporary file in dir and checks
// its sha256. It returns the file's path, set also on an error after the file
// exists, so the caller removes it.
func (installer Installer) download(ctx context.Context, row target, dir string) (string, error) {
	url := installer.BaseURL + "/" + installer.Pin.Version + "/" + row.archive
	want, ok := installer.Pin.Digests[row.archive]
	if !ok {
		return "", fmt.Errorf("the pin has no sha256 of %s", row.archive)
	}
	installer.say("downloading %s", url)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("download wgpu-native: %w", err)
	}
	client := installer.Client
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("download wgpu-native: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: %s", url, response.Status)
	}
	if response.ContentLength > installer.archiveCap() {
		return "", fmt.Errorf("download %s: %d bytes is over the cap of %d", url, response.ContentLength, installer.archiveCap())
	}
	file, err := os.CreateTemp(dir, "download-*.zip")
	if err != nil {
		return "", fmt.Errorf("download wgpu-native: %w", err)
	}
	sum := sha256.New()
	counter := &progressWriter{say: installer.say, total: response.ContentLength}
	written, copyErr := io.Copy(io.MultiWriter(file, sum, counter), io.LimitReader(response.Body, installer.archiveCap()+1))
	if err := errors.Join(copyErr, file.Close()); err != nil {
		return file.Name(), fmt.Errorf("download %s: %w", url, err)
	}
	if written > installer.archiveCap() {
		return file.Name(), fmt.Errorf("download %s: more than the cap of %d bytes", url, installer.archiveCap())
	}
	if response.ContentLength >= 0 && written != response.ContentLength {
		return file.Name(), fmt.Errorf("download %s: got %d of %d bytes", url, written, response.ContentLength)
	}
	var got Digest
	sum.Sum(got[:0])
	if got != want {
		return file.Name(), fmt.Errorf("download %s: sha256 is %s, the pin says %s: nothing was installed", url, got, want)
	}
	installer.say("sha256 ok %s", got)
	return file.Name(), nil
}

// extract writes the one entry lib/<library> of the zip at archive to path. No
// other entry is read, and no entry name is used as a path.
func (installer Installer) extract(archive, library, path string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	return installer.writeEntry(&reader.Reader, "lib/"+library, path)
}

// bundleNames are the entries taken out of the archive for the build: the
// headers the layout table and the Go mirrors are checked against, the library
// and the tag of the commit it was built from. Entry names are only looked up
// here; no name of the archive is ever joined to a path.
func bundleNames(library string) []string {
	return []string{
		"include/webgpu/webgpu.h",
		"include/webgpu/wgpu.h",
		"lib/" + library,
		"wgpu-native-meta/wgpu-native-git-tag",
	}
}

// Fetch downloads the archive, checks it against the pin and unpacks bundleNames
// into <Dir>/<version>/<os>-<arch>, which replaces an earlier unpack only when
// every entry was written; it returns that directory. It is what `make
// wgpu-native` runs, and it downloads even when the library is installed.
func (installer Installer) Fetch(ctx context.Context) (string, error) {
	row, err := installer.target()
	if err != nil {
		return "", err
	}
	root := installer.root()
	versionDir := filepath.Dir(root)
	if err := os.MkdirAll(versionDir, 0o755); err != nil {
		return "", fmt.Errorf("fetch wgpu-native: %w", err)
	}
	staging, err := os.MkdirTemp(versionDir, "unpack-*")
	if err != nil {
		return "", fmt.Errorf("fetch wgpu-native: %w", err)
	}
	defer os.RemoveAll(staging)
	archive, err := installer.download(ctx, row, staging)
	if err != nil {
		return "", err
	}
	tree := filepath.Join(staging, "tree")
	if err := installer.unpack(archive, row.library, tree); err != nil {
		return "", fmt.Errorf("fetch wgpu-native %s from %s: %w", installer.Pin.Version, row.archive, err)
	}
	if err := os.RemoveAll(root); err != nil {
		return "", fmt.Errorf("fetch wgpu-native: %w", err)
	}
	if err := os.Rename(tree, root); err != nil {
		return "", fmt.Errorf("fetch wgpu-native: %w", err)
	}
	installer.say("unpacked into %s", root)
	return root, nil
}

// unpack writes every entry of bundleNames under tree.
func (installer Installer) unpack(archive, library, tree string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, name := range bundleNames(library) {
		path := filepath.Join(tree, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := installer.writeEntry(&reader.Reader, name, path); err != nil {
			return err
		}
	}
	return nil
}

// writeEntry copies the regular file entry name of reader to path through a
// temporary file next to it, with the library's mode for lib/ and 0644 else.
func (installer Installer) writeEntry(reader *zip.Reader, name, path string) error {
	index := slices.IndexFunc(reader.File, func(entry *zip.File) bool { return entry.Name == name })
	if index < 0 {
		return fmt.Errorf("the archive has no %s", name)
	}
	entry := reader.File[index]
	if !entry.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", name)
	}
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	staged, err := os.CreateTemp(filepath.Dir(path), "install-*")
	if err != nil {
		return err
	}
	// After the rename the name is gone and Remove fails, as it should.
	defer os.Remove(staged.Name())
	mode := os.FileMode(0o644)
	if strings.HasPrefix(name, "lib/") {
		mode = libraryMode
	}
	written, copyErr := io.Copy(staged, io.LimitReader(source, installer.libraryCap()+1))
	if err := errors.Join(copyErr, staged.Chmod(mode), staged.Close()); err != nil {
		return err
	}
	if written > installer.libraryCap() {
		return fmt.Errorf("%s is more than the cap of %d bytes", name, installer.libraryCap())
	}
	return os.Rename(staged.Name(), path)
}
