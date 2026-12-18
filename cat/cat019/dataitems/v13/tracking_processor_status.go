package v13

import (
	"bytes"
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
)

// TPStatus is the status of one tracking processor. Both flags false means
// the processor is not used in the system (ed 1.3 §5.2.5 p. 16).
type TPStatus struct {
	Exec bool // true executing, false standby
	Good bool // true good, false faulted
}

// TrackingProcessorStatus represents I019/551 - Tracking Processor Detailed
// Status (ed 1.3 §5.2.5 p. 16). One-octet fixed item; TP1 is in bits 8/7,
// TP4 in bits 2/1, each Exec then Good.
type TrackingProcessorStatus struct {
	TP [4]TPStatus
}

// Decode decodes the item.
func (s *TrackingProcessorStatus) Decode(buf *bytes.Buffer) (int, error) {
	*s = TrackingProcessorStatus{}
	b, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I019/551", asterix.ErrBufferTooShort)
	}
	for i := range s.TP {
		shift := uint(6 - 2*i)
		s.TP[i] = TPStatus{Exec: b&(0x02<<shift) != 0, Good: b&(0x01<<shift) != 0}
	}
	return 1, nil
}

// Encode encodes the item.
func (s *TrackingProcessorStatus) Encode(buf *bytes.Buffer) (int, error) {
	var b byte
	for i, tp := range s.TP {
		shift := uint(6 - 2*i)
		if tp.Exec {
			b |= 0x02 << shift
		}
		if tp.Good {
			b |= 0x01 << shift
		}
	}
	if err := buf.WriteByte(b); err != nil {
		return 0, fmt.Errorf("writing I019/551: %w", err)
	}
	return 1, nil
}

// Validate accepts every value.
func (s *TrackingProcessorStatus) Validate() error { return nil }

// String returns a string representation.
func (s *TrackingProcessorStatus) String() string {
	return fmt.Sprintf("TrackingProcessorStatus{%+v}", s.TP)
}
