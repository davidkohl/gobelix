package v16

import (
	"bytes"
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
)

// BatchNumber implements I065/020 Batch Number (§5.2.4, page 11): one
// octet BTN, bits 8/1, the batch completed, from 0 to N-1 for N batches
// per processing cycle. Every octet value is valid.
type BatchNumber struct {
	BTN uint8
}

// Decode reads the octet.
func (b *BatchNumber) Decode(buf *bytes.Buffer) (int, error) {
	v, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I065/020", asterix.ErrBufferTooShort)
	}
	b.BTN = v
	return 1, nil
}

// Encode writes the octet.
func (b *BatchNumber) Encode(buf *bytes.Buffer) (int, error) {
	if err := buf.WriteByte(b.BTN); err != nil {
		return 0, fmt.Errorf("writing I065/020: %w", err)
	}
	return 1, nil
}

// Validate accepts every value.
func (b *BatchNumber) Validate() error { return nil }

// String returns a string representation.
func (b *BatchNumber) String() string { return fmt.Sprintf("BTN:%d", b.BTN) }
