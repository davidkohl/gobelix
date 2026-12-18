// cat/cat020/dataitems/v15/heights.go
package v15

import (
	"bytes"
	"fmt"
	"math"

	"github.com/davidkohl/gobelix/asterix"
)

// MeasuredHeight implements I020/110 - Measured Height (Local Cartesian
// Coordinates), ed 1.11 §5.2.12 p. 23, ed 1.5 §5.2.12 p. 21: two-octet fixed
// item, 16-bit two's complement, LSB 6.25 ft, range +/- 204 800 ft, height
// above the local 2D system relative to the MLT system reference point.
type MeasuredHeight struct {
	Height float64 // feet, LSB 6.25 ft
}

func (m *MeasuredHeight) Decode(buf *bytes.Buffer) (int, error) {
	*m = MeasuredHeight{}
	if buf.Len() < 2 {
		return 0, fmt.Errorf("%w: need 2 bytes for measured height, have %d", asterix.ErrBufferTooShort, buf.Len())
	}
	data := buf.Next(2)
	m.Height = float64(int16(uint16(data[0])<<8|uint16(data[1]))) * 6.25
	return 2, nil
}

func (m *MeasuredHeight) Encode(buf *bytes.Buffer) (int, error) {
	if err := m.Validate(); err != nil {
		return 0, err
	}
	raw := uint16(int16(math.Round(m.Height / 6.25)))
	n, err := buf.Write([]byte{byte(raw >> 8), byte(raw)})
	if err != nil {
		return n, fmt.Errorf("writing measured height: %w", err)
	}
	return n, nil
}

func (m *MeasuredHeight) Validate() error {
	if r := math.Round(m.Height / 6.25); math.IsNaN(r) || r < math.MinInt16 || r > math.MaxInt16 {
		return fmt.Errorf("measured height out of range [-204800, 204793.75]: %f", m.Height)
	}
	return nil
}

func (m *MeasuredHeight) String() string {
	return fmt.Sprintf("%.2f ft", m.Height)
}

// GeometricHeight implements I020/105 - Geometric Height (WGS-84)
type GeometricHeight struct {
	Height float64 // Height in feet, LSB = 6.25 ft, signed
}

func (g *GeometricHeight) Decode(buf *bytes.Buffer) (int, error) {
	var data [2]byte
	n, err := buf.Read(data[:])
	if err != nil {
		return n, fmt.Errorf("reading geometric height: %w", err)
	}
	if n != 2 {
		return n, fmt.Errorf("%w: need 2 bytes for geometric height, have %d", asterix.ErrBufferTooShort, n)
	}

	// 16-bit signed value, LSB = 6.25 ft
	// Range: -32768 * 6.25 = -204,800 ft to 32767 * 6.25 = 204,793.75 ft
	rawHeight := int16(uint16(data[0])<<8 | uint16(data[1]))
	g.Height = float64(rawHeight) * 6.25

	return n, nil
}

func (g *GeometricHeight) Encode(buf *bytes.Buffer) (int, error) {
	rawHeight := int16(g.Height / 6.25)

	var data [2]byte
	data[0] = byte(rawHeight >> 8)
	data[1] = byte(rawHeight)

	n, err := buf.Write(data[:])
	if err != nil {
		return n, fmt.Errorf("writing geometric height: %w", err)
	}
	return n, nil
}

func (g *GeometricHeight) Validate() error {
	// Valid range based on 16-bit signed value with LSB = 6.25 ft
	if g.Height < -204800 || g.Height > 204793.75 {
		return fmt.Errorf("geometric height out of range [-204800, 204793.75]: %f", g.Height)
	}
	return nil
}

func (g *GeometricHeight) String() string {
	return fmt.Sprintf("%.0f ft (WGS-84)", g.Height)
}
