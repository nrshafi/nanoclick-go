//go:build windows

package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	inputMouse    = 0
	inputKeyboard = 1

	mouseEventfMove       = 0x0001
	mouseEventfLeftDown   = 0x0002
	mouseEventfLeftUp     = 0x0004
	mouseEventfRightDown  = 0x0008
	mouseEventfRightUp    = 0x0010
	mouseEventfMiddleDown = 0x0020
	mouseEventfMiddleUp   = 0x0040
	mouseEventfXDown      = 0x0080
	mouseEventfXUp        = 0x0100
	mouseEventfWheel      = 0x0800
	mouseEventfHWheel     = 0x1000

	xButton1 = 0x0001
	xButton2 = 0x0002

	keyEventfExtendedKey = 0x0001
	keyEventfKeyUp       = 0x0002

	smCXScreen        = 0
	smCYScreen        = 1
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79

	whKeyboardLL = 13
	whMouseLL    = 14

	wmQuit        = 0x0012
	wmKeyDown     = 0x0100
	wmKeyUp       = 0x0101
	wmSysKeyDown  = 0x0104
	wmSysKeyUp    = 0x0105
	wmMouseMove   = 0x0200
	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmRButtonDown = 0x0204
	wmRButtonUp   = 0x0205
	wmMButtonDown = 0x0207
	wmMButtonUp   = 0x0208
	wmMouseWheel  = 0x020A
	wmXButtonDown = 0x020B
	wmXButtonUp   = 0x020C
	wmMouseHWheel = 0x020E

	llkhfInjected = 0x00000010
	llmhfInjected = 0x00000001

	desktopSwitchDesktop = 0x0100
	clrInvalid           = 0xFFFFFFFF
	swShowNormal         = 1
)

var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modGdi32    = windows.NewLazySystemDLL("gdi32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")
	modShell32  = windows.NewLazySystemDLL("shell32.dll")

	procSendInput                = modUser32.NewProc("SendInput")
	procSetCursorPos             = modUser32.NewProc("SetCursorPos")
	procGetCursorPos             = modUser32.NewProc("GetCursorPos")
	procGetDC                    = modUser32.NewProc("GetDC")
	procReleaseDC                = modUser32.NewProc("ReleaseDC")
	procGetSystemMetrics         = modUser32.NewProc("GetSystemMetrics")
	procGetForegroundWindow      = modUser32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
	procGetWindowTextW           = modUser32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW     = modUser32.NewProc("GetWindowTextLengthW")
	procOpenInputDesktop         = modUser32.NewProc("OpenInputDesktop")
	procCloseDesktop             = modUser32.NewProc("CloseDesktop")
	procSetWindowsHookExW        = modUser32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx      = modUser32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx           = modUser32.NewProc("CallNextHookEx")
	procGetMessageW              = modUser32.NewProc("GetMessageW")
	procTranslateMessage         = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW         = modUser32.NewProc("DispatchMessageW")
	procPostThreadMessageW       = modUser32.NewProc("PostThreadMessageW")
	procGetAsyncKeyState         = modUser32.NewProc("GetAsyncKeyState")

	procGetPixel           = modGdi32.NewProc("GetPixel")
	procGetCurrentThreadId = modKernel32.NewProc("GetCurrentThreadId")
	procShellExecuteW      = modShell32.NewProc("ShellExecuteW")
)

type winPoint struct {
	X int32
	Y int32
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

type mouseInput struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type mouseInputEnvelope struct {
	Type uint32
	Mi   mouseInput
}

type keybdInput struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
	// Pad to match sizeof(mouseInput) so SendInput receives the exact sizeof(INPUT).
	_ [unsafe.Sizeof(mouseInput{}) - unsafe.Sizeof(struct {
		WVk         uint16
		WScan       uint16
		DwFlags     uint32
		Time        uint32
		DwExtraInfo uintptr
	}{})]byte
}

type keybdInputEnvelope struct {
	Type uint32
	Ki   keybdInput
}

