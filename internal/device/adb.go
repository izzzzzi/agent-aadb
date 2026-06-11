package device

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/izzzzzi/agent-aadb/internal/session"
)

// ADB wraps the adb command-line tool.
type ADB struct {
	Path   string
	Serial string
}

func NewADB(serial string) *ADB {
	return &ADB{
		Path:   findADB(),
		Serial: serial,
	}
}

func findADB() string {
	path, err := exec.LookPath("adb")
	if err == nil {
		return path
	}
	return "adb" // fallback, let OS find it
}

// Shell runs an adb shell command and returns stdout.
func (a *ADB) Shell(cmd string) (string, string, error) {
	return a.run("shell", cmd)
}

// Exec runs a raw adb command with the given arguments.
func (a *ADB) Exec(args ...string) (string, string, error) {
	return a.run(args...)
}

func (a *ADB) run(args ...string) (string, string, error) {
	adbArgs := []string{}
	if a.Serial != "" {
		adbArgs = append(adbArgs, "-s", a.Serial)
	}
	adbArgs = append(adbArgs, args...)

	cmd := exec.Command(a.Path, adbArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return strings.TrimRight(stdout.String(), "\n"), strings.TrimRight(stderr.String(), "\n"), err
}

// ListDevices returns connected device serials.
func ListDevices() ([]string, error) {
	adb := NewADB("")
	stdout, stderr, err := adb.Exec("devices")
	if err != nil {
		return nil, fmt.Errorf("adb devices: %s: %w", stderr, err)
	}
	var devices []string
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasSuffix(line, "\tdevice") || strings.HasSuffix(line, " device") {
			parts := strings.Fields(line)
			if len(parts) >= 1 {
				devices = append(devices, parts[0])
			}
		}
	}
	return devices, nil
}

// GetDeviceInfo collects device information.
func GetDeviceInfo(serial string) (session.DeviceInfo, error) {
	adb := NewADB(serial)
	info := session.DeviceInfo{Serial: serial}

	// Get device properties via getprop
	stdout, _, err := adb.Shell("getprop")
	if err != nil {
		return info, fmt.Errorf("getprop failed: %w", err)
	}

	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			value = strings.Trim(value, "[]")

			switch key {
			case "[ro.product.model]":
				info.Model = value
			case "[ro.product.manufacturer]":
				info.Manufacturer = value
			case "[ro.build.version.sdk]":
				if v, err := strconv.Atoi(value); err == nil {
					info.APILevel = v
				}
			case "[ro.build.version.release]":
				info.AndroidVer = value
			case "[ro.product.name]":
				info.Product = value
			case "[ro.product.device]":
				info.Device = value
			}
		}
	}

	// Get battery level
	stdout, _, _ = adb.Shell("dumpsys battery")
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "level:") {
			levelStr := strings.TrimSpace(strings.TrimPrefix(line, "level:"))
			if v, err := strconv.Atoi(levelStr); err == nil {
				info.BatteryLevel = v
			}
		}
	}

	// Get screen size
	stdout, _, _ = adb.Shell("wm size")
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Physical size:") {
			info.ScreenSize = strings.TrimSpace(strings.TrimPrefix(line, "Physical size:"))
		}
	}

	// Get orientation
	stdout, _, _ = adb.Shell("dumpsys input | grep SurfaceOrientation")
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "SurfaceOrientation") {
			parts := strings.Fields(line)
			if len(parts) > 0 {
				rot := parts[len(parts)-1]
				switch rot {
				case "0":
					info.Orientation = "portrait"
				case "1":
					info.Orientation = "landscape"
				case "2":
					info.Orientation = "portrait_reverse"
				case "3":
					info.Orientation = "landscape_reverse"
				}
			}
		}
	}

	return info, nil
}

// IsDeviceAvailable checks if the device is reachable.
func IsDeviceAvailable(serial string) bool {
	adb := NewADB(serial)
	stdout, _, err := adb.Exec("get-state")
	return err == nil && strings.TrimSpace(stdout) == "device"
}

// GetScreenSize returns width and height.
func GetScreenSize(serial string) (int, int, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Shell("wm size")
	if err != nil {
		return 0, 0, err
	}
	re := regexp.MustCompile(`(\d+)x(\d+)`)
	matches := re.FindStringSubmatch(stdout)
	if len(matches) >= 3 {
		w, _ := strconv.Atoi(matches[1])
		h, _ := strconv.Atoi(matches[2])
		return w, h, nil
	}
	return 0, 0, errors.New("could not parse screen size")
}

