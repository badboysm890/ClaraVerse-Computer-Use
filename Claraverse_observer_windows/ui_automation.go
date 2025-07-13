package main

import (
	"fmt"
	"log"
	"strings"
	"syscall"
	"unsafe"
)

var (
	ole32                    = syscall.NewLazyDLL("ole32.dll")
	oleaut32                 = syscall.NewLazyDLL("oleaut32.dll")
	procCoInitialize         = ole32.NewProc("CoInitialize")
	procCoUninitialize       = ole32.NewProc("CoUninitialize")
	procCoCreateInstance     = ole32.NewProc("CoCreateInstance")
	procSysFreeString        = oleaut32.NewProc("SysFreeString")
	procSysAllocString       = oleaut32.NewProc("SysAllocString")
	procWindowFromPoint      = user32.NewProc("WindowFromPoint")
	procChildWindowFromPoint = user32.NewProc("ChildWindowFromPoint")
	procGetClassName         = user32.NewProc("GetClassNameW")
	procGetWindowRect        = user32.NewProc("GetWindowRect")
	procGetWindowLong        = user32.NewProc("GetWindowLongW")
	procSendMessage          = user32.NewProc("SendMessageW")
)

// Windows UI Automation GUIDs
var (
	CLSID_CUIAutomation = syscall.GUID{0xFF48DBA4, 0x60EF, 0x4201, [8]byte{0xAA, 0x87, 0x54, 0x10, 0x3E, 0xEF, 0x59, 0x4E}}
	IID_IUIAutomation   = syscall.GUID{0x30CBE57D, 0xD9D0, 0x452A, [8]byte{0xAB, 0x13, 0x7A, 0xC5, 0xAC, 0x48, 0x25, 0xEE}}
)

// Windows constants
const (
	WM_GETTEXT         = 0x000D
	WM_GETTEXTLENGTH   = 0x000E
	GWL_STYLE          = ^uintptr(16 - 1) // -16 as uintptr
	GWL_EXSTYLE        = ^uintptr(20 - 1) // -20 as uintptr
	WS_VISIBLE         = 0x10000000
	WS_DISABLED        = 0x08000000
	BS_PUSHBUTTON      = 0x00000000
	BS_DEFPUSHBUTTON   = 0x00000001
	BS_CHECKBOX        = 0x00000002
	BS_AUTOCHECKBOX    = 0x00000003
	BS_RADIOBUTTON     = 0x00000004
	BS_AUTORADIOBUTTON = 0x00000009
	ES_READONLY        = 0x00000800
	CBS_DROPDOWNLIST   = 0x00000003
)

type UIRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type UIAutomationElement struct {
	hwnd        uintptr
	className   string
	windowText  string
	controlType string
	bounds      UIRect
	isEnabled   bool
	isVisible   bool
	role        string
	value       string
	name        string
}

type UIAutomationDetector struct {
	initialized bool
}

func NewUIAutomationDetector() *UIAutomationDetector {
	detector := &UIAutomationDetector{}
	detector.initialize()
	return detector
}

func (uad *UIAutomationDetector) initialize() {
	ret, _, _ := procCoInitialize.Call(0)
	if ret == 0 {
		uad.initialized = true
		log.Println("UI Automation initialized successfully")
	} else {
		log.Printf("Failed to initialize COM: %x", ret)
	}
}

func (uad *UIAutomationDetector) cleanup() {
	if uad.initialized {
		procCoUninitialize.Call()
		uad.initialized = false
	}
}

