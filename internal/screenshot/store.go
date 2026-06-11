package screenshot

import "encoding/base64"

// Screenshot holds a captured screenshot.
type Screenshot struct {
	Data      []byte
	Width     int
	Height    int
	MimeType  string
}

// ToBase64 returns the base64-encoded screenshot.
func (s *Screenshot) ToBase64() string {
	return base64.StdEncoding.EncodeToString(s.Data)
}
