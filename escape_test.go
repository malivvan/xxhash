package xxh3

import (
	"testing"

	"github.com/zeebo/assert"
)

func TestEscapes(t *testing.T) {
	var buf [8]byte

	cases := []struct {
		name string
		fn   func()
	}{
		{"Digest64.Write", func() {
			var d Digest64
			_, _ = d.Write(buf[:])
		}},
		{"Digest64.WriteString", func() {
			var d Digest64
			_, _ = d.WriteString("12345678")
		}},
		{"Digest64.Sum", func() {
			var d Digest64
			var out [8]byte
			_ = d.Sum(out[:0])
		}},
		{"Digest128.Write", func() {
			var d Digest128
			_, _ = d.Write(buf[:])
		}},
		{"Digest128.WriteString", func() {
			var d Digest128
			_, _ = d.WriteString("12345678")
		}},
		{"Digest128.Sum", func() {
			var d Digest128
			var out [16]byte
			_ = d.Sum(out[:0])
		}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, testing.AllocsPerRun(100, c.fn), 0.0)
		})
	}
}
