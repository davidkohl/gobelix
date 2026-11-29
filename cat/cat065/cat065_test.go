// Tests of CAT065 ed 1.6 (EUROCONTROL-SPEC-0149-15, 21/03/2023). Known
// vectors are built bit by bit from §5.2 (pages 8-13) and the UAP of §5.3
// (page 14).
package cat065_test

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/davidkohl/gobelix/asterix"
	"github.com/davidkohl/gobelix/cat/cat065"
	v16 "github.com/davidkohl/gobelix/cat/cat065/dataitems/v16"
	"github.com/davidkohl/gobelix/cat/cat065/uap"
	common "github.com/davidkohl/gobelix/cat/common/dataitems"
)

func TestCat065Version(t *testing.T) {
	if cat065.LatestVersion() != "1.6" {
		t.Errorf("latest version %s, want 1.6", cat065.LatestVersion())
	}
	if v := cat065.AvailableVersions(); !reflect.DeepEqual(v, []string{"1.6"}) {
		t.Errorf("versions %v, want [1.6]", v)
	}
	if _, err := cat065.NewUAP("1.5"); err == nil {
		t.Error("NewUAP(1.5) succeeded")
	}
}

func newUAP(t testing.TB) asterix.UAP {
	t.Helper()
	u, err := cat065.NewUAP(cat065.Version16)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// The UAP of §5.3 Table 1 (page 14): FRN, item, fixed length.
func TestCat065UAPTable(t *testing.T) {
	u := newUAP(t)
	if u.Category() != asterix.Cat065 || u.Version() != "1.6" {
		t.Fatalf("UAP is CAT%d %s", u.Category(), u.Version())
	}
	want := []struct {
		frn  uint8
		id   string
		typ  asterix.ItemType
		len  uint8
		mand bool
	}{
		{1, "I065/010", asterix.Fixed, 2, true},
		{2, "I065/000", asterix.Fixed, 1, true},
		{3, "I065/015", asterix.Fixed, 1, true},
		{4, "I065/030", asterix.Fixed, 3, true},
		{5, "I065/020", asterix.Fixed, 1, false},
		{6, "I065/040", asterix.Fixed, 1, false},
		{7, "I065/050", asterix.Fixed, 1, false},
		{13, "RE065", asterix.Explicit, 0, false},
		{14, "SP065", asterix.Explicit, 0, false},
	}
	if len(u.Fields()) != len(want) {
		t.Fatalf("%d fields, want %d", len(u.Fields()), len(want))
	}
	for _, w := range want {
		f, ok := u.GetFieldByFRN(w.frn)
		if !ok || f.DataItem != w.id || f.Type != w.typ || f.Length != w.len || f.Mandatory != w.mand {
			t.Errorf("FRN %d = %+v, want %s %v len %d mandatory %t", w.frn, f, w.id, w.typ, w.len, w.mand)
		}
		if _, err := u.CreateDataItem(w.id); err != nil {
			t.Errorf("CreateDataItem(%s): %v", w.id, err)
		}
	}
	for frn := uint8(8); frn <= 12; frn++ {
		if _, ok := u.GetFieldByFRN(frn); ok {
			t.Errorf("FRN %d is spare in Table 1", frn)
		}
	}
	if _, err := u.CreateDataItem("I065/060"); !errors.Is(err, asterix.ErrUnknownDataItem) {
		t.Errorf("CreateDataItem(I065/060) = %v", err)
	}
}

// itemCase is a known vector: wire decodes to want, want encodes to wire.
type itemCase struct {
	name string
	wire []byte
	want asterix.DataItem
	newF func() asterix.DataItem
}

func runItemCases(t *testing.T, cases []itemCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := c.newF()
			n, err := got.Decode(bytes.NewBuffer(append([]byte(nil), c.wire...)))
			if err != nil {
				t.Fatalf("decode % X: %v", c.wire, err)
			}
			if n != len(c.wire) {
				t.Fatalf("decode consumed %d of %d octets", n, len(c.wire))
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("decode % X:\n got %+v\nwant %+v", c.wire, got, c.want)
			}
			var buf bytes.Buffer
			n, err = c.want.Encode(&buf)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			if n != buf.Len() || !bytes.Equal(buf.Bytes(), c.wire) {
				t.Fatalf("encode: got % X (n=%d), want % X", buf.Bytes(), n, c.wire)
			}
			for i := 0; i < len(c.wire); i++ {
				if _, err := c.newF().Decode(bytes.NewBuffer(append([]byte(nil), c.wire[:i]...))); err == nil {
					t.Errorf("decode of %d-octet prefix succeeded", i)
				}
			}
		})
	}
}

