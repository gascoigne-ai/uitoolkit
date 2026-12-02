package install

import (
	"strings"
	"testing"
)

const (
	hashA = "95a4d90c071005a98d03eab348beaa6b07e16eb00d1dcdb9f8348f75eb97ec5a"
	hashB = "015fcdf1dbae82e614a783cc38017e5399ae0927a889fe9b69c9b664bc61b47a"
)

func TestParsePin(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		archive string
		wantErr string
	}{
		{name: "valid", input: "version v1.2.3\nsha256 a.zip " + hashA + "\n", version: "v1.2.3", archive: "a.zip"},
		{name: "comments and blank lines", input: "# note\n\nversion v1\n\n# more\nsha256 a.zip " + hashA + "\n", version: "v1", archive: "a.zip"},
		{name: "headers key ignored", input: "version v1\nwebgpu-headers 673658bc2bd70ec39fc55ebe6bb0173cf6d0a603\nsha256 a.zip " + hashA + "\n", version: "v1", archive: "a.zip"},
		{name: "no version", input: "sha256 a.zip " + hashA + "\n", wantErr: "no version"},
		{name: "two versions", input: "version v1\nversion v2\n", wantErr: "version twice"},
		{name: "bad version", input: "version 1.2\n", wantErr: "version"},
		{name: "version with path", input: "version v1/../x\n", wantErr: "version"},
		{name: "duplicate archive", input: "version v1\nsha256 a.zip " + hashA + "\nsha256 a.zip " + hashB + "\n", wantErr: "twice"},
		{name: "unknown key", input: "version v1\nmd5 a.zip " + hashA + "\n", wantErr: "unknown key"},
		{name: "short hash", input: "version v1\nsha256 a.zip abcd\n", wantErr: "64 hex"},
		{name: "non hex hash", input: "version v1\nsha256 a.zip " + strings.Repeat("z", 64) + "\n", wantErr: "64 hex"},
		{name: "archive with slash", input: "version v1\nsha256 ../a.zip " + hashA + "\n", wantErr: "archive name"},
		{name: "archive not zip", input: "version v1\nsha256 a.tar " + hashA + "\n", wantErr: "archive name"},
		{name: "missing fields", input: "version v1\nsha256 a.zip\n", wantErr: "fields"},
		{name: "garbage", input: "\x00\xff garbage", wantErr: "unknown key"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pin, err := ParsePin([]byte(test.input))
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if pin.Version != test.version {
				t.Errorf("version = %q, want %q", pin.Version, test.version)
			}
			if _, ok := pin.Digests[test.archive]; !ok {
				t.Errorf("no digest of %s in %v", test.archive, pin.Digests)
			}
		})
	}
}

func TestParsePinReadsTheDigestBytes(t *testing.T) {
	pin, err := ParsePin([]byte("version v1\nsha256 a.zip " + hashA + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := pin.Digests["a.zip"].String(); got != hashA {
		t.Errorf("digest = %s, want %s", got, hashA)
	}
}

func TestEveryTargetIsPinned(t *testing.T) {
	pin := Pinned()
	if pin.Version == "" {
		t.Fatal("the embedded pin has no version")
	}
	for _, target := range targets {
		if _, ok := pin.Digests[target.archive]; !ok {
			t.Errorf("%s-%s: archive %s has no digest in the pin", target.os, target.arch, target.archive)
		}
	}
}

func FuzzParsePin(f *testing.F) {
	f.Add([]byte("version v1\nsha256 a.zip " + hashA + "\n"))
	f.Add([]byte("# c\nwebgpu-headers x\n"))
	f.Add([]byte{0, 1, 2})
	f.Fuzz(func(t *testing.T, data []byte) {
		pin, err := ParsePin(data)
		if err != nil {
			return
		}
		if pin.Version == "" {
			t.Error("a pin without a version parsed")
		}
	})
}
