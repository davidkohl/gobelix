package v16

import (
	"bytes"
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
)

// Message types standardised for CAT065 records (§5.2.1, page 8).
const (
	MessageTypeSDPSStatus          uint8 = 1
	MessageTypeEndOfBatch          uint8 = 2
	MessageTypeServiceStatusReport uint8 = 3
)

// MessageType implements I065/000 Message Type (§5.2.1, pages 8-9): one
// octet, bits 8/1. Only types 1-3 are standardised; the edition defines no
// item presence for any other value, so Validate refuses it.
type MessageType struct {
	Type uint8
}

// Known reports whether the type is one of the standardised types 1-3.
func (m *MessageType) Known() bool {
	return m.Type >= MessageTypeSDPSStatus && m.Type <= MessageTypeServiceStatusReport
}

// Decode reads the octet. Any value decodes; Known and Validate report
// whether it is standardised.
func (m *MessageType) Decode(buf *bytes.Buffer) (int, error) {
	b, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I065/000", asterix.ErrBufferTooShort)
	}
	m.Type = b
	return 1, nil
}

// Encode writes the octet.
func (m *MessageType) Encode(buf *bytes.Buffer) (int, error) {
	if err := m.Validate(); err != nil {
		return 0, err
	}
	if err := buf.WriteByte(m.Type); err != nil {
		return 0, fmt.Errorf("writing I065/000: %w", err)
	}
	return 1, nil
}

// Validate accepts the standardised message types 1-3.
func (m *MessageType) Validate() error {
	if !m.Known() {
		return fmt.Errorf("%w: I065/000 message type %d is not standardised (1-3)", asterix.ErrInvalidMessage, m.Type)
	}
	return nil
}

// String returns the name of the message type.
func (m *MessageType) String() string {
	switch m.Type {
	case MessageTypeSDPSStatus:
		return "SDPS Status"
	case MessageTypeEndOfBatch:
		return "End of Batch"
	case MessageTypeServiceStatusReport:
		return "Service Status Report"
	}
	return fmt.Sprintf("Unknown(%d)", m.Type)
}
