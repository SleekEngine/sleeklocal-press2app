//go:build windows

package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/tray"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	webview2ClientGUID  = `{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	webview2DownloadURL = "https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download-section"

	mbYesNo       = 0x00000004
	mbIconWarning = 0x00000030
	mbIconError   = 0x00000010
	mbOK          = 0x00000000
	idYes         = 6

	wmSetIcon = 0x0080
	iconSmall = 0
	iconBig   = 1

	dwmwaUseImmersiveDarkMode   = 20
	dwmwaWindowCornerPreference = 33
	dwmwaBorderColor            = 34
	dwmwcpRound                 = 2

	dwmBorderColorLight = 0x00E1D5CB // BGR for #CBD5E1 (soft slate)
	dwmBorderColorDark  = 0x00352A26 // BGR for #262A35
)

var (
	modUser32Desktop             = windows.NewLazySystemDLL("user32.dll")
	modShell32Desktop            = windows.NewLazySystemDLL("shell32.dll")
	modDwmapiDesktop             = windows.NewLazySystemDLL("dwmapi.dll")
	procMessageBoxW              = modUser32Desktop.NewProc("MessageBoxW")
	procShellExecuteW            = modShell32Desktop.NewProc("ShellExecuteW")
	procFindWindowDesktopW       = modUser32Desktop.NewProc("FindWindowW")
	procSendMessageDesktopW      = modUser32Desktop.NewProc("SendMessageW")
	procCreateIconFromResDesktop = modUser32Desktop.NewProc("CreateIconFromResourceEx")
	procDwmExtendFrameIntoClient = modDwmapiDesktop.NewProc("DwmExtendFrameIntoClientArea")
	procDwmSetWindowAttribute    = modDwmapiDesktop.NewProc("DwmSetWindowAttribute")
)

type dwmMargins struct {
	Left, Right, Top, Bottom int32
}

// DetectWebView2Version checks Microsoft Edge WebView2 Runtime registry keys.
func DetectWebView2Version() (string, bool) {
	if custom := strings.TrimSpace(os.Getenv("WEBVIEW2_BROWSER_EXECUTABLE_FOLDER")); custom != "" {
		if fi, err := os.Stat(custom); err == nil && fi.IsDir() {
			return "fixed:" + custom, true
		}
	}
	type regTarget struct {
		root registry.Key
		path string
	}
	targets := []regTarget{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\` + webview2ClientGUID},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\EdgeUpdate\Clients\` + webview2ClientGUID},
		{registry.CURRENT_USER, `Software\Microsoft\EdgeUpdate\Clients\` + webview2ClientGUID},
	}
	for _, t := range targets {
		k, err := registry.OpenKey(t.root, t.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		pv, _, err := k.GetStringValue("pv")
		_ = k.Close()
		v := strings.TrimSpace(pv)
		if err == nil && v != "" && v != "0.0.0.0" {
			return v, true
		}
	}
	return "", false
}

// EnsureWebView2OrPrompt verifies WebView2 Runtime is installed before launching Wails.
func EnsureWebView2OrPrompt() bool {
	if _, ok := DetectWebView2Version(); ok {
		return true
	}
	msg := "SleekLocal Press2App Desktop requires the Microsoft Edge WebView2 Runtime.\n\n" +
		"Note: The CLI (`slpress2app`) and MCP server (`slpress2app mcp`) work without WebView2.\n\n" +
		"Open Microsoft's official WebView2 Runtime download page now?\n\n" + webview2DownloadURL
	if showMessageBox("SleekLocal Press2App — WebView2 Required", msg, mbYesNo|mbIconWarning) == idYes {
		_ = OpenExternalTarget(webview2DownloadURL)
	}
	return false
}

// ShowFatalErrorDialog shows a native Win32 error box.
func ShowFatalErrorDialog(title, message string) {
	_ = showMessageBox(title, message, mbOK|mbIconError)
}

func showMessageBox(title, text string, flags uint32) int {
	tPtr, _ := windows.UTF16PtrFromString(title)
	mPtr, _ := windows.UTF16PtrFromString(text)
	r1, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(mPtr)), uintptr(unsafe.Pointer(tPtr)), uintptr(flags))
	return int(r1)
}

// ValidateOpenURL allows only https:// URLs or local development http:// URLs
// (127.0.0.1, localhost,::1, *.test) and blocks file:, UNC, ms-*, search-ms:, javascript:.
func ValidateOpenURL(rawURL string) (string, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || strings.ContainsAny(trimmed, "\r\n\x00") {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "URL is empty or contains invalid characters.", "", false)
	}
	if strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, `//`) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Refusing UNC path in OpenURL.", "", false)
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid URL %q.", trimmed), "Only https:// or local dev http:// URLs are allowed.", false)
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	switch scheme {
	case "https":
		return u.String(), nil
	case "http":
		if host == "127.0.0.1" || host == "localhost" || host == "::1" || strings.HasSuffix(host, ".test") {
			return u.String(), nil
		}
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Refusing insecure http:// URL %q.", trimmed), "Only https:// or local 127.0.0.1 / localhost / *.test URLs are allowed.", false)
	default:
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Refusing unsupported URL scheme %q.", scheme), "Only https:// or local dev http:// URLs are allowed.", false)
	}
}

// ValidateOpenFolder verifies folderPath is an existing local directory (never a UNC path or file).
func ValidateOpenFolder(folderPath string) (string, error) {
	trimmed := strings.TrimSpace(folderPath)
	if trimmed == "" || strings.ContainsAny(trimmed, "\r\n\x00") {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Folder path cannot be empty.", "", false)
	}
	if strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, `//`) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Refusing UNC path in OpenFolder.", "Choose a local folder.", false)
	}
	absPath, err := filepath.Abs(trimmed)
	if err != nil {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid folder path %q: %v", trimmed, err), "", false)
	}
	cleaned := filepath.Clean(absPath)
	fi, err := os.Stat(cleaned)
	if err != nil {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Folder %q does not exist.", cleaned), "", false)
	}
	if !fi.IsDir() {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Path %q is not a directory.", cleaned), "OpenFolder only opens existing directories.", false)
	}
	return cleaned, nil
}

