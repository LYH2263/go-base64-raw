package b64x

import "encoding/base64"

func Decode(s string) ([]byte, error) {
	// BUG: std only
	return base64.StdEncoding.DecodeString(s)
}