type kbdLLHookStruct struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type msLLHookStruct struct {
	Pt          winPoint
	MouseData   uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

// WindowsBackend implements Backend using pure-Go Win32 API calls via golang.org/x/sys/windows.
type WindowsBackend struct{}

// NewBackend returns the Windows Win32 Backend.
func NewBackend() Backend {
	return &WindowsBackend{}
}

func sendMouseInput(dx, dy int32, mouseData, flags uint32) error {
	in := mouseInputEnvelope{
		Type: inputMouse,
		Mi: mouseInput{
			Dx:          dx,
			Dy:          dy,
			MouseData:   mouseData,
			DwFlags:     flags,
			DwExtraInfo: SyntheticExtraInfo,
		},
	}
	r, _, err := procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&in)),
		unsafe.Sizeof(in),
	)
	if r == 0 {
		if err != nil && err != syscall.Errno(0) {
			return fmt.Errorf("SendInput(mouse): %w", err)
		}
		return errors.New("SendInput(mouse) rejected (possible UIPI restriction)")
	}
	return nil
}

func sendKeybdInput(vk uint16, flags uint32) error {
	in := keybdInputEnvelope{
		Type: inputKeyboard,
		Ki: keybdInput{
			WVk:         vk,
			DwFlags:     flags,
			DwExtraInfo: SyntheticExtraInfo,
		},
	}
	r, _, err := procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&in)),
		unsafe.Sizeof(in),
	)
	if r == 0 {
		if err != nil && err != syscall.Errno(0) {
			return fmt.Errorf("SendInput(keyboard): %w", err)
		}
		return errors.New("SendInput(keyboard) rejected (possible UIPI restriction)")
	}
	return nil
}

func mouseButtonDownFlags(button MouseButton) (uint32, uint32) {
	switch button {
	case MouseRight:
		return mouseEventfRightDown, 0
	case MouseMiddle:
		return mouseEventfMiddleDown, 0
	case MouseX1:
		return mouseEventfXDown, xButton1
	case MouseX2:
		return mouseEventfXDown, xButton2
	default:
		return mouseEventfLeftDown, 0
	}
}

func mouseButtonUpFlags(button MouseButton) (uint32, uint32) {
	switch button {
	case MouseRight:
		return mouseEventfRightUp, 0
	case MouseMiddle:
		return mouseEventfMiddleUp, 0
	case MouseX1:
		return mouseEventfXUp, xButton1
	case MouseX2:
		return mouseEventfXUp, xButton2
	default:
		return mouseEventfLeftUp, 0
	}
}

func (w *WindowsBackend) SendMouseClick(button MouseButton, count int) error {
	if count <= 0 {
		count = 1
	}
	for i := 0; i < count; i++ {
		if err := w.SendMouseDown(button); err != nil {
			return err
		}
		time.Sleep(2 * time.Millisecond)
		if err := w.SendMouseUp(button); err != nil {
			return err
		}
		if i+1 < count {
			time.Sleep(2 * time.Millisecond)
		}
	}
	return nil
}

func (w *WindowsBackend) SendMouseDown(button MouseButton) error {
	flags, data := mouseButtonDownFlags(button)
	return sendMouseInput(0, 0, data, flags)
}

func (w *WindowsBackend) SendMouseUp(button MouseButton) error {
	flags, data := mouseButtonUpFlags(button)
	return sendMouseInput(0, 0, data, flags)
}

func (w *WindowsBackend) MoveMouse(x, y int32) error {
	r, _, err := procSetCursorPos.Call(uintptr(x), uintptr(y))
	if r == 0 {
		return fmt.Errorf("SetCursorPos: %w", err)
	}
	return nil
}

func (w *WindowsBackend) MoveMouseRelative(dx, dy int32) error {
	if dx == 0 && dy == 0 {
		return nil
	}
	return sendMouseInput(dx, dy, 0, mouseEventfMove)
}

func (w *WindowsBackend) SendScroll(dx, dy int32) error {
	if dy != 0 {
		if err := sendMouseInput(0, 0, uint32(dy), mouseEventfWheel); err != nil {
			return err
		}
	}
	if dx != 0 {
		if err := sendMouseInput(0, 0, uint32(dx), mouseEventfHWheel); err != nil {
			return err
		}
	}
	return nil
}

func modifierVKs(mods Modifiers) []uint16 {
	var vks []uint16
	if mods.Ctrl {
		vks = append(vks, uint16(VKLControl))
	}
	if mods.Shift {
		vks = append(vks, uint16(VKLShift))
	}
	if mods.Alt {
		vks = append(vks, uint16(VKLAlt))
	}
	if mods.Win {
		vks = append(vks, uint16(VKLWin))
	}
	return vks
}

