package window

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"log"
)

func setBit(value byte, position uint, bitValue bool) byte {
	if position > 7 {
		panic("position must be between 0 and 7")
	}
	// Shift 1 to the left by the position to create a mask
	var mask byte = 1 << position
	// Set the bit at the given position to 1 or 0
	if bitValue {
		value |= mask // Set bit to 1
	} else {
		value &= ^mask // Set bit to 0
	}
	return value
}

func CCalc(b []byte) string {
	crc := crc32.Checksum(b, crc32.MakeTable(0xDEADBEEF)) ^ 0xc0ffee
	var buff bytes.Buffer
	if err := binary.Write(&buff, binary.BigEndian, crc); err != nil {
		log.Fatal(err)
	}
	str := hex.EncodeToString(buff.Bytes())
	var val int
	for i, c := range b {
		val += int(c) ^ (int(c) - i)
	}
	return fmt.Sprintf("hk-%s%s%d", str[4:8], str[0:4], val)
}

// recStopsSweep reports whether REC DID $45 data b has check interval 0. The REC
// reloads its bulb check step timer from that byte, so 0 halts the check, and
// trailer detection runs only at the end of a full pass of it.
func recStopsSweep(b []byte) bool {
	return len(b) == 6 && b[0] == 0
}

// recTrailerUndetectable reports whether REC DID $45 data b leaves trailer
// detection on with no trailer lamp check to confirm a trailer: the turn check
// (byte 2 bit 3, car and trailer turn signals) and the trailer brake, fog and
// reverse checks (bits 7, 5, 4) all off. The REC only powers the trailer lamps
// once one of those checks has passed.
func recTrailerUndetectable(b []byte) bool {
	return len(b) == 6 && b[2]&0x04 != 0 && b[2]&0xB8 == 0
}

func freqToSeconds(f, msPerCount float64) float64 {
	return msPerCount * f / 1000
}
