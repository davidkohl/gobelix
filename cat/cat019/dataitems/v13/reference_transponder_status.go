package v13

import (
	"bytes"
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
)

// Reference transponder status values of I019/553 (ed 1.3 §5.2.7 p. 18).
const (
	RefTransUnknown = 0
	RefTransWarning = 1
	RefTransFaulted = 2
	RefTransGood    = 3
)

// ReferenceTransponderStatus represents I019/553 - Reference Transponder
// Detailed Status (ed 1.3 §5.2.7 p. 18). Variable-length item: each octet
// holds two transponders (bits 8/7 and 4/3, status 2 bits each), bits 6/5
// and 2 are spare, bit 1 is FX. Status[i] is transponder i+1; Decode always
// returns an even number of entries, and Encode pads an odd count with an
// unused (0) transponder.
type ReferenceTransponderStatus struct {
	Status []uint8
}

// Decode decodes the item.
func (s *ReferenceTransponderStatus) Decode(buf *bytes.Buffer) (int, error) {
	*s = ReferenceTransponderStatus{}
	n := 0
	for {
		b, err := buf.ReadByte()
		if err != nil {
			return n, fmt.Errorf("%w: reading I019/553", asterix.ErrBufferTooShort)
		}
		n++
		s.Status = append(s.Status, b>>6, (b>>2)&0x03)
		if b&0x01 == 0 {
			return n, nil
		}
	}
}

// Encode encodes the item.
func (s *ReferenceTransponderStatus) Encode(buf *bytes.Buffer) (int, error) {
	if err := s.Validate(); err != nil {
		return 0, err
	}
	octets := (len(s.Status) + 1) / 2
	out := make([]byte, octets)
	for i, v := range s.Status {
		if i%2 == 0 {
			out[i/2] |= v << 6
		} else {
			out[i/2] |= v << 2
		}
	}
	for i := 0; i < octets-1; i++ {
		out[i] |= 0x01
	}
	return buf.Write(out)
}

// Validate checks that there is at least one transponder and every status
// fits two bits.
func (s *ReferenceTransponderStatus) Validate() error {
	if len(s.Status) == 0 {
		return fmt.Errorf("%w: I019/553 needs at least one transponder", asterix.ErrInvalidMessage)
	}
	for i, v := range s.Status {
		if v > 3 {
			return fmt.Errorf("%w: I019/553 status of transponder %d is 2 bits, got %d", asterix.ErrInvalidField, i+1, v)
		}
	}
	return nil
}

// String returns a string representation.
func (s *ReferenceTransponderStatus) String() string {
	return fmt.Sprintf("ReferenceTransponderStatus{%v}", s.Status)
}
