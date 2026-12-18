// cat/cat020/dataitems/v15/position_accuracy.go
package v15

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/davidkohl/gobelix/asterix"
)

// PositionAccuracy implements I020/500 - Position Accuracy (ed 1.11 §5.2.26
// p. 39-42, ed 1.5 §5.2.26 p. 34-36). Compound item: a one-octet primary
// subfield (bit 8 DOP, bit 7 SDP, bit 6 SDH, bits 5/1 spare, no FX), then the
// present subfields in that order:
//
//	#1 DOP of position, 6 octets: DOP-x, DOP-y, DOP-xy, each 16 bits, LSB 0.25
//	#2 standard deviation of position, 6 octets: sigma-x, sigma-y (16 bits,
//	   LSB 0.25 m) and the correlation coefficient rho (16 bits two's
//	   complement, LSB 0.25)
//	#3 standard deviation of geometric height (WGS-84), 2 octets, LSB 0.5 m
//
// The numeric fields hold the raw counts; the methods convert to units.
type PositionAccuracy struct {
	HasDOP bool
	DOPx   uint16 // raw, LSB 0.25
	DOPy   uint16 // raw, LSB 0.25
	DOPxy  uint16 // raw, LSB 0.25

	HasSDP  bool
	SigmaX  uint16 // raw, LSB 0.25 m
	SigmaY  uint16 // raw, LSB 0.25 m
	RhoRaw  int16  // raw two's complement, LSB 0.25
	HasSDH  bool
	SigmaGH uint16 // raw, LSB 0.5 m

	// RawData is the item as decoded (primary subfield and subfields). It is
	// kept for compatibility: Encode writes it only when none of HasDOP,
	// HasSDP and HasSDH is set (so a decoded item with no subfield still
	// encodes); otherwise the structured fields win.
	RawData []byte
}

// DOPxValue, DOPyValue and DOPxyValue return the DOP values.
func (p *PositionAccuracy) DOPxValue() float64  { return float64(p.DOPx) * 0.25 }
func (p *PositionAccuracy) DOPyValue() float64  { return float64(p.DOPy) * 0.25 }
func (p *PositionAccuracy) DOPxyValue() float64 { return float64(p.DOPxy) * 0.25 }

// SigmaXMeters and SigmaYMeters return the standard deviations in metres.
func (p *PositionAccuracy) SigmaXMeters() float64 { return float64(p.SigmaX) * 0.25 }
func (p *PositionAccuracy) SigmaYMeters() float64 { return float64(p.SigmaY) * 0.25 }

// Rho returns the correlation coefficient.
func (p *PositionAccuracy) Rho() float64 { return float64(p.RhoRaw) * 0.25 }

// SigmaGHMeters returns the standard deviation of the geometric height in metres.
func (p *PositionAccuracy) SigmaGHMeters() float64 { return float64(p.SigmaGH) * 0.5 }

func be16(b []byte) uint16 { return uint16(b[0])<<8 | uint16(b[1]) }

// Decode reads the compound item. A set spare bit (5/1) in the primary
// subfield is an error: its length is unknown, so the rest could not be read.
func (p *PositionAccuracy) Decode(buf *bytes.Buffer) (int, error) {
	*p = PositionAccuracy{}
	primary, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I020/500 primary subfield", asterix.ErrBufferTooShort)
	}
	if primary&0x1F != 0 {
		return 1, fmt.Errorf("%w: I020/500 primary subfield 0x%02X sets spare bits 5/1", asterix.ErrInvalidField, primary)
	}
	need := 0
	if primary&0x80 != 0 {
		need += 6
	}
	if primary&0x40 != 0 {
		need += 6
	}
	if primary&0x20 != 0 {
		need += 2
	}
	if buf.Len() < need {
		return 1, fmt.Errorf("%w: I020/500 primary 0x%02X needs %d octets, have %d", asterix.ErrBufferTooShort, primary, need, buf.Len())
	}
	raw := append([]byte{primary}, buf.Bytes()[:need]...)
	if primary&0x80 != 0 {
		b := buf.Next(6)
		p.HasDOP = true
		p.DOPx, p.DOPy, p.DOPxy = be16(b[0:]), be16(b[2:]), be16(b[4:])
	}
	if primary&0x40 != 0 {
		b := buf.Next(6)
		p.HasSDP = true
		p.SigmaX, p.SigmaY, p.RhoRaw = be16(b[0:]), be16(b[2:]), int16(be16(b[4:]))
	}
	if primary&0x20 != 0 {
		p.HasSDH = true
		p.SigmaGH = be16(buf.Next(2))
	}
	p.RawData = raw
	return 1 + need, nil
}

func put16(out []byte, v uint16) []byte { return append(out, byte(v>>8), byte(v)) }

// Encode writes the compound item (see RawData for the compatibility rule).
func (p *PositionAccuracy) Encode(buf *bytes.Buffer) (int, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	if !p.HasDOP && !p.HasSDP && !p.HasSDH {
		n, err := buf.Write(p.RawData)
		if err != nil {
			return n, fmt.Errorf("writing I020/500: %w", err)
		}
		return n, nil
	}
	var primary byte
	out := []byte{0}
	if p.HasDOP {
		primary |= 0x80
		out = put16(put16(put16(out, p.DOPx), p.DOPy), p.DOPxy)
	}
	if p.HasSDP {
		primary |= 0x40
		out = put16(put16(put16(out, p.SigmaX), p.SigmaY), uint16(p.RhoRaw))
	}
	if p.HasSDH {
		primary |= 0x20
		out = put16(out, p.SigmaGH)
	}
	out[0] = primary
	n, err := buf.Write(out)
	if err != nil {
		return n, fmt.Errorf("writing I020/500: %w", err)
	}
	return n, nil
}

// Validate checks that something can be encoded.
func (p *PositionAccuracy) Validate() error {
	if !p.HasDOP && !p.HasSDP && !p.HasSDH {
		if len(p.RawData) == 0 {
			return fmt.Errorf("I020/500: no data")
		}
		if p.RawData[0]&0x1F != 0 {
			return fmt.Errorf("%w: I020/500 raw primary subfield sets spare bits", asterix.ErrInvalidField)
		}
	}
	return nil
}

// String returns a string representation
func (p *PositionAccuracy) String() string {
	var parts []string
	if p.HasDOP {
		parts = append(parts, fmt.Sprintf("DOP(x:%.2f y:%.2f xy:%.2f)", p.DOPxValue(), p.DOPyValue(), p.DOPxyValue()))
	}
	if p.HasSDP {
		parts = append(parts, fmt.Sprintf("SDP(x:%.2f m y:%.2f m rho:%.2f)", p.SigmaXMeters(), p.SigmaYMeters(), p.Rho()))
	}
	if p.HasSDH {
		parts = append(parts, fmt.Sprintf("SDH(%.1f m)", p.SigmaGHMeters()))
	}
	if len(parts) == 0 {
		return "Position Accuracy: (no subfields)"
	}
	return "Position Accuracy: " + strings.Join(parts, " ")
}
