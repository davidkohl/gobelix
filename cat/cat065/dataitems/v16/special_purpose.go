package v16

import (
	"bytes"
	"fmt"
)

// SpecialPurpose implements SP065, the Special Purpose Field (CAT065 ed 1.6
// §5.3, FRN 14; Part 1 ed 3.1 §5.2.5.4, page 34). LEN, the first octet,
// counts itself; the contents are agreed between the users. Data holds the
// received octets, LEN first.
type SpecialPurpose struct {
	Data []byte
}

// Decode reads LEN and the LEN-1 octets after it. LEN 0 and a LEN beyond
// the buffer are errors; the allocation is at most 255 octets.
func (s *SpecialPurpose) Decode(buf *bytes.Buffer) (int, error) {
	data, n, err := decodeExplicit(buf, "SP065")
	if err != nil {
		return n, err
	}
	s.Data = data
	return n, nil
}

// Encode writes Data. An empty Data encodes as LEN = 1.
func (s *SpecialPurpose) Encode(buf *bytes.Buffer) (int, error) {
	if err := s.Validate(); err != nil {
		return 0, err
	}
	return encodeExplicit(buf, s.Data)
}

// Validate checks that Data starts with a LEN octet equal to its length.
func (s *SpecialPurpose) Validate() error {
	return validateExplicit(s.Data, "SP065")
}

// String returns a string representation.
func (s *SpecialPurpose) String() string {
	if len(s.Data) <= 1 {
		return "SpecialPurpose[empty]"
	}
	return fmt.Sprintf("SpecialPurpose[%d bytes]", len(s.Data)-1)
}