func cfg() asterix.DataItem { return &v16.SDPSConfigurationAndStatus{} }

func TestCat065ItemsKnownBytes(t *testing.T) {
	runItemCases(t, []itemCase{
		// I065/000 bits 8/1 (§5.2.1, page 8).
		{"000 SDPS status", []byte{0x01}, &v16.MessageType{Type: 1}, func() asterix.DataItem { return &v16.MessageType{} }},
		{"000 end of batch", []byte{0x02}, &v16.MessageType{Type: 2}, func() asterix.DataItem { return &v16.MessageType{} }},
		{"000 service status report", []byte{0x03}, &v16.MessageType{Type: 3}, func() asterix.DataItem { return &v16.MessageType{} }},
		// I065/010 SAC bits 16/9, SIC bits 8/1 (§5.2.2, page 10).
		{"010", []byte{0x19, 0x0A}, &common.DataSourceIdentifier{SAC: 0x19, SIC: 0x0A},
			func() asterix.DataItem { return &common.DataSourceIdentifier{} }},
		// I065/015 bits 8/1 (§5.2.3, page 10).
		{"015", []byte{0x07}, &common.ServiceIdentification{Value: 7},
			func() asterix.DataItem { return &common.ServiceIdentification{} }},
		// I065/020 BTN bits 8/1 (§5.2.4, page 11).
		{"020 BTN 0", []byte{0x00}, &v16.BatchNumber{BTN: 0}, func() asterix.DataItem { return &v16.BatchNumber{} }},
		{"020 BTN 255", []byte{0xFF}, &v16.BatchNumber{BTN: 255}, func() asterix.DataItem { return &v16.BatchNumber{} }},
		// I065/030 LSB 2^-7 s (§5.2.5, page 11).
		{"030 LSB", []byte{0x00, 0x00, 0x01}, &v16.TimeOfMessage{Time: 1.0 / 128},
			func() asterix.DataItem { return &v16.TimeOfMessage{} }},
		{"030 noon", []byte{0x54, 0x60, 0x00}, &v16.TimeOfMessage{Time: 43200},
			func() asterix.DataItem { return &v16.TimeOfMessage{} }},
		{"030 last count of the day", []byte{0xA8, 0xBF, 0xFF}, &v16.TimeOfMessage{Time: 86400 - 1.0/128},
			func() asterix.DataItem { return &v16.TimeOfMessage{} }},
		// I065/040 bit by bit (§5.2.6, page 12).
		{"040 all zero", []byte{0x00}, &v16.SDPSConfigurationAndStatus{}, cfg},
		{"040 NOGO=01 degraded (bit 7)", []byte{0x40}, &v16.SDPSConfigurationAndStatus{NOGO: v16.NOGODegraded}, cfg},
		{"040 NOGO=10 not connected (bit 8)", []byte{0x80}, &v16.SDPSConfigurationAndStatus{NOGO: v16.NOGONotConnected}, cfg},
		{"040 NOGO=11 unknown", []byte{0xC0}, &v16.SDPSConfigurationAndStatus{NOGO: v16.NOGOUnknown}, cfg},
		{"040 OVL (bit 6)", []byte{0x20}, &v16.SDPSConfigurationAndStatus{OVL: true}, cfg},
		{"040 TSV (bit 5)", []byte{0x10}, &v16.SDPSConfigurationAndStatus{TSV: true}, cfg},
		{"040 PSS=01 SDPS-1 (bit 3)", []byte{0x04}, &v16.SDPSConfigurationAndStatus{PSS: v16.PSSSDPS1Selected}, cfg},
		{"040 PSS=10 SDPS-2 (bit 4)", []byte{0x08}, &v16.SDPSConfigurationAndStatus{PSS: v16.PSSSDPS2Selected}, cfg},
		{"040 PSS=11 SDPS-3", []byte{0x0C}, &v16.SDPSConfigurationAndStatus{PSS: v16.PSSSDPS3Selected}, cfg},
		{"040 STTN (bit 2)", []byte{0x02}, &v16.SDPSConfigurationAndStatus{STTN: true}, cfg},
		{"040 all set but spare", []byte{0xFE}, &v16.SDPSConfigurationAndStatus{NOGO: 3, OVL: true, TSV: true, PSS: 3, STTN: true}, cfg},
		// I065/050 REPORT bits 8/1 (§5.2.7, page 13).
		{"050 report 1", []byte{0x01}, &v16.ServiceStatusReport{Report: v16.ReportServiceDegradation},
			func() asterix.DataItem { return &v16.ServiceStatusReport{} }},
		{"050 report 16", []byte{0x10}, &v16.ServiceStatusReport{Report: v16.ReportMainAndBackupRadarFailed},
			func() asterix.DataItem { return &v16.ServiceStatusReport{} }},
		// RE/SP: LEN counts itself (Part 1 ed 3.1 §5.2.5.4-5).
		{"RE065", []byte{0x03, 0x80, 0x01}, &v16.ReservedExpansion{Data: []byte{0x03, 0x80, 0x01}},
			func() asterix.DataItem { return &v16.ReservedExpansion{} }},
		{"SP065 empty", []byte{0x01}, &v16.SpecialPurpose{Data: []byte{0x01}},
			func() asterix.DataItem { return &v16.SpecialPurpose{} }},
		{"SP065", []byte{0x02, 0xAB}, &v16.SpecialPurpose{Data: []byte{0x02, 0xAB}},
			func() asterix.DataItem { return &v16.SpecialPurpose{} }},
	})
}

