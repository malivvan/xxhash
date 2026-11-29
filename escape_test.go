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
		{"Hash64.Write", func() {
			var d Hash64
			_, _ = d.Write(buf[:])
		}},
		{"Hash64.Sum", func() {
			var d Hash64
			var out [8]byte
			_ = d.Sum(out[:0])
		}},
		{"Hash128.Write", func() {
			var d Hash128
			_, _ = d.Write(buf[:])
		}},
		{"Hash128.Sum", func() {
			var d Hash128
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
