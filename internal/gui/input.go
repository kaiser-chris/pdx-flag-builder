package gui

import (
	"github.com/AllenDang/cimgui-go/imgui"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// The window passes raylib's input on to Dear ImGui itself, rather than
// through the raylib backend's NewFrame, which does it with two faults that
// cannot be worked around from outside:
//
//   - It hands Dear ImGui's up and down arrows to the system as the diagonal
//     from top left to bottom right, and its left and right arrows as the
//     other diagonal. Setting the right pointer after it only made the pointer
//     flicker between the two, since it sets its own every frame.
//   - It passes on none of the number pad's keys, so that its Enter did
//     nothing at all.
//
// What the backend's NewFrame does besides is uploading Dear ImGui's
// textures, which the window does itself before rendering (see textures.go).
// The backend still draws.

// input is what the window remembers of the input from one frame to the
// next: when the last frame began, and what was down, focused and shown, so
// that Dear ImGui hears only of what changed.
type input struct {
	lastTime float64
	focused  bool
	keys     map[int32]bool

	// cursor is the pointer last shown, and cursorSet whether one has been.
	cursor    imgui.MouseCursor
	cursorSet bool
}

// keyMap pairs Dear ImGui's keys with raylib's.
var keyMap = map[imgui.Key]int32{
	imgui.KeyA: rl.KeyA, imgui.KeyB: rl.KeyB, imgui.KeyC: rl.KeyC, imgui.KeyD: rl.KeyD,
	imgui.KeyE: rl.KeyE, imgui.KeyF: rl.KeyF, imgui.KeyG: rl.KeyG, imgui.KeyH: rl.KeyH,
	imgui.KeyI: rl.KeyI, imgui.KeyJ: rl.KeyJ, imgui.KeyK: rl.KeyK, imgui.KeyL: rl.KeyL,
	imgui.KeyM: rl.KeyM, imgui.KeyN: rl.KeyN, imgui.KeyO: rl.KeyO, imgui.KeyP: rl.KeyP,
	imgui.KeyQ: rl.KeyQ, imgui.KeyR: rl.KeyR, imgui.KeyS: rl.KeyS, imgui.KeyT: rl.KeyT,
	imgui.KeyU: rl.KeyU, imgui.KeyV: rl.KeyV, imgui.KeyW: rl.KeyW, imgui.KeyX: rl.KeyX,
	imgui.KeyY: rl.KeyY, imgui.KeyZ: rl.KeyZ,

	imgui.Key0: rl.KeyZero, imgui.Key1: rl.KeyOne, imgui.Key2: rl.KeyTwo, imgui.Key3: rl.KeyThree,
	imgui.Key4: rl.KeyFour, imgui.Key5: rl.KeyFive, imgui.Key6: rl.KeySix, imgui.Key7: rl.KeySeven,
	imgui.Key8: rl.KeyEight, imgui.Key9: rl.KeyNine,

	imgui.KeyMinus:        rl.KeyMinus,
	imgui.KeyEqual:        rl.KeyEqual,
	imgui.KeyBackslash:    rl.KeyBackSlash,
	imgui.KeySlash:        rl.KeySlash,
	imgui.KeyPeriod:       rl.KeyPeriod,
	imgui.KeyComma:        rl.KeyComma,
	imgui.KeySemicolon:    rl.KeySemicolon,
	imgui.KeyGraveAccent:  rl.KeyGrave,
	imgui.KeyLeftBracket:  rl.KeyLeftBracket,
	imgui.KeyRightBracket: rl.KeyRightBracket,
	imgui.KeyApostrophe:   rl.KeyApostrophe,

	imgui.KeyTab:        rl.KeyTab,
	imgui.KeyEnter:      rl.KeyEnter,
	imgui.KeyEscape:     rl.KeyEscape,
	imgui.KeySpace:      rl.KeySpace,
	imgui.KeyBackspace:  rl.KeyBackspace,
	imgui.KeyLeftArrow:  rl.KeyLeft,
	imgui.KeyRightArrow: rl.KeyRight,
	imgui.KeyUpArrow:    rl.KeyUp,
	imgui.KeyDownArrow:  rl.KeyDown,
	imgui.KeyHome:       rl.KeyHome,
	imgui.KeyEnd:        rl.KeyEnd,
	imgui.KeyInsert:     rl.KeyInsert,
	imgui.KeyDelete:     rl.KeyDelete,
	imgui.KeyPageUp:     rl.KeyPageUp,
	imgui.KeyPageDown:   rl.KeyPageDown,

	imgui.KeyF1: rl.KeyF1, imgui.KeyF2: rl.KeyF2, imgui.KeyF3: rl.KeyF3, imgui.KeyF4: rl.KeyF4,
	imgui.KeyF5: rl.KeyF5, imgui.KeyF6: rl.KeyF6, imgui.KeyF7: rl.KeyF7, imgui.KeyF8: rl.KeyF8,
	imgui.KeyF9: rl.KeyF9, imgui.KeyF10: rl.KeyF10, imgui.KeyF11: rl.KeyF11, imgui.KeyF12: rl.KeyF12,

	// The number pad, which the backend leaves out.
	imgui.KeyKeypad0: rl.KeyKp0, imgui.KeyKeypad1: rl.KeyKp1, imgui.KeyKeypad2: rl.KeyKp2,
	imgui.KeyKeypad3: rl.KeyKp3, imgui.KeyKeypad4: rl.KeyKp4, imgui.KeyKeypad5: rl.KeyKp5,
	imgui.KeyKeypad6: rl.KeyKp6, imgui.KeyKeypad7: rl.KeyKp7, imgui.KeyKeypad8: rl.KeyKp8,
	imgui.KeyKeypad9: rl.KeyKp9,

	imgui.KeyKeypadDecimal:  rl.KeyKpDecimal,
	imgui.KeyKeypadDivide:   rl.KeyKpDivide,
	imgui.KeyKeypadMultiply: rl.KeyKpMultiply,
	imgui.KeyKeypadSubtract: rl.KeyKpSubtract,
	imgui.KeyKeypadAdd:      rl.KeyKpAdd,
	imgui.KeyKeypadEnter:    rl.KeyKpEnter,
	imgui.KeyKeypadEqual:    rl.KeyKpEqual,

	imgui.KeyLeftCtrl:   rl.KeyLeftControl,
	imgui.KeyRightCtrl:  rl.KeyRightControl,
	imgui.KeyLeftShift:  rl.KeyLeftShift,
	imgui.KeyRightShift: rl.KeyRightShift,
	imgui.KeyLeftAlt:    rl.KeyLeftAlt,
	imgui.KeyRightAlt:   rl.KeyRightAlt,
	imgui.KeyLeftSuper:  rl.KeyLeftSuper,
	imgui.KeyRightSuper: rl.KeyRightSuper,
}

// modifiers pair Dear ImGui's modifiers with the two keys of each.
//
// On a Mac, Dear ImGui swaps Control and Command, so that a shortcut read as
// Ctrl is the Command key there. It does so for these names of the modifiers
// alone: the KeyReservedForMod ones, which the raylib backend passes, are taken
// as they are, and leave Command doing nothing.
var modifiers = []struct {
	key         imgui.Key
	left, right int32
}{
	{imgui.ModCtrl, rl.KeyLeftControl, rl.KeyRightControl},
	{imgui.ModShift, rl.KeyLeftShift, rl.KeyRightShift},
	{imgui.ModAlt, rl.KeyLeftAlt, rl.KeyRightAlt},
	{imgui.ModSuper, rl.KeyLeftSuper, rl.KeyRightSuper},
}

// modifierKey is where a modifier's state is kept among the keys: past any
// key raylib has.
const modifierKey = 1 << 16

// newFrame passes the frame's input to Dear ImGui and shows the pointer it
// asked for in the frame before. It runs before imgui.NewFrame.
func (in *input) newFrame() {
	io := imgui.CurrentIO()

	io.SetDisplaySize(imgui.Vec2{X: float32(rl.GetScreenWidth()), Y: float32(rl.GetScreenHeight())})

	dpi := rl.GetWindowScaleDPI()
	io.SetDisplayFramebufferScale(imgui.Vec2{X: positive(dpi.X), Y: positive(dpi.Y)})

	now := rl.GetTime()
	if in.lastTime > 0 && now > in.lastTime {
		io.SetDeltaTime(float32(now - in.lastTime))
	}

	in.lastTime = now

	mouse := rl.GetMousePosition()
	io.SetMousePos(imgui.Vec2{X: mouse.X, Y: mouse.Y})

	for index, button := range []rl.MouseButton{
		rl.MouseButtonLeft, rl.MouseButtonRight, rl.MouseButtonMiddle, rl.MouseButtonSide, rl.MouseButtonExtra,
	} {
		io.SetMouseButtonDown(index, rl.IsMouseButtonDown(button))
	}

	io.AddMouseWheelDelta(0, rl.GetMouseWheelMove())

	in.sendKeys(io, rl.IsKeyDown)

	if focused := rl.IsWindowFocused(); focused != in.focused {
		io.AddFocusEvent(focused)
		in.focused = focused
	}

	in.showCursor()
}

// sendKeys tells Dear ImGui of the keys that went down or up, and of the
// text typed. isDown tells whether one of raylib's keys is down.
func (in *input) sendKeys(io *imgui.IO, isDown func(key int32) bool) {
	if in.keys == nil {
		in.keys = map[int32]bool{}
	}

	send := func(key imgui.Key, code int32, down bool) {
		if in.keys[code] != down {
			io.AddKeyEvent(key, down)
			in.keys[code] = down
		}
	}

	for index, modifier := range modifiers {
		send(modifier.key, modifierKey+int32(index), isDown(modifier.left) || isDown(modifier.right))
	}

	for key, code := range keyMap {
		send(key, code, isDown(code))
	}

	for {
		character := rl.GetCharPressed()
		if character == 0 {
			break
		}

		io.AddInputCharactersUTF8(string(rune(character)))
	}
}

// showCursor shows the pointer Dear ImGui asked for, and only when it is
// another than the one shown: raylib makes a new one each time it is asked.
func (in *input) showCursor() {
	cursor := imgui.CurrentMouseCursor()
	if in.cursorSet && cursor == in.cursor {
		return
	}

	in.cursor, in.cursorSet = cursor, true

	shape, shown := cursorShape(cursor)
	if !shown {
		rl.HideCursor()

		return
	}

	rl.SetMouseCursor(shape)

	if rl.IsCursorHidden() {
		rl.ShowCursor()
	}
}

// cursorShape is the system's pointer for one of Dear ImGui's, and whether
// one is shown at all.
func cursorShape(cursor imgui.MouseCursor) (int32, bool) {
	switch cursor {
	case imgui.MouseCursorNone:
		return 0, false
	case imgui.MouseCursorTextInput:
		return rl.MouseCursorIBeam, true
	case imgui.MouseCursorResizeAll:
		return rl.MouseCursorResizeAll, true
	case imgui.MouseCursorResizeNS:
		return rl.MouseCursorResizeNS, true
	case imgui.MouseCursorResizeEW:
		return rl.MouseCursorResizeEW, true
	case imgui.MouseCursorResizeNESW:
		return rl.MouseCursorResizeNESW, true
	case imgui.MouseCursorResizeNWSE:
		return rl.MouseCursorResizeNWSE, true
	case imgui.MouseCursorHand:
		return rl.MouseCursorPointingHand, true
	case imgui.MouseCursorNotAllowed:
		return rl.MouseCursorNotAllowed, true
	}

	return rl.MouseCursorArrow, true
}

// HideCursor hides the system's pointer for the frame, for one the interface
// draws itself.
func HideCursor() {
	imgui.SetMouseCursor(imgui.MouseCursorNone)
}

// EnterPressed reports whether either Enter key was pressed this frame, the
// one of the main keys or the one of the number pad, which do the same.
func EnterPressed() bool {
	return imgui.IsKeyPressedBool(imgui.KeyEnter) || imgui.IsKeyPressedBool(imgui.KeyKeypadEnter)
}

func positive(value float32) float32 {
	if value <= 0 {
		return 1
	}

	return value
}