// Bit 1 of I065/040 is spare: decoders must not rely on it (§4.3, page 5),
// and the encoder sets it to zero.
func TestCat065ConfigSpareBitIgnored(t *testing.T) {
	var s v16.SDPSConfigurationAndStatus
	if _, err := s.Decode(bytes.NewBuffer([]byte{0x47})); err != nil {
		t.Fatal(err)
	}
	want := v16.SDPSConfigurationAndStatus{NOGO: v16.NOGODegraded, PSS: v16.PSSSDPS1Selected, STTN: true}
	if s != want {
		t.Fatalf("0x47 decoded to %+v, want %+v", s, want)
	}
	var buf bytes.Buffer
	if _, err := s.Encode(&buf); err != nil || !bytes.Equal(buf.Bytes(), []byte{0x46}) {
		t.Fatalf("re-encode % X, %v; want 46", buf.Bytes(), err)
	}
}

func TestCat065TimeOutOfDayDecodesInvalid(t *testing.T) {
	for _, w := range [][]byte{{0xA8, 0xC0, 0x00}, {0xFF, 0xFF, 0xFF}} {
		tm := new(v16.TimeOfMessage)
		if _, err := tm.Decode(bytes.NewBuffer(w)); err != nil {
			t.Errorf("I065/030 % X: %v", w, err)
		}
		if tm.Validate() == nil {
			t.Errorf("I065/030 % X not flagged invalid", w)
		}
		if _, err := tm.Encode(new(bytes.Buffer)); err == nil {
			t.Errorf("I065/030 % X encoded", w)
		}
	}
}

func TestCat065EncodeRounding(t *testing.T) {
	var buf bytes.Buffer
	if _, err := (&v16.TimeOfMessage{Time: 43200 + 0.6/128}).Encode(&buf); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), []byte{0x54, 0x60, 0x01}) {
		t.Fatalf("got % X, want 54 60 01", buf.Bytes())
	}
}

func TestCat065ItemValidation(t *testing.T) {
	for name, item := range map[string]asterix.DataItem{
		"000 type 0":             &v16.MessageType{Type: 0},
		"000 type 4":             &v16.MessageType{Type: 4},
		"030 negative":           &v16.TimeOfMessage{Time: -1.0 / 128},
		"030 86400":              &v16.TimeOfMessage{Time: 86400},
		"030 rounds to midnight": &v16.TimeOfMessage{Time: 86400 - 0.4/128},
		"030 NaN":                &v16.TimeOfMessage{Time: math.NaN()},
		"030 +Inf":               &v16.TimeOfMessage{Time: math.Inf(1)},
		"040 NOGO 4":             &v16.SDPSConfigurationAndStatus{NOGO: 4},
		"040 PSS 4":              &v16.SDPSConfigurationAndStatus{PSS: 4},
		"RE LEN mismatch":        &v16.ReservedExpansion{Data: []byte{0x03, 0x00}},
		"SP LEN mismatch":        &v16.SpecialPurpose{Data: []byte{0x01, 0x00}},
		"SP 256 octets":          &v16.SpecialPurpose{Data: make([]byte, 256)},
	} {
		if _, err := item.Encode(new(bytes.Buffer)); err == nil {
			t.Errorf("%s: encode accepted an invalid value", name)
		}
	}
	if r := (&v16.ServiceStatusReport{Report: 17}); r.Defined() || r.String() != "Undefined(17)" {
		t.Errorf("report 17: Defined %t, %q", r.Defined(), r.String())
	}
	if r := (&v16.ServiceStatusReport{Report: 0}); r.Defined() {
		t.Error("report 0 is defined")
	}
}

