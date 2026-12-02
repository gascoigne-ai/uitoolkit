// Command wgpu-embed is a program that draws with wgpu-native itself and has the
// toolkit draw a UI over what it drew: a turning triangle with a panel on it, shown
// twice to show both targets of the renderer. The UI is drawn into a texture of
// the program's (TextureTarget), which the program samples over the left half of
// its view, and into the right half of the view itself (ViewTarget with a
// viewport), where the renderer lays it over the triangle. The program is the
// one that translates the pointer for the UI (uiInput). It opens no window yet:
// it draws its frames into a texture and can write the last one as a PNG.
//
//	make wgpu-native
//	CGO_ENABLED=0 go run ./examples/wgpu-embed -lib .cache/wgpu-native/<version>/<os>-<arch>/lib/libwgpu_native.so -out frame.png
//
// The program's own binding of wgpu-native is binding.go, the least it needs to
// draw its triangle; a real program has its own. What it shows of the toolkit is
// app.frame in embed.go.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"os"
	"time"

	wgpurender "github.com/gascoigne-ai/uitoolkit/renderer/wgpu"
)

// installTimeout bounds the download of wgpu-native.
const installTimeout = 10 * time.Minute

// libraryVariable names the wgpu-native the program loads when no -lib does.
const libraryVariable = "UITOOLKIT_WGPU_LIB"

// settings are what the flags say.
type settings struct {
	frames int
	// out is where the last frame is written; empty writes nothing.
	out string
	// library is the file of wgpu-native; empty is the platform's name of it.
	library string
}

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:], os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}

func parse(arguments []string, messages io.Writer) (settings, error) {
	var chosen settings
	flags := flag.NewFlagSet("wgpu-embed", flag.ContinueOnError)
	flags.SetOutput(messages)
	flags.IntVar(&chosen.frames, "frames", 26, "how many frames to draw")
	flags.StringVar(&chosen.out, "out", "", "the PNG to write the last frame to")
	flags.StringVar(&chosen.library, "lib", os.Getenv(libraryVariable),
		"the wgpu-native shared library; the default is "+libraryVariable+", then the pinned release, which is downloaded once into the user's data directory (UITOOLKIT_WGPU_NO_DOWNLOAD=1 turns that off)")
	if err := flags.Parse(arguments); err != nil {
		return settings{}, err
	}
	if chosen.frames < 1 {
		return settings{}, fmt.Errorf("-frames %d: at least one frame is drawn", chosen.frames)
	}
	return chosen, nil
}

func run(arguments []string, messages io.Writer) error {
	chosen, err := parse(arguments, messages)
	if err != nil {
		return err
	}
	library, err := libraryToLoad(chosen.library)
	if err != nil {
		return err
	}
	picture, err := draw(library, chosen.frames)
	if err != nil {
		return err
	}
	if chosen.out == "" {
		return nil
	}
	return writePNG(chosen.out, picture)
}

// libraryToLoad is the -lib flag, or when it is empty the library the renderer
// package resolves: the one of the environment, the installed release, or one
// downloaded now.
func libraryToLoad(flagged string) (string, error) {
	if flagged != "" {
		return flagged, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), installTimeout)
	defer cancel()
	library, err := wgpurender.ResolveLibrary(ctx)
	if err != nil {
		return "", fmt.Errorf("find wgpu-native: %w", err)
	}
	return library, nil
}

func writePNG(path string, picture image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("write the last frame: %w", err)
	}
	if err := errors.Join(png.Encode(file, picture), file.Close()); err != nil {
		return fmt.Errorf("write the last frame to %s: %w", path, err)
	}
	return nil
}
