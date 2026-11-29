package xxhash

import "encoding/binary"

func writeBlocks32(h *Hash32, b []byte) int {
	n := 0
	for len(b) >= 16 {
		h.v1 = round32(h.v1, binary.LittleEndian.Uint32(b[:4]))
		h.v2 = round32(h.v2, binary.LittleEndian.Uint32(b[4:8]))
		h.v3 = round32(h.v3, binary.LittleEndian.Uint32(b[8:12]))
		h.v4 = round32(h.v4, binary.LittleEndian.Uint32(b[12:16]))
		b = b[16:]
		n += 16
	}
	return n
}
