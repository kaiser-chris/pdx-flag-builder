package gui

import rl "github.com/gen2brain/raylib-go/raylib"

// placement is where a window is on the desktop, and how large.
type placement struct {
	x, y, width, height int
}

// The size the window is created in, before it gets its own. raylib centres a
// window as it creates it, with numbers that cannot be negative, so one larger
// than the screen ends up two billion pixels away from it. A Mac closes the
// application for that. Every screen has room for this size.
const (
	openingWidth  = 640
	openingHeight = 480
)

// largestShareOfMonitor keeps the window the application sizes by itself from
// covering the whole screen, which its title bar and the menu bar or task bar
// of the system need some of.
const largestShareOfMonitor = 0.9

// sizeOnMonitor gives the window a size, or as much of it as its monitor has
// room for, in the middle of the monitor.
func sizeOnMonitor(width, height int) {
	monitor := rl.GetCurrentMonitor()
	origin := rl.GetMonitorPosition(monitor)

	place := centred(width, height, int(origin.X), int(origin.Y), rl.GetMonitorWidth(monitor), rl.GetMonitorHeight(monitor))

	rl.SetWindowSize(place.width, place.height)
	rl.SetWindowPosition(place.x, place.y)
}

// centred is a window of a size in the middle of a monitor's area, made smaller
// where the monitor has no room for it.
func centred(width, height, x, y, monitorWidth, monitorHeight int) placement {
	width = min(width, int(float32(monitorWidth)*largestShareOfMonitor))
	height = min(height, int(float32(monitorHeight)*largestShareOfMonitor))

	return placement{
		x:      x + (monitorWidth-width)/2,
		y:      y + (monitorHeight-height)/2,
		width:  width,
		height: height,
	}
}