// WirelessConnect connects to a device over TCP/IP.
func WirelessConnect(ipPort string) (string, error) {
	adb := NewADB("")
	stdout, stderr, err := adb.Exec("connect", ipPort)
	if err != nil {
		return "", fmt.Errorf("connect failed: %s: %w", stderr, err)
	}
	return stdout, nil
}

// GetPackageList returns installed packages.
func GetPackageList(serial string, all bool) ([]string, error) {
	adb := NewADB(serial)
	cmd := "pm list packages"
	if !all {
		cmd += " -3"
	}
	stdout, _, err := adb.Shell(cmd)
	if err != nil {
		return nil, err
	}
	var pkgs []string
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package:") {
			pkgs = append(pkgs, strings.TrimPrefix(line, "package:"))
		}
	}
	return pkgs, nil
}

// InstallAPK installs an APK file.
func InstallAPK(serial, apkPath string) (string, error) {
	adb := NewADB(serial)
	stdout, stderr, err := adb.Exec("install", apkPath)
	if err != nil {
		return "", fmt.Errorf("%s: %w", stderr, err)
	}
	return stdout, nil
}

// UninstallPackage uninstalls a package.
func UninstallPackage(serial, pkg string) (string, error) {
	adb := NewADB(serial)
	stdout, stderr, err := adb.Exec("uninstall", pkg)
	if err != nil {
		return "", fmt.Errorf("%s: %w", stderr, err)
	}
	return stdout, nil
}

// LaunchApp launches an app by package name.
func LaunchApp(serial, pkg, activity string) (string, error) {
	adb := NewADB(serial)
	intent := pkg
	if activity != "" {
		intent = pkg + "/" + activity
	}
	stdout, stderr, err := adb.Shell(fmt.Sprintf("am start -n %s", intent))
	if err != nil {
		return "", fmt.Errorf("%s: %w", stderr, err)
	}
	return stdout, nil
}

// ForceStop stops an app.
func ForceStop(serial, pkg string) (string, error) {
	adb := NewADB(serial)
	stdout, stderr, err := adb.Shell(fmt.Sprintf("am force-stop %s", pkg))
	if err != nil {
		return "", fmt.Errorf("%s: %w", stderr, err)
	}
	return stdout, nil
}

// ScreenOn turns the screen on.
func ScreenOn(serial string) (string, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Shell("input keyevent 224") // KEYCODE_WAKEUP
	return stdout, err
}

// ScreenOff turns the screen off.
func ScreenOff(serial string) (string, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Shell("input keyevent 223") // KEYCODE_SLEEP
	return stdout, err
}

// ScreenState returns whether the screen is on.
func ScreenState(serial string) (bool, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Shell("dumpsys power | grep 'mScreenOn=true\\|mDreamingLockscreen=true\\|Display Power: state=ON'")
	return strings.TrimSpace(stdout) != "", err
}

// SetRotation sets screen rotation.
func SetRotation(serial, rotation string) (string, error) {
	adb := NewADB(serial)
	var key int
	switch rotation {
	case "portrait", "0":
		key = 0
	case "landscape", "1":
		key = 1
	case "portrait_reverse", "2":
		key = 2
	case "landscape_reverse", "3":
		key = 3
	default:
		return "", fmt.Errorf("invalid rotation: %s", rotation)
	}
	stdout, _, err := adb.Shell(fmt.Sprintf("settings put system user_rotation %d", key))
	return stdout, err
}

// TakeScreenshot captures a screenshot as PNG bytes.
func TakeScreenshot(serial string) ([]byte, error) {
	adb := NewADB(serial)
	// Use screencap which outputs raw PNG to stdout
	stdout, stderr, err := adb.Exec("exec-out", "screencap", "-p")
	if err != nil {
		return nil, fmt.Errorf("screenshot failed: %s: %w", stderr, err)
	}
	return []byte(stdout), nil
}

// DumpUIHierarchy returns the raw UI XML hierarchy.
func DumpUIHierarchy(serial string) (string, error) {
	adb := NewADB(serial)
	stdout, stderr, err := adb.Shell("uiautomator dump /dev/tty")
	if err != nil {
		return "", fmt.Errorf("uiautomator dump failed: %s: %w", stderr, err)
	}
	return stdout, nil
}

