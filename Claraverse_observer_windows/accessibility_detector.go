package main

import (
	"fmt"
	"log"
	"syscall"
	"unsafe"
)

var (
	oleacc                         = syscall.NewLazyDLL("oleacc.dll")
	procAccessibleObjectFromPoint  = oleacc.NewProc("AccessibleObjectFromPoint")
	procAccessibleObjectFromWindow = oleacc.NewProc("AccessibleObjectFromWindow")
	procGetRoleText                = oleacc.NewProc("GetRoleTextW")
	procGetStateText               = oleacc.NewProc("GetStateTextW")
)

// IAccessible constants
const (
	OBJID_CLIENT = 0xFFFFFFFC
	OBJID_WINDOW = 0x00000000
	CHILDID_SELF = 0
)

// Accessibility roles
const (
	ROLE_SYSTEM_PUSHBUTTON  = 0x2B
	ROLE_SYSTEM_CHECKBUTTON = 0x2C
	ROLE_SYSTEM_RADIOBUTTON = 0x2D
	ROLE_SYSTEM_COMBOBOX    = 0x2E
	ROLE_SYSTEM_TEXT        = 0x2A
	ROLE_SYSTEM_STATICTEXT  = 0x29
	ROLE_SYSTEM_LINK        = 0x1E
	ROLE_SYSTEM_MENUITEM    = 0x0C
	ROLE_SYSTEM_LISTITEM    = 0x22
	ROLE_SYSTEM_TREEITEM    = 0x24
	ROLE_SYSTEM_TABITEM     = 0x25
	ROLE_SYSTEM_WINDOW      = 0x09
	ROLE_SYSTEM_CLIENT      = 0x0A
	ROLE_SYSTEM_DOCUMENT    = 0x0F
)

// Accessibility states
const (
	STATE_SYSTEM_CHECKED     = 0x00000010
	STATE_SYSTEM_SELECTED    = 0x00000002
	STATE_SYSTEM_FOCUSED     = 0x00000004
	STATE_SYSTEM_PRESSED     = 0x00000008
	STATE_SYSTEM_UNAVAILABLE = 0x00000001
	STATE_SYSTEM_INVISIBLE   = 0x00008000
	STATE_SYSTEM_READONLY    = 0x00000040
)

type AccessibilityInfo struct {
	Name             string            `json:"name"`
	Description      string            `json:"description"`
	Role             string            `json:"role"`
	RoleID           uint32            `json:"role_id"`
	State            string            `json:"state"`
	StateID          uint32            `json:"state_id"`
	Value            string            `json:"value"`
	Help             string            `json:"help"`
	KeyboardShortcut string            `json:"keyboard_shortcut"`
	Location         UIRect            `json:"location"`
	Properties       map[string]string `json:"properties"`
}

type AccessibilityDetector struct {
	initialized bool
}

func NewAccessibilityDetector() *AccessibilityDetector {
	detector := &AccessibilityDetector{
		initialized: true,
	}
	return detector
}

func (ad *AccessibilityDetector) GetAccessibilityInfo(hwnd uintptr, x, y int32) *AccessibilityInfo {
	if !ad.initialized {
		return nil
	}

	// Try to get accessibility object from point
	point := POINT{X: x, Y: y}

	var pAcc uintptr
	var varChild uintptr

	ret, _, _ := procAccessibleObjectFromPoint.Call(
		uintptr(unsafe.Pointer(&point)),
		uintptr(unsafe.Pointer(&pAcc)),
		uintptr(unsafe.Pointer(&varChild)),
	)

	if ret != 0 || pAcc == 0 {
		// Fallback to getting accessibility object from window
		ret, _, _ = procAccessibleObjectFromWindow.Call(
			hwnd,
			OBJID_CLIENT,
			uintptr(unsafe.Pointer(&pAcc)),
		)

		if ret != 0 || pAcc == 0 {
			return nil
		}
	}

	return ad.extractAccessibilityInfo(pAcc, varChild)
}

func (ad *AccessibilityDetector) extractAccessibilityInfo(pAcc uintptr, varChild uintptr) *AccessibilityInfo {
	info := &AccessibilityInfo{
		Properties: make(map[string]string),
	}

	// Get accessibility properties through IAccessible interface
	// Note: This is a simplified implementation
	// In a full implementation, we would need to properly implement COM interface calls

	// For now, we'll return basic info with placeholders for the actual COM calls
	info.Name = ad.getAccessibleName(pAcc, varChild)
	info.Description = ad.getAccessibleDescription(pAcc, varChild)
	info.Role = ad.getAccessibleRole(pAcc, varChild)
	info.State = ad.getAccessibleState(pAcc, varChild)
	info.Value = ad.getAccessibleValue(pAcc, varChild)
	info.Help = ad.getAccessibleHelp(pAcc, varChild)
	info.KeyboardShortcut = ad.getAccessibleKeyboardShortcut(pAcc, varChild)
	info.Location = ad.getAccessibleLocation(pAcc, varChild)

	return info
}

