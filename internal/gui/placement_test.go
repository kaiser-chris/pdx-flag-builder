package gui

import "testing"

// A window is centred on its monitor, and made to fit one it is too large for,
// so that it never starts outside of it.
func TestCentred(t *testing.T) {
	for _, test := range []struct {
		name                string
		x, y, width, height int
		want                placement
	}{
		{"with room", 0, 0, 1920, 1080, placement{240, 90, 1440, 900}},
		{"on a second monitor", -1920, 200, 1920, 1080, placement{-1680, 290, 1440, 900}},
		{"on a small screen", 0, 0, 1024, 768, placement{51, 38, 921, 691}},
		{"on a low screen", 0, 0, 1920, 800, placement{240, 40, 1440, 720}},
	} {
		if got := centred(1440, 900, test.x, test.y, test.width, test.height); got != test.want {
			t.Errorf("%s: got %+v, want %+v", test.name, got, test.want)
		}
	}
}
