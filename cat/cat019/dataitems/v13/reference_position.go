package v13

import (
	"bytes"
	"fmt"
	"math"

	"github.com/davidkohl/gobelix/asterix"
)

// positionLSB is 180/2^30 degrees (ed 1.3 §5.2.8 p. 19).
const positionLSB = 180.0 / (1 << 30)

// ReferencePosition represents I019/600 - Position of the MLT System
// Reference Point (ed 1.3 §5.2.8 p. 19). Eight-octet fixed item: latitude
// then longitude, each 32-bit two's complement, LSB 180/2^30 degrees.
type ReferencePosition struct {
	Latitude  float64 // degrees, -90 to 90
	Longitude float64 // degrees, -180 to <180
}

// Decode decodes the item.
func (p *ReferencePosition) Decode(buf *bytes.Buffer) (int, error) {
	*p = ReferencePosition{}
	if buf.Len() < 8 {
		return 0, fmt.Errorf("%w: need 8 octets for I019/600, have %d", asterix.ErrBufferTooShort, buf.Len())
	}
	b := buf.Next(8)
	lat := int32(uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3]))
	lon := int32(uint32(b[4])<<24 | uint32(b[5])<<16 | uint32(b[6])<<8 | uint32(b[7]))
	p.Latitude = float64(lat) * positionLSB
	p.Longitude = float64(lon) * positionLSB
	return 8, nil
}

// Encode encodes the item.
func (p *ReferencePosition) Encode(buf *bytes.Buffer) (int, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	lat := uint32(int32(math.Round(p.Latitude / positionLSB)))
	lon := uint32(int32(math.Round(p.Longitude / positionLSB)))
	return buf.Write([]byte{
		byte(lat >> 24), byte(lat >> 16), byte(lat >> 8), byte(lat),
		byte(lon >> 24), byte(lon >> 16), byte(lon >> 8), byte(lon),
	})
}

// Validate checks the ranges of the standard.
func (p *ReferencePosition) Validate() error {
	if math.IsNaN(p.Latitude) || p.Latitude < -90 || p.Latitude > 90 {
		return fmt.Errorf("%w: I019/600 latitude %v out of range", asterix.ErrInvalidField, p.Latitude)
	}
	if math.IsNaN(p.Longitude) || p.Longitude < -180 || p.Longitude > 180 {
		return fmt.Errorf("%w: I019/600 longitude %v out of range", asterix.ErrInvalidField, p.Longitude)
	}
	return nil
}

// String returns a string representation.
func (p *ReferencePosition) String() string {
	return fmt.Sprintf("ReferencePosition{lat:%.7f lon:%.7f}", p.Latitude, p.Longitude)
}
