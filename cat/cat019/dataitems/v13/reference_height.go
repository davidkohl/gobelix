package v13

import (
	"bytes"
	"fmt"
	"math"

	"github.com/davidkohl/gobelix/asterix"
)

// ReferenceHeight represents I019/610 - Height of the MLT System Reference
// Point (ed 1.3 §5.2.9 p. 20). Two-octet fixed item, two's complement, LSB
// 0.25 m, above mean sea level.
type ReferenceHeight struct {
	Meters float64
}

// Decode decodes the item.
func (h *ReferenceHeight) Decode(buf *bytes.Buffer) (int, error) {
	*h = ReferenceHeight{}
	if buf.Len() < 2 {
		return 0, fmt.Errorf("%w: need 2 octets for I019/610, have %d", asterix.ErrBufferTooShort, buf.Len())
	}
	b := buf.Next(2)
	h.Meters = float64(int16(uint16(b[0])<<8|uint16(b[1]))) * 0.25
	return 2, nil
}

// Encode encodes the item.
func (h *ReferenceHeight) Encode(buf *bytes.Buffer) (int, error) {
	if err := h.Validate(); err != nil {
		return 0, err
	}
	v := uint16(int16(math.Round(h.Meters / 0.25)))
	return buf.Write([]byte{byte(v >> 8), byte(v)})
}

// Validate checks that the height fits 16 bits at 0.25 m.
func (h *ReferenceHeight) Validate() error {
	if r := math.Round(h.Meters / 0.25); math.IsNaN(r) || r < math.MinInt16 || r > math.MaxInt16 {
		return fmt.Errorf("%w: I019/610 height %v m out of range", asterix.ErrInvalidField, h.Meters)
	}
	return nil
}

// String returns a string representation.
func (h *ReferenceHeight) String() string {
	return fmt.Sprintf("ReferenceHeight{%.2f m}", h.Meters)
}
