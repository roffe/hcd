package window

import (
	"encoding/hex"
	"testing"
)

func TestRECChecks(t *testing.T) {
	for _, c := range []struct {
		rec          string
		stops, blind bool
	}{
		{"8B58FEFF0026", false, false}, // 2008 car
		{"8B58F6FF0026", false, false}, // Turn off, trailer brake/fog/reverse checks still on
		{"8B5806FF0026", false, true},  // Turn off and nothing else to confirm a trailer
		{"8B580EFF0026", false, false}, // Turn on
		{"8B5802FF0026", false, false}, // trailer detection off
		{"0058FEFF0026", true, false},
		{"8B58", false, false},
	} {
		b, err := hex.DecodeString(c.rec)
		if err != nil {
			t.Fatal(err)
		}
		if got := recStopsSweep(b); got != c.stops {
			t.Errorf("%s: recStopsSweep = %v", c.rec, got)
		}
		if got := recTrailerUndetectable(b); got != c.blind {
			t.Errorf("%s: recTrailerUndetectable = %v", c.rec, got)
		}
	}
}
