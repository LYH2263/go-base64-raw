package b64x

import "testing"

func TestDecodeRaw(t *testing.T) {
	// "hi" raw without padding
	b, err := Decode("aGk")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "hi" {
		t.Fatalf("%q", b)
	}
}