func block(records ...[]byte) []byte {
	body := bytes.Join(records, nil)
	n := len(body) + 3
	return append([]byte{65, byte(n >> 8), byte(n)}, body...)
}

// Records with every FSPEC bit and item octet written out by hand.
var (
	// SDPS status: FRN 1,2,3,4,6 -> FSPEC 1111 0100 = F4. SAC 25 SIC 10,
	// type 1, service 7, 12:00:00, I065/040 NOGO=01 PSS=01 STTN=1 = 0100 0110.
	recSDPSStatus = []byte{0xF4, 0x19, 0x0A, 0x01, 0x07, 0x54, 0x60, 0x00, 0x46}
	// End of batch: FRN 1-5 -> F8. BTN 3, 12:00:00.5 (counts 0x546040).
	recEndOfBatch = []byte{0xF8, 0x19, 0x0A, 0x02, 0x07, 0x54, 0x60, 0x40, 0x03}
	// Service status report: FRN 1,2,3,4,7 -> F2. REPORT 14.
	recServiceReport = []byte{0xF2, 0x19, 0x0A, 0x03, 0x07, 0x54, 0x60, 0x80, 0x0E}
	// SDPS status with RE and SP: FSPEC F5 (FX) then FRN 13,14 -> 0000 0110 = 06.
	recWithRESP = []byte{0xF5, 0x06, 0x19, 0x0A, 0x01, 0x07, 0x54, 0x60, 0xC0, 0x20, 0x03, 0x80, 0x01, 0x02, 0xAB}
)

func recordItems() []map[string]asterix.DataItem {
	base := func(mt uint8, tod float64) map[string]asterix.DataItem {
		return map[string]asterix.DataItem{
			"I065/010": &common.DataSourceIdentifier{SAC: 25, SIC: 10},
			"I065/000": &v16.MessageType{Type: mt},
			"I065/015": &common.ServiceIdentification{Value: 7},
			"I065/030": &v16.TimeOfMessage{Time: tod},
		}
	}
	r1 := base(1, 43200)
	r1["I065/040"] = &v16.SDPSConfigurationAndStatus{NOGO: v16.NOGODegraded, PSS: v16.PSSSDPS1Selected, STTN: true}
	r2 := base(2, 43200.5)
	r2["I065/020"] = &v16.BatchNumber{BTN: 3}
	r3 := base(3, 43201)
	r3["I065/050"] = &v16.ServiceStatusReport{Report: v16.ReportServiceSynchronisedOnBackupRadar}
	r4 := base(1, 43201.5)
	r4["I065/040"] = &v16.SDPSConfigurationAndStatus{OVL: true}
	r4["RE065"] = &v16.ReservedExpansion{Data: []byte{0x03, 0x80, 0x01}}
	r4["SP065"] = &v16.SpecialPurpose{Data: []byte{0x02, 0xAB}}
	return []map[string]asterix.DataItem{r1, r2, r3, r4}
}

// The items encode to the hand-built octets, and those octets decode back
// to the items, all four records in one data block.
func TestCat065RoundTripKnownBlock(t *testing.T) {
	u := newUAP(t)
	want := block(recSDPSStatus, recEndOfBatch, recServiceReport, recWithRESP)

	db, err := asterix.NewDataBlock(asterix.Cat065, u)
	if err != nil {
		t.Fatal(err)
	}
	items := recordItems()
	for i, it := range items {
		if err := db.EncodeRecord(it); err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
	}
	got, err := db.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("encode:\n got % X\nwant % X", got, want)
	}

	dec, err := asterix.NewDecoder(asterix.WithPreloadedUAPs(u)).Decode(want)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	recs := dec.Records()
	if len(recs) != len(items) {
		t.Fatalf("%d records, want %d", len(recs), len(items))
	}
	for i, r := range recs {
		if !reflect.DeepEqual(r.Items(), items[i]) {
			t.Errorf("record %d:\n got %+v\nwant %+v", i, r.Items(), items[i])
		}
	}
	again, err := dec.Encode()
	if err != nil || !bytes.Equal(again, want) {
		t.Fatalf("re-encode % X, %v", again, err)
	}
}

