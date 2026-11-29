package uap

import (
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
	v16 "github.com/davidkohl/gobelix/cat/cat065/dataitems/v16"
	common "github.com/davidkohl/gobelix/cat/common/dataitems"
)

// UAP065 implements the User Application Profile for ASTERIX Category 065
// edition 1.6.
type UAP065 struct {
	*asterix.BaseUAP
}

// NewUAP065 creates a new instance of the Category 065 UAP
func NewUAP065() (*UAP065, error) {
	base, err := asterix.NewBaseUAP(asterix.Cat065, "1.6", cat065Fields)
	if err != nil {
		return nil, err
	}
	return &UAP065{BaseUAP: base}, nil
}

// CreateDataItem creates a new instance of a Cat065 data item
func (u *UAP065) CreateDataItem(id string) (asterix.DataItem, error) {
	switch id {
	case "I065/000":
		return &v16.MessageType{}, nil
	case "I065/010":
		return &common.DataSourceIdentifier{}, nil
	case "I065/015":
		return &common.ServiceIdentification{}, nil
	case "I065/020":
		return &v16.BatchNumber{}, nil
	case "I065/030":
		return &v16.TimeOfMessage{}, nil
	case "I065/040":
		return &v16.SDPSConfigurationAndStatus{}, nil
	case "I065/050":
		return &v16.ServiceStatusReport{}, nil
	case "RE065":
		return &v16.ReservedExpansion{}, nil
	case "SP065":
		return &v16.SpecialPurpose{}, nil
	default:
		return nil, fmt.Errorf("%w: %s", asterix.ErrUnknownDataItem, id)
	}
}

// presence is one row of the item presence table of §5.2.1 (page 9) for
// the items whose presence depends on the message type: true is M, false
// is X. I065/000, /010, /015 and /030 are M for every type (the UAP marks
// them Mandatory); RE065 and SP065 are not in the table and are optional.
type presence struct {
	batchNumber, sdpsStatus, serviceReport bool
}

var presenceByType = map[uint8]presence{
	v16.MessageTypeSDPSStatus:          {sdpsStatus: true},
	v16.MessageTypeEndOfBatch:          {batchNumber: true},
	v16.MessageTypeServiceStatusReport: {serviceReport: true},
}

// Validate checks the presence table of §5.2.1 (page 9) for the message
// type in I065/000: every M item present and every X item absent. It runs
// on Record.Encode and Record.Decode. A message type other than 1-3 is an
// error, since the edition defines no presence for it.
func (u *UAP065) Validate(items map[string]asterix.DataItem) error {
	if err := u.BaseUAP.Validate(items); err != nil {
		return err
	}
	mt, ok := items["I065/000"].(*v16.MessageType)
	if !ok {
		return fmt.Errorf("%w: I065/000 is not a MessageType", asterix.ErrInvalidMessage)
	}
	if err := mt.Validate(); err != nil {
		return err
	}
	p := presenceByType[mt.Type]
	for _, c := range []struct {
		id   string
		want bool
	}{
		{"I065/020", p.batchNumber},
		{"I065/040", p.sdpsStatus},
		{"I065/050", p.serviceReport},
	} {
		_, has := items[c.id]
		switch {
		case c.want && !has:
			return fmt.Errorf("%w: %s is mandatory in message type %d (%s)", asterix.ErrMandatoryField, c.id, mt.Type, mt)
		case !c.want && has:
			return fmt.Errorf("%w: %s is never present in message type %d (%s)", asterix.ErrInvalidMessage, c.id, mt.Type, mt)
		}
	}
	return nil
}

// cat065Fields is the UAP of CAT065 ed 1.6 (§5.3, Table 1, page 14).
// FRN 8-12 are spare.
var cat065Fields = []asterix.DataField{
	{FRN: 1, DataItem: "I065/010", Description: "Data Source Identifier", Type: asterix.Fixed, Length: 2, Mandatory: true},
	{FRN: 2, DataItem: "I065/000", Description: "Message Type", Type: asterix.Fixed, Length: 1, Mandatory: true},
	{FRN: 3, DataItem: "I065/015", Description: "Service Identification", Type: asterix.Fixed, Length: 1, Mandatory: true},
	{FRN: 4, DataItem: "I065/030", Description: "Time of Message", Type: asterix.Fixed, Length: 3, Mandatory: true},
	{FRN: 5, DataItem: "I065/020", Description: "Batch Number", Type: asterix.Fixed, Length: 1},
	{FRN: 6, DataItem: "I065/040", Description: "SDPS Configuration and Status", Type: asterix.Fixed, Length: 1},
	{FRN: 7, DataItem: "I065/050", Description: "Service Status Report", Type: asterix.Fixed, Length: 1},
	// FX
	{FRN: 13, DataItem: "RE065", Description: "Reserved Expansion Field", Type: asterix.Explicit},
	{FRN: 14, DataItem: "SP065", Description: "Special Purpose Field", Type: asterix.Explicit},
}
