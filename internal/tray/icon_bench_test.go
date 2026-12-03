package tray

import (
	"bytes"
	"testing"
)

func TestStaticIconsAreValidICO(t *testing.T) {
	icoHeader := []byte{0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x20, 0x20}
	pngHeader := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	for _, color := range []string{"#9E9E9E", "#69B72A", "#F0E442", "#D50000"} {
		data, err := cachedIcon(color)
		if err != nil {
			t.Fatalf("cachedIcon(%q) error: %v", color, err)
		}
		if len(data) < 30 || !bytes.HasPrefix(data, icoHeader) || !bytes.HasPrefix(data[22:], pngHeader) {
			t.Fatalf("cachedIcon(%q) invalid ICO/PNG header (len=%d)", color, len(data))
		}
	}
}

func BenchmarkCachedIcon(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := cachedIcon("#69B72A"); err != nil {
			b.Fatal(err)
		}
	}
}
