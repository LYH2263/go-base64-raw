package b64x

import "encoding/base64"

// Decode 兼容标准（带 = 填充）与 Raw（无填充）两种 Base64 输入。
// 对端可能给出无填充的 Raw Base64，故先按标准解码，失败再按 Raw 解码。
func Decode(s string) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}
