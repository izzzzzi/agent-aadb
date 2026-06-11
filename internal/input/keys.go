package input

// Key codes for Android key events.
const (
	KeyHome     = 3
	KeyBack     = 4
	KeyCall     = 5
	KeyEndCall  = 6
	Key0        = 7
	Key1        = 8
	Key2        = 9
	Key3        = 10
	Key4        = 11
	Key5        = 12
	Key6        = 13
	Key7        = 14
	Key8        = 15
	Key9        = 16
	KeyStar     = 17
	KeyPound    = 18
	KeyDPadUp   = 19
	KeyDPadDown = 20
	KeyDPadLeft = 21
	KeyDPadRight = 22
	KeyDPadCenter = 23
	KeyVolumeUp   = 24
	KeyVolumeDown = 25
	KeyPower      = 26
	KeyCamera     = 27
	KeyClear      = 28
	KeyA          = 29
	KeyB          = 30
	KeyC          = 31
	KeyD          = 32
	KeyE          = 33
	KeyF          = 34
	KeyG          = 35
	KeyH          = 36
	KeyI          = 37
	KeyJ          = 38
	KeyK          = 39
	KeyL          = 40
	KeyM          = 41
	KeyN          = 42
	KeyO          = 43
	KeyP          = 44
	KeyQ          = 45
	KeyR          = 46
	KeyS          = 47
	KeyT          = 48
	KeyU          = 49
	KeyV          = 50
	KeyW          = 51
	KeyX          = 52
	KeyY          = 53
	KeyZ          = 54
	KeyComma      = 55
	KeyPeriod     = 56
	KeyAltLeft    = 57
	KeyAltRight   = 58
	KeyShiftLeft  = 59
	KeyShiftRight = 60
	KeyTab        = 61
	KeySpace      = 62
	KeyEnter      = 66
	KeyDel        = 67
	KeyMenu       = 82
	KeySearch     = 84
	KeySwitch     = 187 // KEYCODE_APP_SWITCH
)

// KeyNameToCode maps key names to keycodes.
var KeyNameToCode = map[string]int{
	"HOME":         KeyHome,
	"BACK":         KeyBack,
	"CALL":         KeyCall,
	"ENDCALL":      KeyEndCall,
	"ENTER":        KeyEnter,
	"DEL":          KeyDel,
	"DELETE":       KeyDel,
	"TAB":          KeyTab,
	"SPACE":        KeySpace,
	"MENU":         KeyMenu,
	"SEARCH":       KeySearch,
	"VOLUME_UP":    KeyVolumeUp,
	"VOLUME_DOWN":  KeyVolumeDown,
	"POWER":        KeyPower,
	"CAMERA":       KeyCamera,
	"CLEAR":        KeyClear,
	"UP":           KeyDPadUp,
	"DOWN":         KeyDPadDown,
	"LEFT":         KeyDPadLeft,
	"RIGHT":        KeyDPadRight,
	"DPAD_CENTER":  KeyDPadCenter,
	"APP_SWITCH":   KeySwitch,
	"0":            Key0,
	"1":            Key1,
	"2":            Key2,
	"3":            Key3,
	"4":            Key4,
	"5":            Key5,
	"6":            Key6,
	"7":            Key7,
	"8":            Key8,
	"9":            Key9,
	"STAR":         KeyStar,
	"POUND":        KeyPound,
}

func ResolveKey(name string) (int, bool) {
	code, ok := KeyNameToCode[name]
	return code, ok
}
