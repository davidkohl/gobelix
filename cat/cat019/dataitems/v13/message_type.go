package v13

import (
	"bytes"
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
)

// Message types of I019/000 (ed 1.3 §5.2.1 p. 11).
const (
	MsgStartOfUpdateCycle = 1
	MsgPeriodicStatus     = 2
	MsgEventStatus        = 3
)

// MessageType represents I019/000 - Message Type (ed 1.3 §5.2.1 p. 11).
// One-octet fixed item.
type MessageType struct {
	Type uint8
}

// Decode decodes the item.
func (m *MessageType) Decode(buf *bytes.Buffer) (int, error) {
	*m = MessageType{}
	b, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I019/000", asterix.ErrBufferTooShort)
	}
	m.Type = b
	return 1, nil
}

// Encode encodes the item.
func (m *MessageType) Encode(buf *bytes.Buffer) (int, error) {
	if err := buf.WriteByte(m.Type); err != nil {
		return 0, fmt.Errorf("writing I019/000: %w", err)
	}
	return 1, nil
}

// Validate accepts every value (all values are reserved for standard use).
func (m *MessageType) Validate() error { return nil }

// String returns a string representation.
func (m *MessageType) String() string {
	switch m.Type {
	case MsgStartOfUpdateCycle:
		return "MessageType{Start of Update Cycle}"
	case MsgPeriodicStatus:
		return "MessageType{Periodic Status Message}"
	case MsgEventStatus:
		return "MessageType{Event-triggered Status Message}"
	}
	return fmt.Sprintf("MessageType{%d}", m.Type)
}
