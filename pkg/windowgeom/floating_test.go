//go:build !serveronly

package windowgeom_test

import (
	"testing"

	"recall/pkg/windowgeom"
)

// A small tool window (the pop-out capture tracker) has no layout floor to
// enforce and no reason to resize: it comes back exactly where it was left, or
// the caller centers it. These pin when "exactly where it was left" is safe.
func TestPlanFloating(t *testing.T) {
	primary := screen(0, 1920, 1080, 1, true)
	second := screen(1920, 2560, 1440, 1, false)
	desk := []windowgeom.Display{primary, second}
	onSecond := windowgeom.Geometry{X: 4000, Y: 100, Width: 320, Height: 260, Fingerprint: windowgeom.Fingerprint(desk)}

	cases := []struct {
		name     string
		saved    *windowgeom.Geometry
		displays []windowgeom.Display
		wantOK   bool
	}{
		{"never saved", nil, desk, false},
		{"back on the second screen", &onSecond, desk, true},
		{"second screen unplugged", &onSecond, []windowgeom.Display{primary}, false},
		{"straddles two screens", &windowgeom.Geometry{X: 1800, Y: 100, Width: 320, Height: 260, Fingerprint: windowgeom.Fingerprint(desk)}, desk, false},
		{"saved centered", &windowgeom.Geometry{Width: 320, Height: 260, Centered: true, Fingerprint: windowgeom.Fingerprint(desk)}, desk, false},
		{"no screen information", &onSecond, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := windowgeom.PlanFloating(tc.saved, tc.displays)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOK)
			}
			if ok && got != tc.saved.Rect() {
				t.Fatalf("rect = %+v, want the saved %+v", got, tc.saved.Rect())
			}
		})
	}
}