// DumpUIHierarchyToFile dumps UI hierarchy to a temp file and returns content.
func DumpUIHierarchyToFile(serial string) (string, error) {
	adb := NewADB(serial)
	// First dump to device
	_, _, err := adb.Shell("uiautomator dump /data/local/tmp/uidump.xml")
	if err != nil {
		return "", fmt.Errorf("uiautomator dump failed: %w", err)
	}
	// Then pull it
	stdout, stderr, err := adb.Exec("shell", "cat", "/data/local/tmp/uidump.xml")
	if err != nil {
		return "", fmt.Errorf("pull uidump failed: %s: %w", stderr, err)
	}
	return stdout, nil
}

// Tap sends a tap event at the given coordinates.
func Tap(serial string, x, y int) (string, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Shell(fmt.Sprintf("input tap %d %d", x, y))
	return stdout, err
}

// LongPress sends a long press at coordinates.
func LongPress(serial string, x, y int, durationMs int) (string, error) {
	adb := NewADB(serial)
	if durationMs <= 0 {
		durationMs = 500
	}
	stdout, _, err := adb.Shell(fmt.Sprintf("input swipe %d %d %d %d %d", x, y, x, y, durationMs))
	return stdout, err
}

// Swipe sends a swipe event.
func Swipe(serial string, x1, y1, x2, y2 int, durationMs int) (string, error) {
	adb := NewADB(serial)
	if durationMs <= 0 {
		durationMs = 300
	}
	stdout, _, err := adb.Shell(fmt.Sprintf("input swipe %d %d %d %d %d", x1, y1, x2, y2, durationMs))
	return stdout, err
}

// InputText types text into the focused field.
func InputText(serial, text string) (string, error) {
	adb := NewADB(serial)
	escaped := strings.ReplaceAll(text, " ", "%s")
	stdout, _, err := adb.Shell(fmt.Sprintf("input text %s", escaped))
	return stdout, err
}

// KeyEvent sends a key event.
func KeyEvent(serial string, keycode int) (string, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Shell(fmt.Sprintf("input keyevent %d", keycode))
	return stdout, err
}

// OpenURL opens a URL via intent.
func OpenURL(serial, url string) (string, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Shell(fmt.Sprintf("am start -a android.intent.action.VIEW -d %s", url))
	return stdout, err
}

// ListFiles lists files in a directory on device.
func ListFiles(serial, path string) (string, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Shell(fmt.Sprintf("ls -la %s", path))
	return stdout, err
}

// PushFile copies a local file to the device.
func PushFile(serial, local, remote string) (string, error) {
	adb := NewADB(serial)
	stdout, stderr, err := adb.Exec("push", local, remote)
	if err != nil {
		return "", fmt.Errorf("%s: %w", stderr, err)
	}
	return stdout, nil
}

// PullFile copies a file from device to local.
func PullFile(serial, remote, local string) (string, error) {
	adb := NewADB(serial)
	stdout, stderr, err := adb.Exec("pull", remote, local)
	if err != nil {
		return "", fmt.Errorf("%s: %w", stderr, err)
	}
	return stdout, nil
}

// Logcat returns logcat output.
func Logcat(serial string, opts map[string]string) (string, error) {
	adb := NewADB(serial)
	args := "logcat -d"
	if tag, ok := opts["tag"]; ok {
		args += fmt.Sprintf(" -s %s", tag)
	}
	if level, ok := opts["level"]; ok {
		args += fmt.Sprintf(" *:%s", level)
	}
	if tail, ok := opts["tail"]; ok {
		args += fmt.Sprintf(" -t %s", tail)
	}
	stdout, _, err := adb.Shell(args)
	return stdout, err
}

// Forward sets up port forwarding.
func Forward(serial, local, remote string) (string, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Exec("forward", local, remote)
	return stdout, err
}

// ForwardList lists active port forwards.
func ForwardList(serial string) (string, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Exec("forward", "--list")
	return stdout, err
}

// ForwardRemove removes a port forward.
func ForwardRemove(serial, local string) (string, error) {
	adb := NewADB(serial)
	stdout, _, err := adb.Exec("forward", "--remove", local)
	return stdout, err
}
