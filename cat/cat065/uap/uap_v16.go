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
// on Record.Encode and rejects a message type other than 1-3, since the
// edition defines no presence for it. Decoding is lenient: see
// ValidateDecode and Check.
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
	if t, ok := items["I065/030"]; ok {
		if err := t.Validate(); err != nil {
			return err
		}
	}
	return u.presenceError(items, mt)
}

var presenceItems = []string{"I065/020", "I065/040", "I065/050"}

func (u *UAP065) presenceError(items map[string]asterix.DataItem, mt *v16.MessageType) error {
	for _, id := range presenceItems {
		if err := presenceItem(items, mt, id); err != nil {
			return err
		}
	}
	return nil
}

func presenceItem(items map[string]asterix.DataItem, mt *v16.MessageType, id string) error {
	p := presenceByType[mt.Type]
	want := map[string]bool{"I065/020": p.batchNumber, "I065/040": p.sdpsStatus, "I065/050": p.serviceReport}[id]
	_, has := items[id]
	switch {
	case want && !has:
		return fmt.Errorf("%w: %s is mandatory in message type %d (%s)", asterix.ErrMandatoryField, id, mt.Type, mt)
	case !want && has:
		return fmt.Errorf("%w: %s is never present in message type %d (%s)", asterix.ErrInvalidMessage, id, mt.Type, mt)
	}
	return nil
}

// ValidateDecode implements asterix.DecodeValidator. A decoded record is
// never rejected for its content (unknown message type, presence table,
// I065/030 of a day or more), so that one such record does not discard the
// rest of the data block. Use Check to find the violations.
func (u *UAP065) ValidateDecode(map[string]asterix.DataItem) error { return nil }

// Check returns the violations of the record that Validate would reject,
// without failing: a missing mandatory item, an item present that the
// message type excludes, an unknown message type, a message type or time
// that does not validate. A conforming record returns nil.
func (u *UAP065) Check(r *asterix.Record) []error {
	return u.CheckItems(r.Items())
}

// CheckItems is Check for a map of data items.
func (u *UAP065) CheckItems(items map[string]asterix.DataItem) []error {
	var errs []error
	for _, f := range u.Fields() {
		if f.Mandatory {
			if _, ok := items[f.DataItem]; !ok {
				errs = append(errs, fmt.Errorf("%w: %s", asterix.ErrMandatoryField, f.DataItem))
			}
		}
	}
	if t, ok := items["I065/030"]; ok {
		if err := t.Validate(); err != nil {
			errs = append(errs, err)
		}
	}
	mt, ok := items["I065/000"].(*v16.MessageType)
	if !ok {
		return errs
	}
	if !mt.Known() {
		return append(errs, mt.Validate())
	}
	for _, id := range presenceItems {
		if err := presenceItem(items, mt, id); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

func (u *UAP065) presenceItem(items map[string]asterix.DataItem, mt *v16.MessageType, id string) error {
	p := presenceByType[mt.Type]
	want := map[string]bool{"I065/020": p.batchNumber, "I065/040": p.sdpsStatus, "I065/050": p.serviceReport}[id]
	_, has := items[id]
	switch {
	case want && !has:
		return fmt.Errorf("%w: %s is mandatory in message type %d (%s)", asterix.ErrMandatoryField, id, mt.Type, mt)
	case !want && has:
		return fmt.Errorf("%w: %s is never present in message type %d (%s)", asterix.ErrInvalidMessage, id, mt.Type, mt)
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
