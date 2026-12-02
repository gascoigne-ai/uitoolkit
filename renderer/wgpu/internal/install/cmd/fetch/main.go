// Command fetch downloads the pinned wgpu-native release for one platform,
// checks its sha256 against the pin and unpacks the headers, the library and
// the git tag into <dir>/<version>/<os>-<arch>. `make wgpu-native` runs it; the
// Makefile reads the headers and the library from there. It replaces a shell
// script, so a build needs no curl, unzip or sha256sum.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/install"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "fetch:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, output io.Writer) error {
	flags := flag.NewFlagSet("fetch", flag.ContinueOnError)
	flags.SetOutput(output)
	dir := flags.String("dir", "", "absolute cache `directory` that holds <version>/<os>-<arch>")
	goos := flags.String("os", runtime.GOOS, "target GOOS")
	goarch := flags.String("arch", runtime.GOARCH, "target GOARCH")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *dir == "" {
		return fmt.Errorf("-dir is required")
	}
	if !filepath.IsAbs(*dir) {
		return fmt.Errorf("-dir %q is not absolute", *dir)
	}
	installer := install.Installer{
		Pin: install.Pinned(), OS: *goos, Arch: *goarch, Dir: *dir,
		BaseURL: install.DefaultBaseURL, Progress: output,
	}
	_, err := installer.Fetch(ctx)
	return err
}
