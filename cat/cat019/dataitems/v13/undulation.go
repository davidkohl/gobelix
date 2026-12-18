package v13

import (
	"bytes"
	"fmt"
	"math"

	"github.com/davidkohl/gobelix/asterix"
)

// Undulation represents I019/620 - WGS-84 Undulation (ed 1.3 §5.2.10
// p. 20). One-octet fixed item, two's complement, LSB 1 m.
type Undulation struct {
	Meters float64
}

// Decode decodes the item.
func (u *Undulation) Decode(buf *bytes.Buffer) (int, error) {
	*u = Undulation{}
	b, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I019/620", asterix.ErrBufferTooShort)
	}
	u.Meters = float64(int8(b))
	return 1, nil
}

// Encode encodes the item.
func (u *Undulation) Encode(buf *bytes.Buffer) (int, error) {
	if err := u.Validate(); err != nil {
		return 0, err
	}
	if err := buf.WriteByte(byte(int8(math.Round(u.Meters)))); err != nil {
		return 0, fmt.Errorf("writing I019/620: %w", err)
	}
	return 1, nil
}

// Validate checks that the value fits 8 bits at 1 m.
func (u *Undulation) Validate() error {
	if r := math.Round(u.Meters); math.IsNaN(r) || r < math.MinInt8 || r > math.MaxInt8 {
		return fmt.Errorf("%w: I019/620 undulation %v m out of range", asterix.ErrInvalidField, u.Meters)
	}
	return nil
}

// String returns a string representation.
func (u *Undulation) String() string {
	return fmt.Sprintf("Undulation{%.0f m}", u.Meters)
}
