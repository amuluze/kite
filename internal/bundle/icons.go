package bundle

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// validateICNSHeader verifies the icns magic, exact file length and that every
// chunk lies within bounds with at least one chunk present. Content validity of
// inner images is additionally checked by iconutil during Build.
func validateICNSHeader(data []byte) error {
	if len(data) < 16 {
		return errors.New("icns file too short for header and at least one chunk")
	}
	if string(data[:4]) != "icns" {
		return errors.New("missing icns magic header")
	}
	if uint64(binary.BigEndian.Uint32(data[4:8])) != uint64(len(data)) {
		return errors.New("icns declared length does not match file size")
	}
	chunks := 0
	for off := 8; off < len(data); {
		if len(data)-off < 8 {
			return errors.New("truncated icns chunk header")
		}
		chunkLen := uint64(binary.BigEndian.Uint32(data[off+4 : off+8]))
		if chunkLen < 8 || uint64(off)+chunkLen > uint64(len(data)) {
			return fmt.Errorf("invalid icns chunk length %d at offset %d", chunkLen, off)
		}
		chunks++
		off = int(uint64(off) + chunkLen)
	}
	if chunks == 0 {
		return errors.New("icns contains no chunks")
	}
	return nil
}
