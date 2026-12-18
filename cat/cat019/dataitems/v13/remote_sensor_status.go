package v13

import (
	"bytes"
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
)

// RemoteSensorEntry is the status of one remote sensor (ed 1.3 §5.2.6
// p. 17): octet 1 is the identification, octet 2 holds the capability flags
// in bits 7/5 and the status in bits 4/3; bit 8 and bits 2/1 are spare (zero
// on encode, ignored on decode).
//
// The standard describes bits 8/5 as "RS Type" and bits 4/1 as "Status" but
// lists the meaning of the individual bits 8 to 1 below; this follows the
// per-bit list.
type RemoteSensorEntry struct {
	ID     uint8
	Rx1090 bool // bit 7: receiver 1090 MHz present
	Tx1030 bool // bit 6: transmitter 1030 MHz present
	Tx1090 bool // bit 5: transmitter 1090 MHz present
	Good   bool // bit 4: RS status good (false faulted)
	Online bool // bit 3: RS operational online (false offline)
}

// RemoteSensorStatus represents I019/552 - Remote Sensor Detailed Status
// (ed 1.3 §5.2.6 p. 17). Repetitive item: REP, then REP two-octet entries.
type RemoteSensorStatus struct {
	Entries []RemoteSensorEntry
}

// Decode decodes the item. REP = 0 is an error ("at least one report").
func (s *RemoteSensorStatus) Decode(buf *bytes.Buffer) (int, error) {
	*s = RemoteSensorStatus{}
	rep, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I019/552 REP", asterix.ErrBufferTooShort)
	}
	if rep == 0 {
		return 1, fmt.Errorf("%w: I019/552 REP is 0, at least one report is required", asterix.ErrInvalidMessage)
	}
	if buf.Len() < 2*int(rep) {
		return 1, fmt.Errorf("%w: I019/552 REP %d needs %d octets, have %d", asterix.ErrBufferTooShort, rep, 2*int(rep), buf.Len())
	}
	s.Entries = make([]RemoteSensorEntry, rep)
	for i := range s.Entries {
		b := buf.Next(2)
		s.Entries[i] = RemoteSensorEntry{
			ID:     b[0],
			Rx1090: b[1]&0x40 != 0,
			Tx1030: b[1]&0x20 != 0,
			Tx1090: b[1]&0x10 != 0,
			Good:   b[1]&0x08 != 0,
			Online: b[1]&0x04 != 0,
		}
	}
	return 1 + 2*int(rep), nil
}

// Encode encodes the item.
func (s *RemoteSensorStatus) Encode(buf *bytes.Buffer) (int, error) {
	if err := s.Validate(); err != nil {
		return 0, err
	}
	out := make([]byte, 1, 1+2*len(s.Entries))
	out[0] = byte(len(s.Entries))
	for _, e := range s.Entries {
		var f byte
		if e.Rx1090 {
			f |= 0x40
		}
		if e.Tx1030 {
			f |= 0x20
		}
		if e.Tx1090 {
			f |= 0x10
		}
		if e.Good {
			f |= 0x08
		}
		if e.Online {
			f |= 0x04
		}
		out = append(out, e.ID, f)
	}
	return buf.Write(out)
}

// Validate checks that there are 1 to 255 entries.
func (s *RemoteSensorStatus) Validate() error {
	if len(s.Entries) == 0 || len(s.Entries) > 255 {
		return fmt.Errorf("%w: I019/552 needs 1 to 255 entries, got %d", asterix.ErrInvalidMessage, len(s.Entries))
	}
	return nil
}

// String returns a string representation.
func (s *RemoteSensorStatus) String() string {
	return fmt.Sprintf("RemoteSensorStatus{%+v}", s.Entries)
}
