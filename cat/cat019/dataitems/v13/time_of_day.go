package v13

import (
	"bytes"
	"fmt"
	"math"

	"github.com/davidkohl/gobelix/asterix"
)

// TimeOfDay represents I019/140 - Time of Day (ed 1.3 §5.2.3 p. 14).
// Three-octet fixed item, UTC, LSB 1/128 s.
type TimeOfDay struct {
	Time float64 // seconds since midnight
}

// Decode decodes the item.
func (t *TimeOfDay) Decode(buf *bytes.Buffer) (int, error) {
	*t = TimeOfDay{}
	if buf.Len() < 3 {
		return 0, fmt.Errorf("%w: need 3 octets for I019/140, have %d", asterix.ErrBufferTooShort, buf.Len())
	}
	b := buf.Next(3)
	t.Time = float64(uint32(b[0])<<16|uint32(b[1])<<8|uint32(b[2])) / 128.0
	return 3, nil
}

// Encode encodes the item.
func (t *TimeOfDay) Encode(buf *bytes.Buffer) (int, error) {
	if err := t.Validate(); err != nil {
		return 0, err
	}
	c := uint32(math.Round(t.Time * 128.0))
	return buf.Write([]byte{byte(c >> 16), byte(c >> 8), byte(c)})
}

// Validate checks that the time fits 24 bits at 1/128 s.
func (t *TimeOfDay) Validate() error {
	if math.IsNaN(t.Time) || t.Time < 0 || math.Round(t.Time*128.0) > 1<<24-1 {
		return fmt.Errorf("%w: I019/140 time %v out of range", asterix.ErrInvalidField, t.Time)
	}
	return nil
}

// String returns a string representation.
func (t *TimeOfDay) String() string {
	s := math.Mod(t.Time, 86400)
	return fmt.Sprintf("%02d:%02d:%02d.%03d", int(s)/3600, int(s)%3600/60, int(s)%60, int((s-math.Floor(s))*1000))
}
