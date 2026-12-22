package main

import (
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	appTitle       = "流年 · YearFlow"
	className      = "YearFlow.Clock.1"
	exStyle        = 0x80000 | 0x80 | 0x8 // layered, tool window, topmost
	trayMessage    = 0x8001
	restoreMessage = 0x8002
	bodyHit        = 0
	actionHit      = 1
	menuHit        = 2
)

type application struct {
	hwnd, icon, arrow, hand, taskbarCreated      uintptr
	chinese, through, hover, dragging, trayReady bool
	hot                                          int
	at, offset                                   point
	cfg                                          settings
	timer                                        timer
	last                                         frame
	numbers                                      *digits
}

var app application

func ticks() time.Duration {
	ms, _, _ := tickCount.Call()
	return time.Duration(ms) * time.Millisecond
}

func (a *application) tr(zh, en string) string {
	if a.chinese {
		return zh
	}
	return en
}

func (a *application) screen() rect {
	bounds := rect{a.at.X, a.at.Y, a.at.X + 1, a.at.Y + 1}
	mon, _, _ := monitorFromRect.Call(uintptr(unsafe.Pointer(&bounds)), 2)
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	getMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&mi)))
	return mi.Work
}

func (a *application) clamp() {
	area, size := a.screen(), a.last.dimensions()
	a.at.X = max(area.Left, min(a.at.X, area.Right-size.X))
	a.at.Y = max(area.Top, min(a.at.Y, area.Bottom-size.Y))
}

func (a *application) move() {
	setWindowPos.Call(a.hwnd, ^uintptr(0), uintptr(a.at.X), uintptr(a.at.Y), 0, 0, 0x11) // topmost, no size or activation
}

func (a *application) home() {
	a.at = point{}
	area := a.screen()
	a.at = point{area.Right - a.last.dimensions().X - 24, area.Top + 24}
	a.clamp()
	a.move()
}

func (a *application) save() {
	pos := a.at
	a.cfg.Position = &pos
	if err := a.cfg.save(settingsFile()); err != nil {
		a.notify(a.tr("设置无法保存，本次更改仅在运行期间生效。", "Settings could not be saved for next time."))
	}
}

func (a *application) frameAt(now time.Duration) frame {
	dpi, _, _ := getDPI.Call(a.hwnd)
	scale := float64(max(96, dpi)) * float64(a.cfg.Scale) / 9600
	t := a.timer
	f := frame{scale: scale, mode: t.mode, paused: t.paused, light: a.cfg.Light, hover: a.hover, hot: a.hot}
	if t.mode == clock {
		layout := "15:04"
		if a.cfg.Seconds {
			layout = "15:04:05"
		}
		f.text = time.Now().Format(layout)
	} else {
		left := t.remaining(now)
		f.text = countdown(left)
		f.secondsLeft = int((left + time.Second - 1) / time.Second)
		f.total = int(t.length / time.Second)
	}
	return f
}

func (a *application) paint() bool {
	f := a.frameAt(ticks())
	if f == a.last {
		return true
	}
	if a.numbers == nil || a.numbers.scale != f.scale {
		a.numbers = newDigits(f.scale)
	}
	if a.numbers == nil {
		return false
	}
	img := f.render(a.numbers)
	size := f.dimensions()
	buf := newSurface(int(size.X), int(size.Y))
	if buf == nil {
		return false
	}
	defer buf.close()
	prev := a.last
	a.last = f
	if !a.dragging && prev.dimensions() != size {
		a.clamp()
	}
	if !buf.present(a.hwnd, a.at, size, img.Pix, a.cfg.Opacity) {
		a.last = prev
		return false
	}
	return true
}

func (a *application) update(now time.Duration) {
	completed := a.timer.advance(now)
	if completed == clock {
		return
	}
	if !a.cfg.Mute {
		beep.Call(0x40)
	}
	if completed == focus {
		mins := int(a.timer.length / time.Minute)
		a.notify(fmt.Sprintf(a.tr("专注完成，休息 %d 分钟。", "Focus complete. Take a %d-minute break."), mins))
	} else {
		a.notify(a.tr("休息结束，准备好就开始下一轮吧。", "Break over. Start another session when ready."))
	}
}

func (a *application) toggle() {
	now := ticks()
	a.update(now)
	if a.timer.mode == clock {
		a.timer.start(now, a.cfg.Plan)
	} else {
		a.timer.toggle(now)
	}
	a.paint()
}

func (a *application) hit(x int32) int {
	u := float64(x) / a.last.scale
	if u > a.last.width()-34 {
		return actionHit
	}
	if u < 34 && a.timer.mode == clock {
		return menuHit
	}
	return bodyHit
}

func (a *application) mouseMove(pos point) {
	if a.dragging {
		a.at = point{pos.X - a.offset.X, pos.Y - a.offset.Y}
		a.move()
		return
	}
	if !a.hover {
		track := struct {
			Size, Flags uint32
			Window      uintptr
			Delay       uint32
		}{Flags: 2, Window: a.hwnd}
		track.Size = uint32(unsafe.Sizeof(track))
		trackMouse.Call(uintptr(unsafe.Pointer(&track)))
		a.hover = true
	}
	a.hot = a.hit(pos.X - a.at.X)
	if a.hot == bodyHit {
		setCursor.Call(a.arrow)
	} else {
		setCursor.Call(a.hand)
	}
	a.paint()
}

func (a *application) endDrag() {
	if !a.dragging {
		return
	}
	a.dragging = false
	releaseCapture.Call()
	a.clamp()
	a.move()
	a.save()
}