func (uad *UIAutomationDetector) GetElementAtPoint(x, y int32) *UIAutomationElement {
	if !uad.initialized {
		return nil
	}

	// WindowFromPoint expects a POINT structure passed as a single 64-bit value
	// Pack x,y into a single uintptr (x in low 32 bits, y in high 32 bits)
	pointValue := uintptr(uint64(uint32(x)) | (uint64(uint32(y)) << 32))
	hwnd, _, _ := procWindowFromPoint.Call(pointValue)

	if hwnd == 0 {
		return nil
	}

	// Try to get the child window at the point - this takes hwnd and a POINT structure
	childPointValue := uintptr(uint64(uint32(x)) | (uint64(uint32(y)) << 32))
	childHwnd, _, _ := procChildWindowFromPoint.Call(hwnd, childPointValue)
	if childHwnd != 0 {
		hwnd = childHwnd
	}

	return uad.analyzeWindow(hwnd)
}

func (uad *UIAutomationDetector) analyzeWindow(hwnd uintptr) *UIAutomationElement {
	element := &UIAutomationElement{
		hwnd: hwnd,
	}

	// Get window class name
	classNameBuf := make([]uint16, 256)
	ret, _, _ := procGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&classNameBuf[0])), 256)
	if ret > 0 {
		element.className = syscall.UTF16ToString(classNameBuf)
	}

	// Get window text
	textLength, _, _ := procSendMessage.Call(hwnd, WM_GETTEXTLENGTH, 0, 0)
	if textLength > 0 {
		textBuf := make([]uint16, textLength+1)
		procSendMessage.Call(hwnd, WM_GETTEXT, uintptr(textLength+1), uintptr(unsafe.Pointer(&textBuf[0])))
		element.windowText = syscall.UTF16ToString(textBuf)
	}

	// Get window rectangle
	var rect UIRect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	element.bounds = rect

	// Get window style
	style, _, _ := procGetWindowLong.Call(hwnd, GWL_STYLE)
	element.isVisible = (style & WS_VISIBLE) != 0
	element.isEnabled = (style & WS_DISABLED) == 0

	// Determine control type and role based on class name and style
	element.controlType, element.role = uad.determineControlType(element.className, uint32(style))
	element.name = element.windowText
	element.value = element.windowText

	return element
}

func (uad *UIAutomationDetector) determineControlType(className string, style uint32) (string, string) {
	switch className {
	case "Button":
		buttonStyle := style & 0x0F
		switch buttonStyle {
		case BS_PUSHBUTTON, BS_DEFPUSHBUTTON:
			return "Button", "button"
		case BS_CHECKBOX, BS_AUTOCHECKBOX:
			return "CheckBox", "checkbox"
		case BS_RADIOBUTTON, BS_AUTORADIOBUTTON:
			return "RadioButton", "radio"
		default:
			return "Button", "button"
		}
	case "Edit":
		if (style & ES_READONLY) != 0 {
			return "Text", "textbox"
		}
		return "Edit", "textbox"
	case "Static":
		return "Text", "text"
	case "ComboBox":
		return "ComboBox", "combobox"
	case "ListBox":
		return "List", "listbox"
	case "ScrollBar":
		return "ScrollBar", "scrollbar"
	case "SysTreeView32":
		return "Tree", "tree"
	case "SysListView32":
		return "DataGrid", "grid"
	case "SysTabControl32":
		return "Tab", "tablist"
	case "ToolbarWindow32":
		return "ToolBar", "toolbar"
	case "msctls_statusbar32":
		return "StatusBar", "status"
	case "MenuBar", "#32768":
		return "MenuBar", "menubar"
	case "Chrome_WidgetWin_1", "Chrome_RenderWidgetHostHWND":
		return "WebView", "web-content"
	case "MozillaWindowClass":
		return "WebView", "web-content"
	case "ApplicationFrameWindow":
		return "ApplicationFrame", "window"
	case "Windows.UI.Composition.DesktopWindowContentBridge":
		return "ModernUI", "generic"
	case "Notepad":
		return "TextEditor", "textbox"
	case "WordPadClass":
		return "TextEditor", "textbox"
	case "XLMAIN":
		return "Spreadsheet", "grid"
	case "OpusApp":
		return "Document", "document"
	case "Photoshop":
		return "ImageEditor", "canvas"
	case "ConsoleWindowClass":
		return "Terminal", "terminal"
	case "VirtualConsoleClass":
		return "Terminal", "terminal"
	default:
		// Try to infer from class name patterns
		lowerClassName := strings.ToLower(className)
		if strings.Contains(lowerClassName, "edit") {
			return "Edit", "textbox"
		} else if strings.Contains(lowerClassName, "button") {
			return "Button", "button"
		} else if strings.Contains(lowerClassName, "list") {
			return "List", "listbox"
		} else if strings.Contains(lowerClassName, "tree") {
			return "Tree", "tree"
		} else if strings.Contains(lowerClassName, "web") || strings.Contains(lowerClassName, "browser") {
			return "WebView", "web-content"
		} else if strings.Contains(lowerClassName, "text") {
			return "Text", "text"
		}
		return "Unknown", "generic"
	}
}

