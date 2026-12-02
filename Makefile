.PHONY: check bench fuzz fmt-check vet test deps-check wgpu-native wgpu-layout wgpu-test x11-layout

# The checks type through Xlib's own input method on a private X server. A
# desktop's input method (XMODIFIERS=@im=fcitx with no server on that display)
# and a Compose file of the user (XCOMPOSEFILE) leave dead keys and compose
# dead, so the checks never see them.
unexport XMODIFIERS XCOMPOSEFILE XCOMPOSECACHE

# The pinned wgpu-native release (backend/wgpu). `make wgpu-native` fetches it
# into .cache, which git ignores, with a Go command (internal/install/cmd/fetch)
# that checks the sha256 of the pin file.
WGPU_PIN := backend/wgpu/internal/install/wgpu-native.pin
WGPU_VERSION := $(shell awk '$$1 == "version" { print $$2 }' $(WGPU_PIN))
WGPU_OS := $(shell go env GOHOSTOS)
WGPU_ARCH := $(shell go env GOHOSTARCH)
WGPU_CACHE := $(CURDIR)/.cache/wgpu-native
WGPU_DIR := $(WGPU_CACHE)/$(WGPU_VERSION)/$(WGPU_OS)-$(WGPU_ARCH)
WGPU_LIBRARY := $(WGPU_DIR)/lib/libwgpu_native.$(if $(filter darwin,$(WGPU_OS)),dylib,so)
# Once the pinned library is there the native tests use it and may not skip.
WGPU_ENV = $(if $(wildcard $(WGPU_LIBRARY)),UITOOLKIT_WGPU_LIB=$(WGPU_LIBRARY) UITOOLKIT_WGPU_REQUIRED=1)

# The showcase with the wgpu renderer alone, and the backend it opens.
WGPU_SHOWCASE := ./examples/showcase/wgpu ./examples/showcase/internal/wgpubackend

PARITY_TEST = $(WGPU_ENV) go test -count=1 -v ./examples/showcase/internal/inputparity

check: fmt-check vet test deps-check

fmt-check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }

# The root module is checked with GOWORK=off to prove it stands alone; go.work
# is for local development only. `./...` in workspace mode would not reach the
# nested modules, so they are named: the renderers and the examples. The wgpu
# renderer, the wgpu examples and the showcase with that renderer alone are also
# built without cgo. The wgpu renderer is also vetted for macOS on both CPUs,
# from any host: CI tests it on one of them only.
vet:
	GOWORK=off go vet ./...
	go vet ./backend/ebiten/... ./examples/...
	CGO_ENABLED=0 go vet ./backend/wgpu/... ./examples/wgpu-embed ./examples/wgpu-window $(WGPU_SHOWCASE)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go vet ./backend/wgpu/... ./examples/wgpu-window
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet ./backend/wgpu/... ./examples/wgpu-window

test: wgpu-test
	GOWORK=off go test -race ./...
	go test -race ./backend/ebiten/... ./examples/...
# Allocation counts hold only without the race detector (alloc_test.go).
	go test -run '^TestTextCallsAllocate' ./backend/ebiten
# These link both renderers, and Ebitengine needs cgo, so wgpu-test cannot run
# them; the race run above has no library, so there they skip or do not exist.
	$(WGPU_ENV) go test -count=1 -run '^TestWgpuRowIsAlwaysBuilt$$' ./examples/showcase
# The input parity test presses every key there is, power and sleep among them,
# so it never gets the display of whoever runs make: on Linux it runs in an Xvfb
# of its own, opted in by name, and refuses any server with a window manager.
# About a minute for each of the two renderers. -v shows that it ran.
ifeq ($(WGPU_OS),linux)
	xvfb-run -a sh -c 'UITOOLKIT_PARITY_DISPLAY="$$DISPLAY" $(PARITY_TEST)'
else
	$(PARITY_TEST)
endif

# Without cgo and so without the race detector, which needs it on Linux. Not
# cached: the test cache does not see the shared library the tests load. On
# Linux, once the library is there, the tests of backend/wgpu/window/internal/host and of the
# showcase need an X server (xvfb-run), the former libXtst too; on macOS the
# window tests open windows on the screen.
wgpu-test:
	CGO_ENABLED=0 $(WGPU_ENV) go test -count=1 ./backend/wgpu/... ./examples/wgpu-embed ./examples/wgpu-window $(WGPU_SHOWCASE)