func (a *application) setThrough(enabled bool) {
	a.through = enabled
	style := uintptr(exStyle)
	if enabled {
		style |= 0x20
	}
	setWindowLong.Call(a.hwnd, ^uintptr(19), style) // GWL_EXSTYLE
	a.hover, a.hot = false, bodyHit
	a.move()
	a.paint()
}

func windowProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	a := &app
	if hwnd == a.hwnd {
		switch msg {
		case 0x113: // WM_TIMER
			a.update(ticks())
			a.paint()
			if !a.trayReady {
				a.addTray()
			}
			return 0
		case 0x200: // WM_MOUSEMOVE
			a.mouseMove(cursorPos())
			return 0
		case 0x2a3: // WM_MOUSELEAVE
			a.hover, a.hot = false, bodyHit
			a.paint()
			return 0
		case 0x201: // WM_LBUTTONDOWN
			pos := cursorPos()
			switch a.hit(pos.X - a.at.X) {
			case actionHit:
				a.toggle()
			case menuHit:
				a.menu()
			default:
				a.dragging = true
				a.offset = point{pos.X - a.at.X, pos.Y - a.at.Y}
				setCapture.Call(hwnd)
			}
			return 0
		case 0x202, 0x215: // button up or lost capture
			a.endDrag()
			return 0
		case 0x203: // double-click on the digits
			if a.hit(int32(int16(l))) == bodyHit {
				a.toggle()
			}
			return 0
		case 0x205: // right-click
			a.endDrag()
			a.menu()
			return 0
		case 0x100: // WM_KEYDOWN, ignore auto-repeat
			if l&(1<<30) == 0 {
				switch w {
				case 32:
					a.toggle()
				case 27:
					a.timer.stop()
					a.paint()
				}
			}
			return 0
		case 0x2e0: // WM_DPICHANGED
			a.paint()
			return 0
		case 0x7e, 0x1a: // display or work area changed
			a.clamp()
			a.move()
			a.paint()
			return 0
		case 0x1e, 0x218: // time or power change
			a.update(ticks())
			a.paint()
			return 1
		case trayMessage:
			switch l {
			case 0x205:
				a.menu()
			case 0x202:
				a.setThrough(false)
			}
			return 0
		case restoreMessage:
			a.setThrough(false)
			a.home()
			a.save()
			return 0
		case 2: // WM_DESTROY
			killTimer.Call(hwnd, 1)
			a.removeTray()
			postQuit.Call(0)
			return 0
		default:
			if uintptr(msg) == a.taskbarCreated && msg != 0 {
				a.trayReady = false
				a.addTray()
				return 0
			}
		}
	}
	result, _, _ := defWindowProc.Call(hwnd, uintptr(msg), w, l)
	return result
}

func (a *application) run() error {
	lang, _, _ := uiLanguage.Call()
	a.chinese = lang&0x3ff == 4
	a.cfg = loadSettings(settingsFile())
	if setDPIAware.Find() == nil {
		setDPIAware.Call(^uintptr(3))
	} // per-monitor v2
	if getDPI.Find() != nil {
		return fmt.Errorf("Windows 10 1809+ required")
	}
	instance, _, _ := moduleHandle.Call(0)
	name := wide(className)
	handle, _, err := createMutex.Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\YearFlow.Clock.1"))))
	if handle == 0 {
		return err
	}
	defer closeHandle.Call(handle)
	if err == syscall.ERROR_ALREADY_EXISTS {
		other, _, _ := findWindow.Call(uintptr(unsafe.Pointer(name)), 0)
		if other != 0 {
			postMessage.Call(other, restoreMessage, 0, 0)
		}
		return nil
	}
	a.taskbarCreated, _, _ = registerMessage.Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	a.arrow, _, _ = loadCursor.Call(0, 32512)
	a.hand, _, _ = loadCursor.Call(0, 32649)
	a.icon, _, _ = loadIcon.Call(instance, 1, 1, 32, 32, 0x8000)
	if a.icon == 0 {
		a.icon, _, _ = loadIcon.Call(0, 32512, 1, 32, 32, 0x8000)
	}
	wc := windowClass{Size: uint32(unsafe.Sizeof(windowClass{})), Style: 8, Proc: syscall.NewCallback(windowProc),
		Instance: instance, Name: name, Icon: a.icon, Cursor: a.arrow}
	if id, _, e := registerClass.Call(uintptr(unsafe.Pointer(&wc))); id == 0 {
		return e
	}
	if a.cfg.Position != nil {
		a.at = *a.cfg.Position
	}
	hwnd, _, e := createWindow.Call(exStyle, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(wide(appTitle))),
		0x80000000, uintptr(a.at.X), uintptr(a.at.Y), 1, 1, 0, 0, instance, 0)
	if hwnd == 0 {
		return e
	}
	a.hwnd = hwnd
	if !a.paint() {
		return fmt.Errorf("could not draw clock")
	}
	if a.cfg.Position == nil {
		a.home()
	}
	a.move()
	showWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	a.addTray()
	if id, _, _ := setTimer.Call(hwnd, 1, 250, 0); id == 0 {
		destroyWindow.Call(hwnd)
		return fmt.Errorf("could not start timer")
	}
	var msg message
	for {
		ok, _, e := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ok) == -1 {
			return e
		}
		if ok == 0 {
			break
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return nil
}

func main() {
	runtime.LockOSThread()
	if err := app.run(); err != nil {
		messageBox.Call(0, uintptr(unsafe.Pointer(wide(err.Error()))), uintptr(unsafe.Pointer(wide(appTitle))), 0x10)
	}
}
