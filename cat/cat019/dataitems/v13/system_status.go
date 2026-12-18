package v13

import (
	"bytes"
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
)

// NOGO values of I019/550 (ed 1.3 §5.2.4 p. 15).
const (
	NOGOOperational = 0
	NOGODegraded    = 1
	NOGONoGo        = 2
	NOGOUndefined   = 3
)

// SystemStatus represents I019/550 - System Status (ed 1.3 §5.2.4 p. 15).
// One-octet fixed item: NOGO (bits 8/7), OVL (6), TSV (5), TTF (4), bits 3/1
// spare (zero on encode, ignored on decode).
type SystemStatus struct {
	NOGO uint8 // 0 operational, 1 degraded, 2 NOGO, 3 undefined
	OVL  bool  // overload
	TSV  bool  // time source invalid
	TTF  bool  // test target failure
}

// Decode decodes the item.
func (s *SystemStatus) Decode(buf *bytes.Buffer) (int, error) {
	*s = SystemStatus{}
	b, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I019/550", asterix.ErrBufferTooShort)
	}
	s.NOGO = b >> 6
	s.OVL = b&0x20 != 0
	s.TSV = b&0x10 != 0
	s.TTF = b&0x08 != 0
	return 1, nil
}

// Encode encodes the item.
func (s *SystemStatus) Encode(buf *bytes.Buffer) (int, error) {
	if err := s.Validate(); err != nil {
		return 0, err
	}
	b := s.NOGO << 6
	if s.OVL {
		b |= 0x20
	}
	if s.TSV {
		b |= 0x10
	}
	if s.TTF {
		b |= 0x08
	}
	if err := buf.WriteByte(b); err != nil {
		return 0, fmt.Errorf("writing I019/550: %w", err)
	}
	return 1, nil
}

// Validate checks that NOGO fits two bits.
func (s *SystemStatus) Validate() error {
	if s.NOGO > 3 {
		return fmt.Errorf("%w: I019/550 NOGO is 2 bits, got %d", asterix.ErrInvalidField, s.NOGO)
	}
	return nil
}

// String returns a string representation.
func (s *SystemStatus) String() string {
	return fmt.Sprintf("SystemStatus{NOGO:%d OVL:%t TSV:%t TTF:%t}", s.NOGO, s.OVL, s.TSV, s.TTF)
}
