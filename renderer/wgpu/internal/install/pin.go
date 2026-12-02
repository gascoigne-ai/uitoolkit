// Package install finds the pinned wgpu-native shared library for the wgpu
// renderer, and downloads it into the user's data directory when it is not
// there. The pin file in this directory is the one source of the release and of
// the sha256 of each archive: the Makefile and the fetch command read it too.
// The package imports only the standard library, so what runs at start-up with
// the network is small enough to read.
package install

import (
	_ "embed"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

//go:embed wgpu-native.pin
var pinFile []byte

// Digest is a sha256 sum.
type Digest [sha256Size]byte

const sha256Size = 32

// String is the digest in lower case hex.
func (digest Digest) String() string { return hex.EncodeToString(digest[:]) }

// Pin is the release of wgpu-native the renderer is written against and the
// sha256 of each archive of it.
type Pin struct {
	// Version is the release tag, such as "v29.0.1.1".
	Version string
	// Digests is the sha256 of each archive by its name on the release page.
	Digests map[string]Digest
}

var (
	versionPattern = regexp.MustCompile(`^v[0-9]+(\.[0-9]+)*$`)
	archivePattern = regexp.MustCompile(`^[A-Za-z0-9._-]+\.zip$`)
)

// ParsePin reads a pin file: blank lines and lines that start with # are
// skipped; "version <tag>" names the release once, and "sha256 <archive> <hex>"
// pins one archive. The "webgpu-headers" line belongs to the Makefile and is
// ignored. Anything else is an error, for the file feeds a download.
func ParsePin(data []byte) (Pin, error) {
	pin := Pin{Digests: map[string]Digest{}}
	for number, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if err := pin.add(fields); err != nil {
			return Pin{}, fmt.Errorf("pin line %d: %w", number+1, err)
		}
	}
	if pin.Version == "" {
		return Pin{}, fmt.Errorf("pin has no version line")
	}
	return pin, nil
}

// add takes one line of fields into the pin.
func (pin *Pin) add(fields []string) error {
	switch fields[0] {
	case "webgpu-headers":
		return nil
	case "version":
		return pin.addVersion(fields)
	case "sha256":
		return pin.addDigest(fields)
	}
	return fmt.Errorf("unknown key %q", fields[0])
}

func (pin *Pin) addVersion(fields []string) error {
	if len(fields) != 2 || !versionPattern.MatchString(fields[1]) {
		return fmt.Errorf("version wants one tag such as v1.2.3, got %q", fields[1:])
	}
	if pin.Version != "" {
		return fmt.Errorf("version twice")
	}
	pin.Version = fields[1]
	return nil
}

func (pin *Pin) addDigest(fields []string) error {
	if len(fields) != 3 {
		return fmt.Errorf("sha256 wants 2 fields, an archive and a hash, got %d", len(fields)-1)
	}
	archive := fields[1]
	if !archivePattern.MatchString(archive) {
		return fmt.Errorf("archive name %q is not a .zip file name", archive)
	}
	if _, twice := pin.Digests[archive]; twice {
		return fmt.Errorf("archive %s twice", archive)
	}
	var digest Digest
	if len(fields[2]) != 2*sha256Size {
		return fmt.Errorf("hash of %s is not 64 hex digits", archive)
	}
	if _, err := hex.Decode(digest[:], []byte(fields[2])); err != nil {
		return fmt.Errorf("hash of %s is not 64 hex digits: %w", archive, err)
	}
	pin.Digests[archive] = digest
	return nil
}

// Pinned is the pin file this package embeds. It is parsed on each call; a
// pin that does not parse is a build mistake the tests catch, so it panics.
func Pinned() Pin {
	pin, err := ParsePin(pinFile)
	if err != nil {
		panic(fmt.Sprintf("embedded wgpu-native.pin: %v", err))
	}
	return pin
}
