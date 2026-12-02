//go:build darwin && (amd64 || arm64)

package webgpu

const defaultLibraryName = "libwgpu_native.dylib"

// rtldNoLoad is RTLD_NOLOAD of <dlfcn.h>, which purego does not name.
const rtldNoLoad = 0x10