func isExtendedKey(vk uint16) bool {
	switch KeyCode(vk) {
	case VKInsert, VKDelete, VKHome, VKEnd, VKPageUp, VKPageDown,
		VKLeft, VKUp, VKRight, VKDown, VKRControl, VKRAlt, VKLWin, VKRWin, VKApps, VKPrintScreen:
		return true
	default:
		return false
	}
}

func (w *WindowsBackend) SendKeyPress(vk uint16, mods Modifiers) error {
	modList := modifierVKs(mods)
	for _, m := range modList {
		if err := sendKeybdInput(m, 0); err != nil {
			return err
		}
	}
	downFlags := uint32(0)
	upFlags := uint32(keyEventfKeyUp)
	if isExtendedKey(vk) {
		downFlags |= keyEventfExtendedKey
		upFlags |= keyEventfExtendedKey
	}
	if err := sendKeybdInput(vk, downFlags); err != nil {
		return err
	}
	time.Sleep(2 * time.Millisecond)
	if err := sendKeybdInput(vk, upFlags); err != nil {
		return err
	}
	for i := len(modList) - 1; i >= 0; i-- {
		_ = sendKeybdInput(modList[i], keyEventfKeyUp)
	}
	return nil
}

func (w *WindowsBackend) SendKeyDown(vk uint16, mods Modifiers) error {
	for _, m := range modifierVKs(mods) {
		if err := sendKeybdInput(m, 0); err != nil {
			return err
		}
	}
	flags := uint32(0)
	if isExtendedKey(vk) {
		flags |= keyEventfExtendedKey
	}
	return sendKeybdInput(vk, flags)
}

func (w *WindowsBackend) SendKeyUp(vk uint16, mods Modifiers) error {
	flags := uint32(keyEventfKeyUp)
	if isExtendedKey(vk) {
		flags |= keyEventfExtendedKey
	}
	err := sendKeybdInput(vk, flags)
	modList := modifierVKs(mods)
	for i := len(modList) - 1; i >= 0; i-- {
		_ = sendKeybdInput(modList[i], keyEventfKeyUp)
	}
	return err
}

func (w *WindowsBackend) ReleaseAllButtons() error {
	buttons := []MouseButton{MouseLeft, MouseRight, MouseMiddle, MouseX1, MouseX2}
	var firstErr error
	for _, b := range buttons {
		if err := w.SendMouseUp(b); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (w *WindowsBackend) GetCursorPos() (int32, int32, error) {
	var pt winPoint
	r, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if r == 0 {
		return 0, 0, fmt.Errorf("GetCursorPos: %w", err)
	}
	return pt.X, pt.Y, nil
}

func (w *WindowsBackend) GetPixelRGB(x, y int32) (uint32, error) {
	dc, _, err := procGetDC.Call(0)
	if dc == 0 {
		return 0, fmt.Errorf("GetDC: %w", err)
	}
	defer procReleaseDC.Call(0, dc)

	cr, _, _ := procGetPixel.Call(dc, uintptr(x), uintptr(y))
	if uint32(cr) == clrInvalid {
		return 0, fmt.Errorf("GetPixel(%d, %d) returned CLR_INVALID", x, y)
	}
	// Win32 COLORREF is 0x00BBGGRR; convert to 0x00RRGGBB.
	r := uint32(cr) & 0xFF
	g := (uint32(cr) >> 8) & 0xFF
	b := (uint32(cr) >> 16) & 0xFF
	return (r << 16) | (g << 8) | b, nil
}

func (w *WindowsBackend) GetPrimaryScreenSize() (int32, int32) {
	cx, _, _ := procGetSystemMetrics.Call(smCXScreen)
	cy, _, _ := procGetSystemMetrics.Call(smCYScreen)
	if cx == 0 || cy == 0 {
		return 1920, 1080
	}
	return int32(cx), int32(cy)
}

func (w *WindowsBackend) GetVirtualScreenBounds() (int32, int32, int32, int32) {
	vx, _, _ := procGetSystemMetrics.Call(smXVirtualScreen)
	vy, _, _ := procGetSystemMetrics.Call(smYVirtualScreen)
	vw, _, _ := procGetSystemMetrics.Call(smCXVirtualScreen)
	vh, _, _ := procGetSystemMetrics.Call(smCYVirtualScreen)
	if int32(vw) <= 0 || int32(vh) <= 0 {
		pw, ph := w.GetPrimaryScreenSize()
		return 0, 0, pw, ph
	}
	return int32(vx), int32(vy), int32(vw), int32(vh)
}

func (w *WindowsBackend) GetForegroundApp() (ForegroundApp, error) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return ForegroundApp{}, errors.New("no foreground window")
	}

	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))

	app := ForegroundApp{PID: pid}

	// Read window title.
	titleLen, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if titleLen > 0 {
		buf := make([]uint16, titleLen+1)
		procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		app.WindowTitle = windows.UTF16ToString(buf)
	}

	// Query process image path.
	if pid != 0 {
		hProc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err == nil {
			defer windows.CloseHandle(hProc)
			buf := make([]uint16, windows.MAX_LONG_PATH)
			size := uint32(len(buf))
			if qErr := windows.QueryFullProcessImageName(hProc, 0, &buf[0], &size); qErr == nil && size > 0 {
				exePath := windows.UTF16ToString(buf[:size])
				app.ExePath = exePath
				app.ExeName = strings.ToLower(filepath.Base(exePath))
			}
		}
	}

	return app, nil
}

