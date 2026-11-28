package webgpu

import "testing"

func TestSurfaceStatusDecidesTheFrame(t *testing.T) {
	tests := []struct {
		name   string
		status surfaceStatus
		want   surfaceAction
	}{
		{"optimal draws", surfaceSuccessOptimal, surfaceDraw},
		{"suboptimal draws and reconfigures", surfaceSuccessSuboptimal, surfaceDrawThenReconfigure},
		{"timeout skips", surfaceTimeout, surfaceSkip},
		{"outdated reconfigures and skips", surfaceOutdated, surfaceReconfigureThenSkip},
		{"lost reconfigures and skips", surfaceLost, surfaceReconfigureThenSkip},
		{"error fails", surfaceError, surfaceFail},
		{"occluded skips", surfaceOccluded, surfaceSkip},
		{"zero fails", 0, surfaceFail},
		{"past the table fails", surfaceError + 1, surfaceFail},
		{"an unknown native status fails", surfaceOccluded + 1, surfaceFail},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := surfaceActionFor(test.status); got != test.want {
				t.Errorf("status %d: action %d, want %d", test.status, got, test.want)
			}
		})
	}
}
