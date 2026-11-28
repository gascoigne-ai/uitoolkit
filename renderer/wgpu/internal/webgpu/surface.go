package webgpu

// surfaceStatus is WGPUSurfaceGetCurrentTextureStatus.
type surfaceStatus uint32

const (
	surfaceSuccessOptimal    surfaceStatus = 1
	surfaceSuccessSuboptimal surfaceStatus = 2
	surfaceTimeout           surfaceStatus = 3
	surfaceOutdated          surfaceStatus = 4
	surfaceLost              surfaceStatus = 5
	surfaceError             surfaceStatus = 6
	// surfaceOccluded is wgpu-native's own status (wgpu.h): the window is
	// hidden, so there is no texture. It lies far outside the standard range.
	surfaceOccluded surfaceStatus = 0x00030001
)

// surfaceAction is what a frame does with a surface texture status. The zero
// value fails, so a status nobody listed is an error.
type surfaceAction uint8

const (
	surfaceFail surfaceAction = iota
	surfaceDraw
	surfaceDrawThenReconfigure
	surfaceSkip
	surfaceReconfigureThenSkip
)

// surfaceActions is indexed by the standard statuses, which are dense. The
// live check of Outdated and Lost needs a window and belongs to the window
// renderer; here only this table is tested.
var surfaceActions = [...]surfaceAction{
	surfaceSuccessOptimal:    surfaceDraw,
	surfaceSuccessSuboptimal: surfaceDrawThenReconfigure,
	surfaceTimeout:           surfaceSkip,
	surfaceOutdated:          surfaceReconfigureThenSkip,
	surfaceLost:              surfaceReconfigureThenSkip,
	surfaceError:             surfaceFail,
}

func surfaceActionFor(status surfaceStatus) surfaceAction {
	// One native status does not fit the array; a second one would make this a
	// table of its own.
	if status == surfaceOccluded {
		return surfaceSkip
	}
	if int(status) >= len(surfaceActions) {
		return surfaceFail
	}
	return surfaceActions[status]
}