func (w *WindowsBackend) IsSecureDesktopActive() bool {
	hDesk, _, _ := procOpenInputDesktop.Call(0, 0, desktopSwitchDesktop)
	if hDesk == 0 {
		return true
	}
	procCloseDesktop.Call(hDesk)
	return false
}

func (w *WindowsBackend) CheckElevation() ElevationInfo {
	tok := windows.GetCurrentProcessToken()
	return ElevationInfo{
		IsElevated: tok.IsElevated(),
		CanElevate: true,
	}
}

func (w *WindowsBackend) RestartAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	var paramsPtr *uint16
	if len(os.Args) > 1 {
		joined := strings.Join(os.Args[1:], " ")
		paramsPtr, err = windows.UTF16PtrFromString(joined)
		if err != nil {
			return err
		}
	}
	cwd, _ := os.Getwd()
	dirPtr, _ := windows.UTF16PtrFromString(cwd)

	r, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(paramsPtr)),
		uintptr(unsafe.Pointer(dirPtr)),
		swShowNormal,
	)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW(runas) failed (code %d): %w", r, callErr)
	}
	return nil
}

// Global hook callback dispatcher (Win32 LL hooks require static callback addresses).
var (
	hookMu       sync.Mutex
	hookActive   atomic.Pointer[HookEventHandler]
	hookCBOnce   sync.Once
	kbdHookProc  uintptr
	mouseHookProc uintptr
)

func initHookCallbacks() {
	hookCBOnce.Do(func() {
		kbdHookProc = windows.NewCallback(lowLevelKeyboardProc)
		mouseHookProc = windows.NewCallback(lowLevelMouseProc)
	})
}

func readAsyncModifiers() Modifiers {
	isDown := func(vk KeyCode) bool {
		r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
		return (uint16(r) & 0x8000) != 0
	}
	return Modifiers{
		Ctrl:  isDown(VKControl),
		Alt:   isDown(VKAlt),
		Shift: isDown(VKShift),
		Win:   isDown(VKLWin) || isDown(VKRWin),
	}
}