// The presence table of §5.2.1 (page 9), checked on encode and on decode.
func TestCat065PresencePerMessageType(t *testing.T) {
	u := newUAP(t)
	extra := map[string]asterix.DataItem{
		"I065/020": &v16.BatchNumber{BTN: 1},
		"I065/040": &v16.SDPSConfigurationAndStatus{},
		"I065/050": &v16.ServiceStatusReport{Report: 1},
	}
	table := map[uint8]map[string]bool{ // true M, false X
		1: {"I065/020": false, "I065/040": true, "I065/050": false},
		2: {"I065/020": true, "I065/040": false, "I065/050": false},
		3: {"I065/020": false, "I065/040": false, "I065/050": true},
	}
	valid := func(mt uint8) map[string]asterix.DataItem {
		m := map[string]asterix.DataItem{
			"I065/010": &common.DataSourceIdentifier{SAC: 1, SIC: 2},
			"I065/000": &v16.MessageType{Type: mt},
			"I065/015": &common.ServiceIdentification{Value: 0},
			"I065/030": &v16.TimeOfMessage{Time: 0},
		}
		for id, m2 := range table[mt] {
			if m2 {
				m[id] = extra[id]
			}
		}
		return m
	}
	encode := func(items map[string]asterix.DataItem) ([]byte, error) {
		db, _ := asterix.NewDataBlock(asterix.Cat065, u)
		if err := db.EncodeRecord(items); err != nil {
			return nil, err
		}
		return db.Encode()
	}
	for mt, row := range table {
		ok := valid(mt)
		wire, err := encode(ok)
		if err != nil {
			t.Fatalf("type %d valid record: %v", mt, err)
		}
		if _, err := asterix.NewDecoder(asterix.WithPreloadedUAPs(u)).Decode(wire); err != nil {
			t.Fatalf("type %d valid record decode: %v", mt, err)
		}
		// Every M item removed, including the four common ones.
		for _, id := range []string{"I065/010", "I065/000", "I065/015", "I065/030", "I065/020", "I065/040", "I065/050"} {
			if _, has := ok[id]; !has {
				continue
			}
			bad := valid(mt)
			delete(bad, id)
			if err := u.Validate(bad); !errors.Is(err, asterix.ErrMandatoryField) {
				t.Errorf("type %d without %s: %v", mt, id, err)
			}
			if _, err := encode(bad); err == nil {
				t.Errorf("type %d without %s encoded", mt, id)
			}
		}
		// Every X item added, encoded and as hand-patched octets.
		for id, m := range row {
			if m {
				continue
			}
			bad := valid(mt)
			bad[id] = extra[id]
			if err := u.Validate(bad); !errors.Is(err, asterix.ErrInvalidMessage) {
				t.Errorf("type %d with %s: %v", mt, id, err)
			}
			if _, err := encode(bad); err == nil {
				t.Errorf("type %d with %s encoded", mt, id)
			}
		}
	}
	// X items on the wire: an end of batch carrying I065/040, and an SDPS
	// status carrying I065/020.
	for name, rec := range map[string][]byte{
		"type 2 with 040": {0xFC, 0x19, 0x0A, 0x02, 0x07, 0x54, 0x60, 0x00, 0x03, 0x00},
		"type 1 with 020": {0xFC, 0x19, 0x0A, 0x01, 0x07, 0x54, 0x60, 0x00, 0x03, 0x00},
		"type 3 no 050":   {0xF0, 0x19, 0x0A, 0x03, 0x07, 0x54, 0x60, 0x00},
		"type 0":          {0xF0, 0x19, 0x0A, 0x00, 0x07, 0x54, 0x60, 0x00},
		"type 4":          {0xF0, 0x19, 0x0A, 0x04, 0x07, 0x54, 0x60, 0x00},
		"no 015":          {0xD4, 0x19, 0x0A, 0x01, 0x54, 0x60, 0x00, 0x00},
	} {
		db, err := asterix.NewDecoder(asterix.WithPreloadedUAPs(u)).Decode(block(rec))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if errs := u.(*uap.UAP065).Check(db.Records()[0]); len(errs) == 0 {
			t.Errorf("%s: decoded without a Check finding", name)
		}
	}
}

