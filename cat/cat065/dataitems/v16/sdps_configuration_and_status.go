package v16

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/davidkohl/gobelix/asterix"
)

// NOGOStatus is the NOGO field of I065/040 (bits 8/7).
type NOGOStatus uint8

const (
	NOGOOperational  NOGOStatus = 0
	NOGODegraded     NOGOStatus = 1
	NOGONotConnected NOGOStatus = 2 // not currently connected
	NOGOUnknown      NOGOStatus = 3
)

// ProcessingSystemStatus is the PSS field of I065/040 (bits 4/3).
type ProcessingSystemStatus uint8

const (
	PSSNotApplicable ProcessingSystemStatus = 0
	PSSSDPS1Selected ProcessingSystemStatus = 1
	PSSSDPS2Selected ProcessingSystemStatus = 2
	PSSSDPS3Selected ProcessingSystemStatus = 3
)

// SDPSConfigurationAndStatus implements I065/040 SDPS Configuration and
// Status (§5.2.6, page 12): one fixed octet
//
//	bits 8/7 NOGO, bit 6 OVL, bit 5 TSV, bits 4/3 PSS, bit 2 STTN, bit 1 spare (0).
//
// Bit 1 is a spare bit, not an FX bit; the decoder ignores it (§4.3) and
// the encoder sets it to zero.
type SDPSConfigurationAndStatus struct {
	NOGO NOGOStatus
	OVL  bool // overload
	TSV  bool // invalid time source
	PSS  ProcessingSystemStatus
	// STTN toggles whenever the SDPS restarts its track numbering.
	STTN bool
}

// Decode reads the octet.
func (s *SDPSConfigurationAndStatus) Decode(buf *bytes.Buffer) (int, error) {
	b, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I065/040", asterix.ErrBufferTooShort)
	}
	s.NOGO = NOGOStatus(b >> 6)
	s.OVL = b&0x20 != 0
	s.TSV = b&0x10 != 0
	s.PSS = ProcessingSystemStatus((b >> 2) & 0x03)
	s.STTN = b&0x02 != 0
	return 1, nil
}

// Encode writes the octet.
func (s *SDPSConfigurationAndStatus) Encode(buf *bytes.Buffer) (int, error) {
	if err := s.Validate(); err != nil {
		return 0, err
	}
	b := byte(s.NOGO)<<6 | byte(s.PSS)<<2
	if s.OVL {
		b |= 0x20
	}
	if s.TSV {
		b |= 0x10
	}
	if s.STTN {
		b |= 0x02
	}
	if err := buf.WriteByte(b); err != nil {
		return 0, fmt.Errorf("writing I065/040: %w", err)
	}
	return 1, nil
}

// Validate checks that NOGO and PSS fit their two bits.
func (s *SDPSConfigurationAndStatus) Validate() error {
	if s.NOGO > NOGOUnknown {
		return fmt.Errorf("%w: I065/040 NOGO is 2 bits, got %d", asterix.ErrInvalidField, s.NOGO)
	}
	if s.PSS > PSSSDPS3Selected {
		return fmt.Errorf("%w: I065/040 PSS is 2 bits, got %d", asterix.ErrInvalidField, s.PSS)
	}
	return nil
}

// String returns a string representation.
func (s *SDPSConfigurationAndStatus) String() string {
	nogo := [...]string{"operational", "degraded", "not connected", "unknown"}
	var b strings.Builder
	if int(s.NOGO) < len(nogo) {
		fmt.Fprintf(&b, "NOGO:%s", nogo[s.NOGO])
	} else {
		fmt.Fprintf(&b, "NOGO:Invalid(%d)", s.NOGO)
	}
	if s.OVL {
		b.WriteString(" OVL")
	}
	if s.TSV {
		b.WriteString(" TSV")
	}
	if s.PSS == PSSNotApplicable {
		b.WriteString(" PSS:n/a")
	} else {
		fmt.Fprintf(&b, " PSS:SDPS-%d", s.PSS)
	}
	fmt.Fprintf(&b, " STTN:%t", s.STTN)
	return b.String()
}