func (uad *UIAutomationDetector) GetDetailedElementInfo(element *UIAutomationElement) map[string]interface{} {
	info := map[string]interface{}{
		"hwnd":         fmt.Sprintf("0x%X", element.hwnd),
		"class_name":   element.className,
		"window_text":  element.windowText,
		"control_type": element.controlType,
		"role":         element.role,
		"name":         element.name,
		"value":        element.value,
		"bounds": map[string]int32{
			"left":   element.bounds.Left,
			"top":    element.bounds.Top,
			"right":  element.bounds.Right,
			"bottom": element.bounds.Bottom,
		},
		"width":      element.bounds.Right - element.bounds.Left,
		"height":     element.bounds.Bottom - element.bounds.Top,
		"is_enabled": element.isEnabled,
		"is_visible": element.isVisible,
	}

	// Add additional properties based on control type
	switch element.controlType {
	case "Button":
		info["button_type"] = uad.getButtonType(element.hwnd)
	case "Edit":
		info["is_multiline"] = uad.isMultilineEdit(element.hwnd)
		info["is_password"] = uad.isPasswordField(element.hwnd)
	case "CheckBox":
		info["is_checked"] = uad.isCheckboxChecked(element.hwnd)
	case "RadioButton":
		info["is_selected"] = uad.isRadioButtonSelected(element.hwnd)
	}

	return info
}

func (uad *UIAutomationDetector) getButtonType(hwnd uintptr) string {
	style, _, _ := procGetWindowLong.Call(hwnd, GWL_STYLE)
	buttonStyle := uint32(style) & 0x0F

	switch buttonStyle {
	case BS_DEFPUSHBUTTON:
		return "default"
	case BS_PUSHBUTTON:
		return "normal"
	default:
		return "unknown"
	}
}

func (uad *UIAutomationDetector) isMultilineEdit(hwnd uintptr) bool {
	style, _, _ := procGetWindowLong.Call(hwnd, GWL_STYLE)
	return (uint32(style) & 0x0004) != 0 // ES_MULTILINE
}

func (uad *UIAutomationDetector) isPasswordField(hwnd uintptr) bool {
	style, _, _ := procGetWindowLong.Call(hwnd, GWL_STYLE)
	return (uint32(style) & 0x0020) != 0 // ES_PASSWORD
}

func (uad *UIAutomationDetector) isCheckboxChecked(hwnd uintptr) bool {
	result, _, _ := procSendMessage.Call(hwnd, 0x00F0, 0, 0) // BM_GETCHECK
	return result == 1
}

func (uad *UIAutomationDetector) isRadioButtonSelected(hwnd uintptr) bool {
	result, _, _ := procSendMessage.Call(hwnd, 0x00F0, 0, 0) // BM_GETCHECK
	return result == 1
}

// Global UI Automation detector instance
var globalUIDetector *UIAutomationDetector

func initializeUIAutomation() {
	globalUIDetector = NewUIAutomationDetector()
}

func cleanupUIAutomation() {
	if globalUIDetector != nil {
		globalUIDetector.cleanup()
	}
}