func (ad *AccessibilityDetector) getAccessibleName(pAcc uintptr, varChild uintptr) string {
	// This would normally call get_accName through COM interface
	// For now, return placeholder
	return "Accessible Name"
}

func (ad *AccessibilityDetector) getAccessibleDescription(pAcc uintptr, varChild uintptr) string {
	// This would normally call get_accDescription through COM interface
	return "Accessible Description"
}

func (ad *AccessibilityDetector) getAccessibleRole(pAcc uintptr, varChild uintptr) string {
	// This would normally call get_accRole through COM interface
	// Then use GetRoleText to convert role ID to text
	return "button" // placeholder
}

func (ad *AccessibilityDetector) getAccessibleState(pAcc uintptr, varChild uintptr) string {
	// This would normally call get_accState through COM interface
	// Then use GetStateText to convert state ID to text
	return "normal" // placeholder
}

func (ad *AccessibilityDetector) getAccessibleValue(pAcc uintptr, varChild uintptr) string {
	// This would normally call get_accValue through COM interface
	return ""
}

func (ad *AccessibilityDetector) getAccessibleHelp(pAcc uintptr, varChild uintptr) string {
	// This would normally call get_accHelp through COM interface
	return ""
}

func (ad *AccessibilityDetector) getAccessibleKeyboardShortcut(pAcc uintptr, varChild uintptr) string {
	// This would normally call get_accKeyboardShortcut through COM interface
	return ""
}

func (ad *AccessibilityDetector) getAccessibleLocation(pAcc uintptr, varChild uintptr) UIRect {
	// This would normally call accLocation through COM interface
	return UIRect{Left: 0, Top: 0, Right: 0, Bottom: 0}
}

func (ad *AccessibilityDetector) getRoleText(roleID uint32) string {
	textBuf := make([]uint16, 256)
	ret, _, _ := procGetRoleText.Call(
		uintptr(roleID),
		uintptr(unsafe.Pointer(&textBuf[0])),
		256,
	)

	if ret > 0 {
		return syscall.UTF16ToString(textBuf)
	}

	return fmt.Sprintf("Role_%d", roleID)
}

func (ad *AccessibilityDetector) getStateText(stateID uint32) string {
	textBuf := make([]uint16, 256)
	ret, _, _ := procGetStateText.Call(
		uintptr(stateID),
		uintptr(unsafe.Pointer(&textBuf[0])),
		256,
	)

	if ret > 0 {
		return syscall.UTF16ToString(textBuf)
	}

	return fmt.Sprintf("State_%d", stateID)
}

// Enhanced UI element detection that combines Win32 and Accessibility APIs
func (uad *UIAutomationDetector) GetEnhancedElementAtPoint(x, y int32) *UIElement {
	// Get basic element info
	basicElement := uad.GetElementAtPoint(x, y)
	if basicElement == nil {
		return nil
	}

	// Get accessibility info
	accessibilityDetector := NewAccessibilityDetector()
	accessibilityInfo := accessibilityDetector.GetAccessibilityInfo(basicElement.hwnd, x, y)

	// Enhance the basic element with accessibility information
	if accessibilityInfo != nil {
		// Use accessibility name if available and more descriptive
		if accessibilityInfo.Name != "" && accessibilityInfo.Name != "Accessible Name" {
			basicElement.name = accessibilityInfo.Name
		}

		// Use accessibility role if more specific
		if accessibilityInfo.Role != "" && accessibilityInfo.Role != "button" {
			basicElement.role = accessibilityInfo.Role
		}

		// Use accessibility value if available
		if accessibilityInfo.Value != "" {
			basicElement.value = accessibilityInfo.Value
		}
	}

	// Get window info directly here instead of using external functions
	var processID uint32
	procGetWindowThreadProcessId.Call(basicElement.hwnd, uintptr(unsafe.Pointer(&processID)))

	textBuf := make([]uint16, 256)
	procGetWindowText.Call(basicElement.hwnd, uintptr(unsafe.Pointer(&textBuf[0])), 256)
	windowTitle := syscall.UTF16ToString(textBuf)

	// Convert to UIElement format
	return &UIElement{
		Role: basicElement.role,
		Name: basicElement.name,
		Bounds: [4]float64{
			float64(basicElement.bounds.Left),
			float64(basicElement.bounds.Top),
			float64(basicElement.bounds.Right),
			float64(basicElement.bounds.Bottom),
		},
		ProcessID:       processID,
		WindowTitle:     windowTitle,
		ApplicationName: windowTitle, // Use window title as app name for now
		URL:             "",          // No URL detection at this level
	}
}

// Global accessibility detector
var globalAccessibilityDetector *AccessibilityDetector

func initializeAccessibilityDetection() {
	globalAccessibilityDetector = NewAccessibilityDetector()
	log.Println("Accessibility detection initialized")
}

func cleanupAccessibilityDetection() {
	if globalAccessibilityDetector != nil {
		globalAccessibilityDetector.initialized = false
		log.Println("Accessibility detection cleaned up")
	}
}