func lowLevelKeyboardProc(nCode int32, wParam uintptr, lParam unsafe.Pointer) uintptr {
	if nCode >= 0 && lParam != nil {
		kb := (*kbdLLHookStruct)(lParam)
		if kb.DwExtraInfo != SyntheticExtraInfo {
			if handlerPtr := hookActive.Load(); handlerPtr != nil && *handlerPtr != nil {
				var kind HookEventKind
				valid := false
				switch wParam {
				case wmKeyDown, wmSysKeyDown:
					kind = HookKeyDown
					valid = true
				case wmKeyUp, wmSysKeyUp:
					kind = HookKeyUp
					valid = true
				}
				if valid {
					(*handlerPtr)(HookEvent{
						Kind:        kind,
						VK:          KeyCode(kb.VkCode),
						Modifiers:   readAsyncModifiers(),
						Injected:    (kb.Flags & llkhfInjected) != 0,
						TimestampMS: time.Now().UnixMilli(),
					})
				}
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, uintptr(lParam))
	return r
}

func lowLevelMouseProc(nCode int32, wParam uintptr, lParam unsafe.Pointer) uintptr {
	if nCode >= 0 && lParam != nil {
		ms := (*msLLHookStruct)(lParam)
		if ms.DwExtraInfo != SyntheticExtraInfo {
			if handlerPtr := hookActive.Load(); handlerPtr != nil && *handlerPtr != nil {
				ev := HookEvent{
					X:           ms.Pt.X,
					Y:           ms.Pt.Y,
					Modifiers:   readAsyncModifiers(),
					Injected:    (ms.Flags & llmhfInjected) != 0,
					TimestampMS: time.Now().UnixMilli(),
				}
				valid := true
				switch wParam {
				case wmLButtonDown:
					ev.Kind = HookMouseDown
					ev.Button = MouseLeft
				case wmLButtonUp:
					ev.Kind = HookMouseUp
					ev.Button = MouseLeft
				case wmRButtonDown:
					ev.Kind = HookMouseDown
					ev.Button = MouseRight
				case wmRButtonUp:
					ev.Kind = HookMouseUp
					ev.Button = MouseRight
				case wmMButtonDown:
					ev.Kind = HookMouseDown
					ev.Button = MouseMiddle
				case wmMButtonUp:
					ev.Kind = HookMouseUp
					ev.Button = MouseMiddle
				case wmXButtonDown:
					ev.Kind = HookMouseDown
					if (ms.MouseData >> 16) == xButton2 {
						ev.Button = MouseX2
					} else {
						ev.Button = MouseX1
					}
				case wmXButtonUp:
					ev.Kind = HookMouseUp
					if (ms.MouseData >> 16) == xButton2 {
						ev.Button = MouseX2
					} else {
						ev.Button = MouseX1
					}
				case wmMouseMove:
					ev.Kind = HookMouseMove
				case wmMouseWheel:
					ev.Kind = HookMouseWheel
					ev.WheelDelta = int32(int16(ms.MouseData >> 16))
				case wmMouseHWheel:
					ev.Kind = HookMouseWheel
					ev.Horizontal = true
					ev.WheelDelta = int32(int16(ms.MouseData >> 16))
				default:
					valid = false
				}
				if valid {
					(*handlerPtr)(ev)
				}
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, uintptr(lParam))
	return r
}

func (w *WindowsBackend) StartInputHooks(handler HookEventHandler) (func(), error) {
	if handler == nil {
		return nil, errors.New("hook handler cannot be nil")
	}
	initHookCallbacks()

	hookMu.Lock()
	h := handler
	hookActive.Store(&h)

	type startResult struct {
		tid uint32
		err error
	}
	started := make(chan startResult, 1)
	done := make(chan struct{})

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)

		tidRaw, _, _ := procGetCurrentThreadId.Call()
		tid := uint32(tidRaw)

		hKbd, _, kbdErr := procSetWindowsHookExW.Call(whKeyboardLL, kbdHookProc, 0, 0)
		if hKbd == 0 {
			started <- startResult{err: fmt.Errorf("SetWindowsHookExW(WH_KEYBOARD_LL): %w", kbdErr)}
			return
		}
		defer procUnhookWindowsHookEx.Call(hKbd)

		hMouse, _, mouseErr := procSetWindowsHookExW.Call(whMouseLL, mouseHookProc, 0, 0)
		if hMouse == 0 {
			started <- startResult{err: fmt.Errorf("SetWindowsHookExW(WH_MOUSE_LL): %w", mouseErr)}
			return
		}
		defer procUnhookWindowsHookEx.Call(hMouse)

		started <- startResult{tid: tid}

		var msg winMsg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()

	res := <-started
	if res.err != nil {
		hookActive.Store(nil)
		hookMu.Unlock()
		return nil, res.err
	}

	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			hookActive.Store(nil)
			procPostThreadMessageW.Call(uintptr(res.tid), wmQuit, 0, 0)
			<-done
			hookMu.Unlock()
		})
	}
	return stop, nil
}

func (w *WindowsBackend) Capabilities() PlatformCapabilities {
	return PlatformCapabilities{
		OS:                    "windows",
		SupportsSendInput:     true,
		SupportsGlobalHooks:   true,
		SupportsPixelRead:     true,
		SupportsForegroundApp: true,
		SupportsElevation:     true,
		SupportsSecureDesktop: true,
	}
}
