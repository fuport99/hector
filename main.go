package main

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procSetCursorPos     = user32.NewProc("SetCursorPos")
	procMouseEvent       = user32.NewProc("mouse_event")
	procGetForegroundWin = user32.NewProc("GetForegroundWindow")
	procGetWindowTextW   = user32.NewProc("GetWindowTextW")
)

const (
	mouseEventFLeftDown  = 0x0002
	mouseEventFLeftUp    = 0x0004
	mouseEventFRightDown = 0x0008
	mouseEventFRightUp   = 0x0010

	vkF7 = 0x76 // F7 — кнопка калибровки
	vkF8 = 0x77 // F8 — кнопка запуска (0x05 / 0x06 — боковые кнопки мыши)

	buyCount = 10 // Сколько штук покупать за один заход
)

type point struct {
	X int32
	Y int32
}

func isKeyDown(vk uint16) bool {
	ret, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return (ret & 0x8000) != 0
}

func waitKeyPress(vk uint16) point {
	for !isKeyDown(vk) {
		time.Sleep(15 * time.Millisecond)
	}
	pos := getCursorPos()
	for isKeyDown(vk) {
		time.Sleep(15 * time.Millisecond)
	}
	return pos
}

func getCursorPos() point {
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt
}

func setCursorPos(pt point) {
	procSetCursorPos.Call(uintptr(pt.X), uintptr(pt.Y))
}

func clickLeft() {
	procMouseEvent.Call(mouseEventFLeftDown, 0, 0, 0, 0)
	time.Sleep(15 * time.Millisecond)
	procMouseEvent.Call(mouseEventFLeftUp, 0, 0, 0, 0)
}

func clickRight() {
	procMouseEvent.Call(mouseEventFRightDown, 0, 0, 0, 0)
	time.Sleep(15 * time.Millisecond)
	procMouseEvent.Call(mouseEventFRightUp, 0, 0, 0, 0)
}

func isDotaActive() bool {
	hwnd, _, _ := procGetForegroundWin.Call()
	if hwnd == 0 {
		return false
	}
	buf := make([]uint16, 256)
	n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return false
	}
	title := syscall.UTF16ToString(buf[:n])
	return strings.EqualFold(title, "Dota 2")
}

func main() {
	triggerKey := uint16(vkF8)

	fmt.Println("=== Калибровка для Dota 2 ===")
	fmt.Println("1. Зайди в игру, наведи курсор на закреплённый слот покупки (где ТП) и нажми F7...")
	buyPos := waitKeyPress(vkF7)
	fmt.Printf("   -> Слот покупки запомнен: X=%d, Y=%d\n\n", buyPos.X, buyPos.Y)

	fmt.Println("2. Наведи курсор на слот, куда падает предмет (ТП-слот / инвентарь / тайник) и нажми F7...")
	slotPos := waitKeyPress(vkF7)
	fmt.Printf("   -> Слот предмета запомнен: X=%d, Y=%d\n\n", slotPos.X, slotPos.Y)

	fmt.Println("3. Купи предмет, нажми по нему ПКМ, наведи на 'Продать' и нажми F7...")
	sellPos := waitKeyPress(vkF7)
	fmt.Printf("   -> Кнопка 'Продать' запомнена: X=%d, Y=%d\n\n", sellPos.X, sellPos.Y)

	fmt.Printf("Готово! В окне Dota 2 зажми F8 (покупает по %d шт. и продаёт). Ctrl+C для выхода.\n", buyCount)

	for {
		if isDotaActive() && isKeyDown(triggerKey) {
			origPos := getCursorPos()

			for isDotaActive() && isKeyDown(triggerKey) {
				// 1. Покупаем серию из 10 штук
				setCursorPos(buyPos)
				time.Sleep(15 * time.Millisecond)

				bought := 0
				for i := 0; i < buyCount; i++ {
					if !isDotaActive() || !isKeyDown(triggerKey) {
						break
					}
					clickRight()
					bought++
					time.Sleep(25 * time.Millisecond)
				}

				// 2. Продаём всё, что успели купить за этот заход
				if bought > 0 && isDotaActive() {
					time.Sleep(100 * time.Millisecond)

					setCursorPos(slotPos)
					time.Sleep(15 * time.Millisecond)
					clickRight()
					time.Sleep(70 * time.Millisecond)

					setCursorPos(sellPos)
					time.Sleep(15 * time.Millisecond)
					clickLeft()
					time.Sleep(80 * time.Millisecond)
				}
			}

			// Возврат курсора на место
			setCursorPos(origPos)
		}

		time.Sleep(10 * time.Millisecond)
	}
}