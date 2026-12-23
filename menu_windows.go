package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

func (a *application) trayData() notifyData {
	return notifyData{Size: uint32(unsafe.Sizeof(notifyData{})), Window: a.hwnd, ID: 1}
}

func (a *application) addTray() {
	d := a.trayData()
	d.Flags, d.Callback, d.Icon = 7, trayMessage, a.icon
	copy(d.Tip[:], syscall.StringToUTF16(a.tr("流年 · 单击关闭鼠标穿透，右键打开菜单", "YearFlow · Click to unlock, right-click for menu")))
	ok, _, _ := notifyIcon.Call(0, uintptr(unsafe.Pointer(&d)))
	a.trayReady = ok != 0
}

func (a *application) removeTray() {
	d := a.trayData()
	notifyIcon.Call(2, uintptr(unsafe.Pointer(&d)))
}

func (a *application) notify(body string) {
	if !a.trayReady {
		return
	}
	d := a.trayData()
	d.Flags, d.InfoFlags = 0x10, 0x10 // NIF_INFO, NIIF_NOSOUND
	copy(d.Title[:], syscall.StringToUTF16(appTitle))
	copy(d.Info[:], syscall.StringToUTF16(body))
	notifyIcon.Call(1, uintptr(unsafe.Pointer(&d)))
}

type menu uintptr

func newMenu() menu {
	h, _, _ := createMenu.Call()
	return menu(h)
}

func (m menu) item(flags, id uintptr, label string) {
	appendMenu.Call(uintptr(m), flags, id, uintptr(unsafe.Pointer(wide(label))))
}

func (m menu) check(id uintptr, label string, selected bool) {
	var flags uintptr
	if selected {
		flags = 8
	}
	m.item(flags, id, label)
}

func (m menu) separator() { m.item(0x800, 0, "") }

func (m menu) percentages(title string, base uintptr, choices []int, value int) {
	sub := newMenu()
	for i, n := range choices {
		sub.check(base+uintptr(i), fmt.Sprintf("%d%%", n), n == value)
	}
	m.item(0x10, uintptr(sub), title)
}

const (
	toggleCmd = 1 + iota
	stopCmd
	secondsCmd
	lightCmd
	soundCmd
	throughCmd
	startupCmd
	homeCmd
	quitCmd
	planBase    = 20
	scaleBase   = 40
	opacityBase = 60
)

func (a *application) menu() {
	tr := a.tr
	a.update(ticks())
	m := newMenu()
	defer destroyMenu.Call(uintptr(m))
	t := a.timer
	action := fmt.Sprintf(tr("开始专注 · %d 分钟", "Start focus · %d min"), a.cfg.Plan.Work)
	if t.mode != clock {
		action = tr("暂停", "Pause")
		if t.paused {
			action = tr("继续", "Resume")
		}
	}
	m.item(0, toggleCmd, action+"\tSpace")
	if t.mode != clock {
		end := tr("结束专注", "End focus")
		if t.mode != focus {
			end = tr("跳过休息", "Skip break")
		}
		m.item(0, stopCmd, end+"\tEsc")
	}
	schedules := newMenu()
	schedules.item(1, 0, tr("专注 / 短休 / 长休（分钟）", "Focus / Short / Long (min)"))
	for i, s := range plans {
		schedules.check(planBase+uintptr(i), fmt.Sprintf("%d  /  %d  /  %d", s.Work, s.Rest, s.Long), a.cfg.Plan == s)
	}
	title := tr("番茄钟时长", "Pomodoro length")
	if t.mode != clock {
		title = tr("下一轮时长", "Next session")
	}
	m.item(0x10, uintptr(schedules), title)
	m.check(soundCmd, tr("提示音", "Sound"), !a.cfg.Mute)
	m.separator()
	m.check(secondsCmd, tr("显示秒数", "Show seconds"), a.cfg.Seconds)
	m.check(lightCmd, tr("浅色模式", "Light mode"), a.cfg.Light)
	m.percentages(tr("大小", "Size"), scaleBase, scales, a.cfg.Scale)
	m.percentages(tr("不透明度", "Opacity"), opacityBase, opacities, a.cfg.Opacity)
	m.separator()
	m.check(throughCmd, tr("鼠标穿透", "Click through"), a.through)
	startup, err := currentStartup()
	var enabled bool
	if err == nil {
		enabled, _ = startup.enabled()
	}
	m.check(startupCmd, tr("开机自启动", "Start with Windows"), enabled)
	m.item(0, homeCmd, tr("移回主屏", "Move to main display"))
	m.item(0, quitCmd, tr("退出流年", "Quit YearFlow"))
	pos := cursorPos()
	foreground.Call(a.hwnd)
	id, _, _ := popupMenu.Call(uintptr(m), 0x102, uintptr(pos.X), uintptr(pos.Y), 0, a.hwnd, 0)
	postMessage.Call(a.hwnd, 0, 0, 0)
	a.command(id)
}

func (a *application) command(id uintptr) {
	switch id {
	case 0:
		return
	case toggleCmd:
		a.toggle()
		return
	case stopCmd:
		a.timer.stop()
		a.paint()
		return
	case secondsCmd:
		a.cfg.Seconds = !a.cfg.Seconds
	case lightCmd:
		a.cfg.Light = !a.cfg.Light
	case soundCmd:
		a.cfg.Mute = !a.cfg.Mute
	case startupCmd:
		a.toggleStartup()
		return
	case throughCmd:
		a.setThrough(!a.through)
		if a.through {
			a.notify(a.tr("单击系统托盘中的流年图标即可关闭鼠标穿透。", "Click the YearFlow tray icon to turn off click-through."))
		}
		return
	case homeCmd:
		a.home()
	case quitCmd:
		destroyWindow.Call(a.hwnd)
		return
	default:
		switch {
		case id >= planBase && id < planBase+uintptr(len(plans)):
			a.cfg.Plan = plans[id-planBase]
		case id >= scaleBase && id < scaleBase+uintptr(len(scales)):
			a.cfg.Scale = scales[id-scaleBase]
		case id >= opacityBase && id < opacityBase+uintptr(len(opacities)):
			a.cfg.Opacity = opacities[id-opacityBase]
		default:
			return
		}
	}
	a.last = frame{}
	a.paint()
	a.save()
}