// OpenLocalFolder opens a validated local directory directly via explorer.exe (never arbitrary ShellExecuteW).
func OpenLocalFolder(folderPath string) (string, error) {
	cleaned, err := ValidateOpenFolder(folderPath)
	if err != nil {
		return "", err
	}
	cmd := exec.Command("explorer.exe", cleaned)
	if err := cmd.Start(); err != nil {
		return "", err
	}
	if cmd.Process != nil {
		_ = cmd.Process.Release()
	}
	return cleaned, nil
}

// OpenExternalTarget opens a validated URL via Win32 ShellExecuteW.
func OpenExternalTarget(target string) error {
	safeURL, err := ValidateOpenURL(target)
	if err != nil {
		return err
	}
	verbPtr, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	targetPtr, err := windows.UTF16PtrFromString(safeURL)
	if err != nil {
		return err
	}
	r1, _, callErr := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verbPtr)), uintptr(unsafe.Pointer(targetPtr)), 0, 0, 1)
	if r1 <= 32 {
		return fmt.Errorf("ShellExecuteW(%s) failed (code %d): %v", safeURL, r1, callErr)
	}
	return nil
}

// ApplyWindowAppIcon assigns press2app.ico frames to the Wails window & taskbar icon.
func ApplyWindowAppIcon(windowTitle string) {
	titlePtr, err := windows.UTF16PtrFromString(windowTitle)
	if err != nil {
		return
	}
	hwnd, _, _ := procFindWindowDesktopW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return
	}
	createIcon := func(size int) uintptr {
		data, dim := tray.AppIconResource(size)
		if len(data) == 0 {
			return 0
		}
		hicon, _, _ := procCreateIconFromResDesktop.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 1, 0x00030000, uintptr(dim), uintptr(dim), 0)
		return hicon
	}
	if hSmall := createIcon(16); hSmall != 0 {
		_, _, _ = procSendMessageDesktopW.Call(hwnd, wmSetIcon, iconSmall, hSmall)
	}
	if hBig := createIcon(48); hBig != 0 {
		_, _, _ = procSendMessageDesktopW.Call(hwnd, wmSetIcon, iconBig, hBig)
	}
}

// ApplyFramelessWindowPolish restores native Windows 10/11 DWM drop shadow and Win11 rounded corners.
func ApplyFramelessWindowPolish(windowTitle string) {
	titlePtr, err := windows.UTF16PtrFromString(windowTitle)
	if err != nil {
		return
	}
	hwnd, _, _ := procFindWindowDesktopW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return
	}
	m := dwmMargins{Left: 1, Right: 1, Top: 1, Bottom: 1}
	_, _, _ = procDwmExtendFrameIntoClient.Call(hwnd, uintptr(unsafe.Pointer(&m)))
	pref := uint32(dwmwcpRound)
	_, _, _ = procDwmSetWindowAttribute.Call(hwnd, dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&pref)), unsafe.Sizeof(pref))
}

// SyncWindowThemeChrome aligns Windows 11 DWM immersive dark mode and window border color
// with the Studio's active Light/Dark theme so Light mode never displays a harsh black border.
func SyncWindowThemeChrome(windowTitle string, dark bool) {
	titlePtr, err := windows.UTF16PtrFromString(windowTitle)
	if err != nil {
		return
	}
	hwnd, _, _ := procFindWindowDesktopW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return
	}
	var darkVal uint32
	borderColor := uint32(dwmBorderColorLight)
	if dark {
		darkVal = 1
		borderColor = uint32(dwmBorderColorDark)
	}
	_, _, _ = procDwmSetWindowAttribute.Call(hwnd, dwmwaUseImmersiveDarkMode, uintptr(unsafe.Pointer(&darkVal)), unsafe.Sizeof(darkVal))
	_, _, _ = procDwmSetWindowAttribute.Call(hwnd, dwmwaBorderColor, uintptr(unsafe.Pointer(&borderColor)), unsafe.Sizeof(borderColor))
}