// One record that violates the presence table or has an unknown type does
// not discard the others of the block; Check flags it, encode refuses it.
func TestCat065LenientDecodeMixedBlock(t *testing.T) {
	u := newUAP(t)
	u65 := u.(*uap.UAP065)
	type4 := []byte{0xF0, 0x19, 0x0A, 0x04, 0x07, 0x54, 0x60, 0x00}
	type1With020 := []byte{0xFC, 0x19, 0x0A, 0x01, 0x07, 0x54, 0x60, 0x00, 0x03, 0x46}
	timeDay := []byte{0xF4, 0x19, 0x0A, 0x01, 0x07, 0xA8, 0xC0, 0x00, 0x46}
	db, err := asterix.NewDecoder(asterix.WithPreloadedUAPs(u)).Decode(
		block(recSDPSStatus, type4, type1With020, timeDay, recEndOfBatch))
	if err != nil {
		t.Fatal(err)
	}
	recs := db.Records()
	if len(recs) != 5 {
		t.Fatalf("%d records, want 5", len(recs))
	}
	wantFlag := []bool{false, true, true, true, false}
	for i, r := range recs {
		errs := u65.Check(r)
		if (len(errs) > 0) != wantFlag[i] {
			t.Errorf("record %d: Check = %v", i, errs)
		}
		if err := r.Validate(); (err != nil) != wantFlag[i] {
			t.Errorf("record %d: Validate = %v", i, err)
		}
	}
	mt, _ := recs[1].GetDataItem("I065/000")
	if mt.(*v16.MessageType).Known() {
		t.Error("type 4 reports Known")
	}
	if !errors.Is(u65.Check(recs[2])[0], asterix.ErrInvalidMessage) {
		t.Errorf("type 1 with 020: %v", u65.Check(recs[2]))
	}
	// Encode stays strict.
	for _, i := range []int{1, 2, 3} {
		enc, _ := asterix.NewDataBlock(asterix.Cat065, u)
		if err := enc.EncodeRecord(recs[i].Items()); err != nil {
			continue
		}
		if _, err := enc.Encode(); err == nil {
			t.Errorf("record %d encoded", i)
		}
	}
}

func TestCat065MalformedRecordsFail(t *testing.T) {
	d := asterix.NewDecoder(asterix.WithPreloadedUAPs(newUAP(t)))
	for _, rec := range [][]byte{recSDPSStatus, recEndOfBatch, recServiceReport, recWithRESP} {
		for i := 1; i < len(rec); i++ {
			if _, err := d.Decode(block(rec[:i])); err == nil {
				t.Errorf("truncated record % X decoded without error", rec[:i])
			}
		}
	}
	for name, rec := range map[string][]byte{
		"spare FRN 8":     {0xF5, 0x80, 0x19, 0x0A, 0x01, 0x07, 0x54, 0x60, 0x00, 0x00},
		"RE LEN 0":        {0xF5, 0x04, 0x19, 0x0A, 0x01, 0x07, 0x54, 0x60, 0x00, 0x00, 0x00},
		"SP LEN too long": {0xF5, 0x02, 0x19, 0x0A, 0x01, 0x07, 0x54, 0x60, 0x00, 0x00, 0x05, 0x00},
	} {
		if _, err := d.Decode(block(rec)); err == nil {
			t.Errorf("%s: decoded without error", name)
		}
	}
}

// FuzzCat065Decode: no input panics; whatever decodes re-encodes, and the
// re-encoded block decodes and encodes to itself (a spare bit is the only
// octet content the codec may normalise).
func FuzzCat065Decode(f *testing.F) {
	f.Add(block(recSDPSStatus))
	f.Add(block(recEndOfBatch, recServiceReport))
	f.Add(block(recWithRESP))
	d := asterix.NewDecoder(asterix.WithPreloadedUAPs(newUAP(f)))
	f.Fuzz(func(t *testing.T, data []byte) {
		db, err := d.Decode(data)
		if err != nil {
			return
		}
		out, err := db.Encode()
		if err != nil {
			return // e.g. SAC/SIC 0 decode but do not encode
		}
		db2, err := d.Decode(out)
		if err != nil {
			t.Fatalf("re-encoded block % X does not decode: %v", out, err)
		}
		out2, err := db2.Encode()
		if err != nil || !bytes.Equal(out, out2) {
			t.Fatalf("encode not stable:\n% X\n% X (%v)", out, out2, err)
		}
	})
}
