package uap

import (
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
	v13 "github.com/davidkohl/gobelix/cat/cat019/dataitems/v13"
)

// UAP13 implements the User Application Profile of ASTERIX Category 019
// edition 1.3.
type UAP13 struct {
	*asterix.BaseUAP
}

// NewUAP13 creates the Category 019 edition 1.3 UAP.
func NewUAP13() (*UAP13, error) {
	base, err := asterix.NewBaseUAP(asterix.Cat019, "1.3", cat019Fields)
	if err != nil {
		return nil, err
	}
	return &UAP13{BaseUAP: base}, nil
}

// CreateDataItem creates a new instance of a Cat019 data item.
func (u *UAP13) CreateDataItem(id string) (asterix.DataItem, error) {
	switch id {
	case "I019/010":
		return &v13.DataSourceIdentifier{}, nil
	case "I019/000":
		return &v13.MessageType{}, nil
	case "I019/140":
		return &v13.TimeOfDay{}, nil
	case "I019/550":
		return &v13.SystemStatus{}, nil
	case "I019/551":
		return &v13.TrackingProcessorStatus{}, nil
	case "I019/552":
		return &v13.RemoteSensorStatus{}, nil
	case "I019/553":
		return &v13.ReferenceTransponderStatus{}, nil
	case "I019/600":
		return &v13.ReferencePosition{}, nil
	case "I019/610":
		return &v13.ReferenceHeight{}, nil
	case "I019/620":
		return &v13.Undulation{}, nil
	case "RE019":
		return &v13.ReservedExpansion{}, nil
	case "SP019":
		return &v13.SpecialPurpose{}, nil
	default:
		return nil, fmt.Errorf("%w: %s", asterix.ErrUnknownDataItem, id)
	}
}

// cat019Fields is the standard UAP of CAT019 ed 1.3 (§5.3.1, Table 3, p. 21).
// FRN 11 and 12 are spare.
var cat019Fields = []asterix.DataField{
	{FRN: 1, DataItem: "I019/010", Description: "Data Source Identifier", Type: asterix.Fixed, Length: 2},
	{FRN: 2, DataItem: "I019/000", Description: "Message Type", Type: asterix.Fixed, Length: 1},
	{FRN: 3, DataItem: "I019/140", Description: "Time of Day", Type: asterix.Fixed, Length: 3},
	{FRN: 4, DataItem: "I019/550", Description: "System Status", Type: asterix.Fixed, Length: 1},
	{FRN: 5, DataItem: "I019/551", Description: "Tracking Processor Detailed Status", Type: asterix.Fixed, Length: 1},
	{FRN: 6, DataItem: "I019/552", Description: "Remote Sensor Detailed Status", Type: asterix.Repetitive},
	{FRN: 7, DataItem: "I019/553", Description: "Reference Transponder Detailed Status", Type: asterix.Extended, Length: 1},
	// FX
	{FRN: 8, DataItem: "I019/600", Description: "Position of the MLT System Reference Point", Type: asterix.Fixed, Length: 8},
	{FRN: 9, DataItem: "I019/610", Description: "Height of the MLT System Reference Point", Type: asterix.Fixed, Length: 2},
	{FRN: 10, DataItem: "I019/620", Description: "WGS-84 Undulation", Type: asterix.Fixed, Length: 1},
	// FRN 11, 12 spare
	{FRN: 13, DataItem: "RE019", Description: "Reserved Expansion Field", Type: asterix.Explicit},
	{FRN: 14, DataItem: "SP019", Description: "Special Purpose Field", Type: asterix.Explicit},
}
