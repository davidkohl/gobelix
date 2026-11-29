package v16

import (
	"bytes"
	"fmt"
	"math"

	"github.com/davidkohl/gobelix/asterix"
)

// timeLSBPerDay is the number of 1/128 s counts in a day.
const timeLSBPerDay = 86400 * 128

// TimeOfMessage implements I065/030 Time of Message (§5.2.5, page 11):
// three octets, elapsed time since last midnight UTC, LSB 2^-7 s. The
// value is reset to zero at every midnight.
type TimeOfMessage struct {
	Time float64 // seconds since midnight UTC, [0, 86400)
}

// Decode reads the three octets. A count of a day or more is an error.
func (t *TimeOfMessage) Decode(buf *bytes.Buffer) (int, error) {
	if buf.Len() < 3 {
		return 0, fmt.Errorf("%w: I065/030 needs 3 octets, have %d", asterix.ErrBufferTooShort, buf.Len())
	}
	d := buf.Next(3)
	counts := uint32(d[0])<<16 | uint32(d[1])<<8 | uint32(d[2])
	if counts >= timeLSBPerDay {
		return 3, fmt.Errorf("%w: I065/030 %d/128 s is a day or more", asterix.ErrInvalidField, counts)
	}
	t.Time = float64(counts) / 128
	return 3, nil
}

// Encode writes Time rounded to the nearest 1/128 s.
func (t *TimeOfMessage) Encode(buf *bytes.Buffer) (int, error) {
	if err := t.Validate(); err != nil {
		return 0, err
	}
	counts := uint32(math.Round(t.Time * 128))
	n, err := buf.Write([]byte{byte(counts >> 16), byte(counts >> 8), byte(counts)})
	if err != nil {
		return n, fmt.Errorf("writing I065/030: %w", err)
	}
	return n, nil
}

// Validate accepts a finite Time in [0, 86400) that does not round up to
// midnight.
func (t *TimeOfMessage) Validate() error {
	if math.IsNaN(t.Time) || t.Time < 0 || math.Round(t.Time*128) >= timeLSBPerDay {
		return fmt.Errorf("%w: I065/030 time %v s outside [0, 86400)", asterix.ErrInvalidField, t.Time)
	}
	return nil
}

// String returns hh:mm:ss.sss.
func (t *TimeOfMessage) String() string {
	h := int(t.Time / 3600)
	m := int((t.Time - float64(h*3600)) / 60)
	s := t.Time - float64(h*3600) - float64(m*60)
	return fmt.Sprintf("%02d:%02d:%06.3f", h, m, s)
}
