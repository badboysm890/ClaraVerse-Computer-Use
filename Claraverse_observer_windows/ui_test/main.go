package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	procGetCursorPos             = user32.NewProc("GetCursorPos")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowText            = user32.NewProc("GetWindowTextW")
	procWindowFromPoint          = user32.NewProc("WindowFromPoint")
	procChildWindowFromPoint     = user32.NewProc("ChildWindowFromPoint")
	procGetClassName             = user32.NewProc("GetClassNameW")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procGetWindowLong            = user32.NewProc("GetWindowLongW")
	procSendMessage              = user32.NewProc("SendMessageW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
)

type POINT struct {
	X int32
	Y int32
}

type RECT struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

const (
	WM_GETTEXT       = 0x000D
	WM_GETTEXTLENGTH = 0x000E
	GWL_STYLE        = ^uintptr(16 - 1)
	WS_VISIBLE       = 0x10000000
	WS_DISABLED      = 0x08000000
)

func getMousePosition() (int32, int32) {
	var point POINT
	ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&point)))
	if ret == 0 {
		return 0, 0
	}
	return point.X, point.Y
}

func getElementAtPoint(x, y int32) (string, string, string, RECT) {
	point := POINT{X: x, Y: y}
	hwnd, _, _ := procWindowFromPoint.Call(uintptr(unsafe.Pointer(&point)))

	if hwnd == 0 {
		return "", "", "", RECT{}
	}

	// Try to get child window
	childHwnd, _, _ := procChildWindowFromPoint.Call(hwnd, uintptr(unsafe.Pointer(&point)))
	if childHwnd != 0 {
		hwnd = childHwnd
	}

	// Get class name
	classNameBuf := make([]uint16, 256)
	ret, _, _ := procGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&classNameBuf[0])), 256)
	className := ""
	if ret > 0 {
		className = syscall.UTF16ToString(classNameBuf)
	}

	// Get window text
	textLength, _, _ := procSendMessage.Call(hwnd, WM_GETTEXTLENGTH, 0, 0)
	windowText := ""
	if textLength > 0 {
		textBuf := make([]uint16, textLength+1)
		procSendMessage.Call(hwnd, WM_GETTEXT, uintptr(textLength+1), uintptr(unsafe.Pointer(&textBuf[0])))
		windowText = syscall.UTF16ToString(textBuf)
	}

	// Get window rectangle
	var rect RECT
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))

	// Determine element type
	elementType := determineElementType(className)

	return className, windowText, elementType, rect
}

func determineElementType(className string) string {
	switch className {
	case "Button":
		return "Button"
	case "Edit":
		return "TextBox"
	case "Static":
		return "Text"
	case "ComboBox":
		return "ComboBox"
	case "ListBox":
		return "ListBox"
	case "SysTreeView32":
		return "TreeView"
	case "SysListView32":
		return "ListView"
	case "SysTabControl32":
		return "TabControl"
	case "ToolbarWindow32":
		return "Toolbar"
	case "Chrome_WidgetWin_1", "Chrome_RenderWidgetHostHWND":
		return "WebContent"
	case "MozillaWindowClass":
		return "WebContent"
	default:
		return "Unknown"
	}
}

func getCurrentWindow() string {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return ""
	}

	textBuf := make([]uint16, 256)
	procGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&textBuf[0])), 256)
	return syscall.UTF16ToString(textBuf)
}

func main() {
	fmt.Println("=== REAL UI Element Detection Test ===")
	fmt.Println("Move your mouse over different UI elements!")
	fmt.Println("You'll see ACTUAL element information, not fake data!")
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	lastInfo := ""

	for {
		x, y := getMousePosition()
		className, windowText, elementType, rect := getElementAtPoint(x, y)
		windowTitle := getCurrentWindow()

		if className != "" {
			currentInfo := fmt.Sprintf("Type: %s, Class: %s, Text: '%s', Bounds: [%d,%d,%d,%d], Window: %s",
				elementType, className, windowText, rect.Left, rect.Top, rect.Right, rect.Bottom, windowTitle)

			if currentInfo != lastInfo {
				fmt.Printf("🎯 Mouse at (%d, %d) -> %s\n", x, y, currentInfo)
				lastInfo = currentInfo
			}
		}

		time.Sleep(200 * time.Millisecond)
	}
}
