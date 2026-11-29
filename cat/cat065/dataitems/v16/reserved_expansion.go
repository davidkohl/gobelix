package v16

import (
	"bytes"
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
)

// ReservedExpansion implements RE065, the Reserved Expansion Field (CAT065
// ed 1.6 §5.3, FRN 13; Part 1 ed 3.1 §5.2.5.5, page 35). LEN, the first
// octet, counts itself. The CAT065 REF specification is not in the
// reference library, so the contents stay opaque: Data holds the received
// octets, LEN first.
type ReservedExpansion struct {
	Data []byte
}

// Decode reads LEN and the LEN-1 octets after it. LEN 0 and a LEN beyond
// the buffer are errors; the allocation is at most 255 octets.
func (r *ReservedExpansion) Decode(buf *bytes.Buffer) (int, error) {
	data, n, err := decodeExplicit(buf, "RE065")
	if err != nil {
		return n, err
	}
	r.Data = data
	return n, nil
}

// Encode writes Data. An empty Data encodes as LEN = 1.
func (r *ReservedExpansion) Encode(buf *bytes.Buffer) (int, error) {
	if err := r.Validate(); err != nil {
		return 0, err
	}
	return encodeExplicit(buf, r.Data)
}

// Validate checks that Data starts with a LEN octet equal to its length.
func (r *ReservedExpansion) Validate() error {
	return validateExplicit(r.Data, "RE065")
}

// String returns a string representation.
func (r *ReservedExpansion) String() string {
	if len(r.Data) <= 1 {
		return "ReservedExpansion[empty]"
	}
	return fmt.Sprintf("ReservedExpansion[%d bytes]", len(r.Data)-1)
}

// decodeExplicit reads an explicit-length field (Part 1 ed 3.1 §5.2.5.1.3,
// page 27): LEN, counting itself, then LEN-1 octets. It returns LEN and the
// octets after it.
func decodeExplicit(buf *bytes.Buffer, id string) ([]byte, int, error) {
	l, err := buf.ReadByte()
	if err != nil {
		return nil, 0, fmt.Errorf("%w: reading %s LEN", asterix.ErrBufferTooShort, id)
	}
	if l == 0 {
		return nil, 1, fmt.Errorf("%w: %s LEN is 0 (it counts itself)", asterix.ErrInvalidLength, id)
	}
	if buf.Len() < int(l)-1 {
		return nil, 1, fmt.Errorf("%w: %s LEN %d needs %d octets, have %d", asterix.ErrBufferTooShort, id, l, int(l)-1, buf.Len())
	}
	data := make([]byte, l) // l <= 255
	data[0] = l
	copy(data[1:], buf.Next(int(l)-1))
	return data, int(l), nil
}

func encodeExplicit(buf *bytes.Buffer, data []byte) (int, error) {
	if len(data) == 0 {
		return buf.Write([]byte{1})
	}
	return buf.Write(data)
}

func validateExplicit(data []byte, id string) error {
	if len(data) > 255 {
		return fmt.Errorf("%w: %s longer than 255 octets", asterix.ErrInvalidLength, id)
	}
	if len(data) > 0 && int(data[0]) != len(data) {
		return fmt.Errorf("%w: %s LEN %d does not match %d octets", asterix.ErrInvalidLength, id, data[0], len(data))
	}
	return nil
}