# The root module must not depend on a GPU library, tests included, must be
# tidy and must build without cgo. So must the wgpu renderer, the example that
# embeds it and the showcase with that renderer alone, which also must not need
# Ebitengine.
deps-check:
	@if GOWORK=off go list -deps -test ./... | grep -E 'hajimehoshi|wgpu'; then \
		echo "root module depends on a GPU library" >&2; exit 1; \
	fi
	GOWORK=off go mod tidy -diff
	CGO_ENABLED=0 GOWORK=off go build ./...
	CGO_ENABLED=0 go build ./backend/wgpu/...
	CGO_ENABLED=0 go build -o /dev/null ./examples/wgpu-embed
	@if CGO_ENABLED=0 go list -deps ./examples/wgpu-embed | grep hajimehoshi; then \
		echo "examples/wgpu-embed depends on Ebitengine" >&2; exit 1; \
	fi
	CGO_ENABLED=0 go build -o /dev/null ./examples/wgpu-window
	@if CGO_ENABLED=0 go list -deps ./examples/wgpu-window | grep hajimehoshi; then \
		echo "examples/wgpu-window depends on Ebitengine" >&2; exit 1; \
	fi
	CGO_ENABLED=0 go build -o /dev/null ./examples/showcase/wgpu
	@if CGO_ENABLED=0 go list -deps -test $(WGPU_SHOWCASE) | grep hajimehoshi; then \
		echo "examples/showcase/wgpu depends on Ebitengine" >&2; exit 1; \
	fi
	cd backend/wgpu && GOWORK=off go mod tidy -diff

# Frame-cost benchmarks (CPU side); not part of check. Compare two runs with
# benchstat when installed.
BENCHCOUNT ?= 6
bench:
	go test -run '^$$' -bench . -benchmem -count $(BENCHCOUNT) ./...

# Short run of every fuzz target (package:Target pairs below); not part of
# check. A crasher lands in the package's testdata/fuzz and becomes a
# regression test: fix it, keep the file.
FUZZTIME ?= 30s
FUZZ_TARGETS = \
	./core:FuzzDecodeClipboardText \
	./markup:FuzzParse \
	./widget:FuzzEdit \
	./widget:FuzzFind \
	./widget:FuzzParseSVG \
	./widget:FuzzWrapRunes \
	./theming:FuzzParseTheme \
	./desktop/displayscale:FuzzParseMonitors \
	./desktop/keyrepeat:FuzzParseHyprland \
	./desktop/keyrepeat:FuzzParseGSettings \
	./desktop/keyrepeat:FuzzParseXset \
	./desktop/keyrepeat:FuzzParseMac \
	./desktop/keyrepeat:FuzzParseWindows \
	./internal/text:FuzzNewFontSource \
	./internal/text:FuzzGlyphs \
	./internal/text:FuzzOutlineWork \
	./backend/wgpu/internal/pathmask:FuzzStrokeAndMask \
	./backend/wgpu/internal/glyphmask:FuzzGlyphMask \
	./backend/wgpu/internal/install:FuzzParsePin \
	./backend/wgpu/window/internal/host:FuzzParseXftDPI \
	./backend/wgpu/window/internal/x11:FuzzDecode
fuzz:
	@for target in $(FUZZ_TARGETS); do \
		package=$${target%%:*}; name=$${target##*:}; \
		echo "fuzz $$name ($$package)"; \
		go test $$package -run '^$$' -fuzz "^$$name$$" -fuzztime $(FUZZTIME) || exit 1; \
	done

wgpu-native:
	cd backend/wgpu && go run ./internal/install/cmd/fetch -dir $(WGPU_CACHE) -os $(WGPU_OS) -arch $(WGPU_ARCH)

# Regenerates the layout table the Go mirrors are tested against from the
# headers of the fetched release, with the C compiler. The table must come out
# the same on every 64-bit target; CI fails when it differs from the file.
WGPU_TESTDATA := backend/wgpu/internal/webgpu/testdata
wgpu-layout:
	$(CC) -I$(WGPU_DIR)/include/webgpu \
		-DWGPU_PIN="\"$$(cat $(WGPU_DIR)/wgpu-native-meta/wgpu-native-git-tag)\"" \
		-o $(WGPU_DIR)/layout $(WGPU_TESTDATA)/layout.c
	$(WGPU_DIR)/layout > $(WGPU_DIR)/layout.unsorted
	LC_ALL=C sort $(WGPU_DIR)/layout.unsorted > $(WGPU_TESTDATA)/layout.txt

# Regenerates the table the Go code of the Xlib calls is tested against from the
# headers of libx11-dev, with the C compiler; Linux only. CI fails when it
# differs from the file.
X11_TESTDATA := backend/wgpu/window/internal/x11/testdata
x11-layout:
	@mkdir -p .cache
	$(CC) -o .cache/x11-layout $(X11_TESTDATA)/x11-layout.c
	.cache/x11-layout > .cache/x11-layout.unsorted
	LC_ALL=C sort .cache/x11-layout.unsorted > $(X11_TESTDATA)/x11-layout.txt
