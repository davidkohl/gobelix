// cat/cat062/i340_ref_test.go
//
// Known-byte and round-trip tests of I062/340 Measured Information (ed 1.17
// and 1.20 §5.2.23, identical layout) and of RE062, the reserved expansion
// field (CAT062 Appendix A ed 1.4).
package cat062_test

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/davidkohl/gobelix/asterix"
	v117 "github.com/davidkohl/gobelix/cat/cat062/dataitems/v117"
	v120 "github.com/davidkohl/gobelix/cat/cat062/dataitems/v120"
	"github.com/davidkohl/gobelix/cat/cat062/uap"
	common "github.com/davidkohl/gobelix/cat/common/dataitems"
)

func b(v bool) *bool { return &v }

// i340Vector: SID, POS, HEI, TYP present. SAC/SIC 3E/21; RHO 0xC080 =
// 192.5 NM (above 128 NM: RHO is unsigned); THETA 0x4000 = 90°; height
// 0xFFFC = -4 * 25 ft; report type 0xB4 = TYP 5 (single Mode S roll-call),
// SIM, TST, RAB clear.
var i340Vector = []byte{0xE4, 0x3E, 0x21, 0xC0, 0x80, 0x40, 0x00, 0xFF, 0xFC, 0xB4}

func TestI062_340KnownVectorV120(t *testing.T) {
	var m v120.MeasuredInformation
	n, err := m.Decode(bytes.NewBuffer(i340Vector))
	if err != nil || n != len(i340Vector) {
		t.Fatalf("Decode: n = %d, err %v", n, err)
	}
	if *m.SensorSAC != 0x3E || *m.SensorSIC != 0x21 {
		t.Errorf("SID = %d/%d", *m.SensorSAC, *m.SensorSIC)
	}
	if *m.MeasuredRange != 192.5 || *m.MeasuredAzimuth != 90 {
		t.Errorf("POS = %v NM / %v°, want 192.5 NM / 90°", *m.MeasuredRange, *m.MeasuredAzimuth)
	}
	if *m.Measured3DHeight != -4 {
		t.Errorf("HEI = %d, want -4 (x 25 ft)", *m.Measured3DHeight)
	}
	if *m.ReportTypeTYP != 5 || !*m.ReportTypeSIM || *m.ReportTypeRAB || !*m.ReportTypeTST {
		t.Errorf("TYP = %d SIM %v RAB %v TST %v, want 5 true false true",
			*m.ReportTypeTYP, *m.ReportTypeSIM, *m.ReportTypeRAB, *m.ReportTypeTST)
	}
	var out bytes.Buffer
	if _, err := m.Encode(&out); err != nil || !bytes.Equal(out.Bytes(), i340Vector) {
		t.Errorf("Encode = % X (%v), want % X", out.Bytes(), err, i340Vector)
	}
}

func TestI062_340KnownVectorV117(t *testing.T) {
	var m v117.MeasuredInformation
	n, err := m.Decode(bytes.NewBuffer(i340Vector))
	if err != nil || n != len(i340Vector) {
		t.Fatalf("Decode: n = %d, err %v", n, err)
	}
	if *m.MeasuredRange != 192.5 || *m.MeasuredAzimuth != 90 || *m.Measured3DHeight != -100 {
		t.Errorf("POS = %v NM / %v°, HEI %v ft", *m.MeasuredRange, *m.MeasuredAzimuth, *m.Measured3DHeight)
	}
	if *m.ReportType != 5 || !m.SimulatedTarget || m.ReportFromRamp || !m.TestTarget {
		t.Errorf("TYP = %d SIM %v RAB %v TST %v", *m.ReportType, m.SimulatedTarget, m.ReportFromRamp, m.TestTarget)
	}
	var out bytes.Buffer
	if _, err := m.Encode(&out); err != nil || !bytes.Equal(out.Bytes(), i340Vector) {
		t.Errorf("Encode = % X (%v), want % X", out.Bytes(), err, i340Vector)
	}
}

// TestI062_340ReportTypeBitsV120 sets each report type element alone.
func TestI062_340ReportTypeBitsV120(t *testing.T) {
	f := false
	for _, tc := range []struct {
		m    v120.MeasuredInformation
		want byte
	}{
		{v120.MeasuredInformation{ReportTypeTYP: u8(7), ReportTypeSIM: &f, ReportTypeRAB: &f, ReportTypeTST: &f}, 0xE0},
		{v120.MeasuredInformation{ReportTypeTYP: u8(0), ReportTypeSIM: b(true), ReportTypeRAB: &f, ReportTypeTST: &f}, 0x10},
		{v120.MeasuredInformation{ReportTypeTYP: u8(0), ReportTypeSIM: &f, ReportTypeRAB: b(true), ReportTypeTST: &f}, 0x08},
		{v120.MeasuredInformation{ReportTypeTYP: u8(0), ReportTypeSIM: &f, ReportTypeRAB: &f, ReportTypeTST: b(true)}, 0x04},
	} {
		var out bytes.Buffer
		if _, err := tc.m.Encode(&out); err != nil {
			t.Fatal(err)
		}
		if want := []byte{0x04, tc.want}; !bytes.Equal(out.Bytes(), want) {
			t.Errorf("Encode = % X, want % X", out.Bytes(), want)
		}
		var d v120.MeasuredInformation
		if _, err := d.Decode(bytes.NewBuffer(out.Bytes())); err != nil || !reflect.DeepEqual(d, tc.m) {
			t.Errorf("Decode = %+v (%v), want %+v", d, err, tc.m)
		}
	}
	if err := (&v120.MeasuredInformation{ReportTypeTYP: u8(8)}).Validate(); err == nil {
		t.Error("TYP 8 accepted")
	}
}

// TestI062_340RangeV120 checks RHO rounding, saturation and THETA wrap.
func TestI062_340RangeV120(t *testing.T) {
	for _, tc := range []struct {
		rng, az float64
		want    []byte
	}{
		{0, 0, []byte{0x00, 0x00, 0x00, 0x00}},
		{255.99609375, 359.99450683, []byte{0xFF, 0xFF, 0xFF, 0xFF}},
		{300, 360, []byte{0xFF, 0xFF, 0x00, 0x00}},
		{-1, -90, []byte{0x00, 0x00, 0xC0, 0x00}},
		{1.0 / 512, 0, []byte{0x00, 0x01, 0x00, 0x00}}, // half an LSB rounds away from zero
	} {
		m := v120.MeasuredInformation{MeasuredRange: &tc.rng, MeasuredAzimuth: &tc.az}
		var out bytes.Buffer
		if _, err := m.Encode(&out); err != nil {
			t.Fatal(err)
		}
		if want := append([]byte{0x40}, tc.want...); !bytes.Equal(out.Bytes(), want) {
			t.Errorf("range %v az %v: Encode = % X, want % X", tc.rng, tc.az, out.Bytes(), want)
		}
	}
	r, a := 256.0, 10.0
	if err := (&v120.MeasuredInformation{MeasuredRange: &r, MeasuredAzimuth: &a}).Validate(); err == nil {
		t.Error("range 256 NM accepted")
	}
}

// refVector carries every structured REF item and an undecoded GEN62.
//
//	15        LEN = 21
//	F1        CST CSN TVS STS GEN62
//	01 3E 01 09 12 34   CST: 1 entry, 3E/01, TYP 9 (WAM), LTN 0x1234
//	01 3E 21 08         CSN: 1 entry, 3E/21, TYP 8 (ADS-B)
//	01 91 FF 36         TVS: Vx 401 x 0.25 = 100.25, Vy -202 x 0.25 = -50.5 m/s
//	D5 F5 B0            STS: FDR, LNAV engaged, ATP 2; DAD present, DUP 2,
//	                    CSX no; TLI at or above, TAI at or below
//	AB CD               GEN62, not decoded
var refVector = []byte{0x15, 0xF1,
	0x01, 0x3E, 0x01, 0x09, 0x12, 0x34,
	0x01, 0x3E, 0x21, 0x08,
	0x01, 0x91, 0xFF, 0x36,
	0xD5, 0xF5, 0xB0,
	0xAB, 0xCD}

func refVectorWant() v120.ReservedExpansion {
	return v120.ReservedExpansion{
		CST: []v120.ContributingSensorTrack{{SAC: 0x3E, SIC: 0x01, TYP: v120.CSTypeWAM, LocalTrackNumber: 0x1234}},
		CSN: []v120.ContributingSensor{{SAC: 0x3E, SIC: 0x21, TYP: v120.CSTypeADSB}},
		TVS: &v120.TrackVelocitySRP{Vx: 100.25, Vy: -50.5},
		STS: &v120.SupplementaryTrackStatus{FDR: true, LNAVNotEngaged: b(false), ATP: u8(2),
			DAD: b(true), DUP: u8(2), CSX: b(false), TLI: b(false), TAI: b(true)},
		UndecodedItems: v120.REFItemGEN62,
		Undecoded:      []byte{0xAB, 0xCD},
		Data:           refVector,
	}
}

func TestREFKnownVector(t *testing.T) {
	buf := bytes.NewBuffer(append(bytes.Clone(refVector), 0x99))
	var r v120.ReservedExpansion
	n, err := r.Decode(buf)
	if err != nil || n != len(refVector) || buf.Len() != 1 {
		t.Fatalf("Decode: n = %d, err %v, left %d", n, err, buf.Len())
	}
	if want := refVectorWant(); !reflect.DeepEqual(r, want) {
		t.Errorf("Decode =\n %+v\nwant\n %+v", r, want)
	}
	want := refVectorWant()
	want.Data = nil
	var out bytes.Buffer
	if _, err := want.Encode(&out); err != nil || !bytes.Equal(out.Bytes(), refVector) {
		t.Errorf("Encode = % X (%v), want % X", out.Bytes(), err, refVector)
	}
}

// TestREFCSN is the CSN sensor list alone, with several sensors.
func TestREFCSN(t *testing.T) {
	vec := []byte{0x0C, 0x40, 0x03, 0x3E, 0x21, 0x08, 0x3E, 0x05, 0x03, 0x3E, 0x30, 0x09}
	var r v120.ReservedExpansion
	if _, err := r.Decode(bytes.NewBuffer(vec)); err != nil || r.ContentError != nil {
		t.Fatalf("Decode: %v / %v", err, r.ContentError)
	}
	want := []v120.ContributingSensor{{SAC: 0x3E, SIC: 0x21, TYP: v120.CSTypeADSB}, {SAC: 0x3E, SIC: 0x05, TYP: v120.CSTypeSSRPSR}, {SAC: 0x3E, SIC: 0x30, TYP: v120.CSTypeWAM}}
	if !reflect.DeepEqual(r.CSN, want) || r.CST != nil || r.TVS != nil || r.STS != nil {
		t.Errorf("Decode = %+v", r)
	}
	var out bytes.Buffer
	if _, err := (&v120.ReservedExpansion{CSN: want}).Encode(&out); err != nil || !bytes.Equal(out.Bytes(), vec) {
		t.Errorf("Encode = % X (%v), want % X", out.Bytes(), err, vec)
	}
}

// TestREFSTSLengths checks that STS sends only the extensions it needs and
// keeps octets beyond the second extension.
func TestREFSTSLengths(t *testing.T) {
	for _, tc := range []struct {
		sts  v120.SupplementaryTrackStatus
		want []byte
	}{
		{v120.SupplementaryTrackStatus{FDR: true}, []byte{0x80}},
		{v120.SupplementaryTrackStatus{CSX: b(true)}, []byte{0x01, 0x06}},
		{v120.SupplementaryTrackStatus{TLI: b(true)}, []byte{0x01, 0x01, 0xC0}},
		{v120.SupplementaryTrackStatus{LNAVNotEngaged: b(true), Extensions: []byte{0x03, 0x40}}, []byte{0x61, 0x01, 0x01, 0x03, 0x40}},
	} {
		r := v120.ReservedExpansion{STS: &tc.sts}
		var out bytes.Buffer
		if _, err := r.Encode(&out); err != nil {
			t.Fatal(err)
		}
		want := append([]byte{byte(2 + len(tc.want)), v120.REFItemSTS}, tc.want...)
		if !bytes.Equal(out.Bytes(), want) {
			t.Errorf("Encode = % X, want % X", out.Bytes(), want)
		}
		var d v120.ReservedExpansion
		if _, err := d.Decode(bytes.NewBuffer(want)); err != nil || d.ContentError != nil || !reflect.DeepEqual(*d.STS, tc.sts) {
			t.Errorf("Decode STS = %+v (%v / %v), want %+v", d.STS, err, d.ContentError, tc.sts)
		}
	}
}

// TestREFContentError: a REF whose content does not follow the appendix
// keeps its octets in Data, does not fail the record and re-encodes as sent.
func TestREFContentError(t *testing.T) {
	for _, vec := range [][]byte{
		{0x01},                   // no items indicator
		{0x03, 0x40, 0x02},       // CSN REP 2, no entries
		{0x03, 0x40, 0x00},       // CSN REP 0
		{0x03, 0x10, 0x01},       // STS FX set, octet missing
		{0x04, 0x20, 0x01, 0x02}, // TVS short
		{0x03, 0x00, 0x55},       // octets after the indicated items
	} {
		var r v120.ReservedExpansion
		n, err := r.Decode(bytes.NewBuffer(vec))
		if err != nil || n != len(vec) {
			t.Errorf("% X: n = %d, err %v", vec, n, err)
		}
		if r.ContentError == nil || r.CSN != nil || r.STS != nil || r.TVS != nil {
			t.Errorf("% X: ContentError %v, fields %+v", vec, r.ContentError, r)
		}
		var out bytes.Buffer
		if _, err := r.Encode(&out); err != nil || !bytes.Equal(out.Bytes(), vec) {
			t.Errorf("% X: re-encoded % X (%v)", vec, out.Bytes(), err)
		}
	}
}

func TestREFValidate(t *testing.T) {
	for name, r := range map[string]v120.ReservedExpansion{
		"empty CSN":        {CSN: []v120.ContributingSensor{}},
		"CSN TYP 16":       {CSN: []v120.ContributingSensor{{TYP: 16}}},
		"CST 256 entries":  {CST: make([]v120.ContributingSensorTrack, 256)},
		"TVS too fast":     {TVS: &v120.TrackVelocitySRP{Vx: 8192}},
		"TVS NaN":          {TVS: &v120.TrackVelocitySRP{Vy: math.NaN()}},
		"STS ATP 8":        {STS: &v120.SupplementaryTrackStatus{ATP: u8(8)}},
		"STS DUP 4":        {STS: &v120.SupplementaryTrackStatus{DUP: u8(4)}},
		"STS ext FX":       {STS: &v120.SupplementaryTrackStatus{Extensions: []byte{0x01}}},
		"undecoded no bit": {Undecoded: []byte{1}},
		"undecoded CSN":    {UndecodedItems: v120.REFItemCSN},
		"too long":         {CSN: make([]v120.ContributingSensor, 90)},
	} {
		var out bytes.Buffer
		_, err := r.Encode(&out)
		if err == nil {
			t.Errorf("%s: encoded % X", name, out.Bytes())
		} else if !errors.Is(err, asterix.ErrInvalidField) && !errors.Is(err, asterix.ErrInvalidLength) {
			t.Errorf("%s: error %v", name, err)
		}
	}
}

// TestREFRecordV117 sends a structured REF in a 1.17 record after
// I062/340 and checks that both items survive the full record round trip.
func TestREFRecordV117(t *testing.T) {
	u, err := uap.NewUAP117()
	if err != nil {
		t.Fatal(err)
	}
	rng, az := 150.5, 270.0
	mi := &v117.MeasuredInformation{SensorSAC: u8(0x3E), SensorSIC: u8(0x21), MeasuredRange: &rng, MeasuredAzimuth: &az, ReportType: u8(3)}
	ref := &v117.ReservedExpansion{CSN: []v117.ContributingSensor{{SAC: 0x3E, SIC: 0x21, TYP: v120.CSTypeSSRPSR}}}
	db, err := asterix.NewDataBlock(asterix.Cat062, u)
	if err != nil {
		t.Fatal(err)
	}
	ts := &v117.TrackStatus{SRC: 3}
	if err := db.EncodeRecord(map[string]asterix.DataItem{
		"I062/010": &common.DataSourceIdentifier{SAC: 0x3E, SIC: 0x01},
		"I062/070": &v117.TimeOfTrackInformation{Time: 1000.5},
		"I062/105": &v117.CalculatedPositionWGS84{Latitude: 50, Longitude: 8.5},
		"I062/040": &v117.TrackNumber{Value: 7},
		"I062/080": ts,
		"I062/340": mi,
		"RE062":    ref,
	}); err != nil {
		t.Fatal(err)
	}
	data, err := db.Encode()
	if err != nil {
		t.Fatal(err)
	}
	dec := asterix.NewDecoder()
	dec.RegisterUAP(u)
	got, err := dec.Decode(data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	rec := got.Records()[0]
	g, _ := rec.GetDataItem("RE062")
	gr := g.(*v117.ReservedExpansion)
	if gr.ContentError != nil || !reflect.DeepEqual(gr.CSN, ref.CSN) {
		t.Errorf("RE062 = %+v", gr)
	}
	g, _ = rec.GetDataItem("I062/340")
	gm := g.(*v117.MeasuredInformation)
	if *gm.MeasuredRange != rng || *gm.MeasuredAzimuth != az || *gm.ReportType != 3 {
		t.Errorf("I062/340 = %v", gm)
	}
}

func FuzzREF(f *testing.F) {
	f.Add(refVector)
	f.Add([]byte{0x0C, 0x40, 0x03, 0x3E, 0x21, 0x08, 0x3E, 0x05, 0x03, 0x3E, 0x30, 0x09})
	f.Add([]byte{0x07, 0x10, 0x01, 0x01, 0x01, 0x03, 0x40})
	f.Add([]byte{0x03, 0xAA, 0xBB})
	f.Fuzz(func(t *testing.T, in []byte) {
		var r v120.ReservedExpansion
		n, err := r.Decode(bytes.NewBuffer(in))
		if err != nil {
			return
		}
		if n < 1 || n > len(in) || n != len(r.Data) {
			t.Fatalf("n = %d, len(in) %d, len(Data) %d", n, len(in), len(r.Data))
		}
		var e1 bytes.Buffer
		if _, err := r.Encode(&e1); err != nil {
			t.Fatalf("re-encode of % X: %v", in[:n], err)
		}
		if r.ContentError != nil && !bytes.Equal(e1.Bytes(), in[:n]) {
			t.Fatalf("undecoded REF re-encoded % X, sent % X", e1.Bytes(), in[:n])
		}
		var r2 v120.ReservedExpansion
		if _, err := r2.Decode(bytes.NewBuffer(e1.Bytes())); err != nil || r2.ContentError != nil && r.ContentError == nil {
			t.Fatalf("decode of re-encoded % X: %v / %v", e1.Bytes(), err, r2.ContentError)
		}
		var e2 bytes.Buffer
		if _, err := r2.Encode(&e2); err != nil || !bytes.Equal(e1.Bytes(), e2.Bytes()) {
			t.Fatalf("not stable: % X then % X (%v)", e1.Bytes(), e2.Bytes(), err)
		}
	})
}

func FuzzI062_340(f *testing.F) {
	f.Add(i340Vector)
	f.Add([]byte{0xFC, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15})
	f.Fuzz(func(t *testing.T, in []byte) {
		for _, mk := range []func() asterix.DataItem{
			func() asterix.DataItem { return &v120.MeasuredInformation{} },
			func() asterix.DataItem { return &v117.MeasuredInformation{} },
		} {
			m := mk()
			if _, err := m.Decode(bytes.NewBuffer(in)); err != nil {
				continue
			}
			var e1 bytes.Buffer
			if _, err := m.Encode(&e1); err != nil {
				t.Fatalf("%T encode: %v", m, err)
			}
			m2 := mk()
			if _, err := m2.Decode(bytes.NewBuffer(e1.Bytes())); err != nil {
				t.Fatalf("%T decode of % X: %v", m, e1.Bytes(), err)
			}
			var e2 bytes.Buffer
			if _, err := m2.Encode(&e2); err != nil || !bytes.Equal(e1.Bytes(), e2.Bytes()) {
				t.Fatalf("%T not stable: % X then % X (%v)", m, e1.Bytes(), e2.Bytes(), err)
			}
		}
	})
}

// TestREFRoundTripSpareBits: a REF with non-zero spare bits (CST/CSN
// bits 8-5, STS value bits whose EP bit is 0, STS spare bits) encodes back
// to the received octets while the fields are unchanged, and is rebuilt
// canonically once a field changes.
func TestREFRoundTripSpareBits(t *testing.T) {
	in := []byte{0x0F, 0xD0, 0x01, 0x3E, 0x01, 0xF9, 0x12, 0x34, 0x01, 0x3E, 0x21, 0xA1, 0x2F, 0x59, 0x4E}
	var r v120.ReservedExpansion
	if _, err := r.Decode(bytes.NewBuffer(bytes.Clone(in))); err != nil || r.ContentError != nil {
		t.Fatalf("Decode: %v, %v", err, r.ContentError)
	}
	var out bytes.Buffer
	if _, err := r.Encode(&out); err != nil || !bytes.Equal(out.Bytes(), in) {
		t.Fatalf("Encode = % X (%v), want % X", out.Bytes(), err, in)
	}
	r.CST[0].LocalTrackNumber = 0x1235
	out.Reset()
	if _, err := r.Encode(&out); err != nil {
		t.Fatal(err)
	}
	if got := out.Bytes(); got[5] != 0x09 || got[7] != 0x35 {
		t.Errorf("changed REF = % X, want canonical rebuild with the new LTN", got)
	}
}

// TestI062_340EncodeInvalid: Encode reports invalid values instead of
// masking them or converting NaN/Inf.
func TestI062_340EncodeInvalid(t *testing.T) {
	typ := uint8(8)
	rng, az := 10.0, 20.0
	nan, inf := math.NaN(), math.Inf(1)
	base := func() v120.MeasuredInformation {
		sac, sic := uint8(1), uint8(2)
		return v120.MeasuredInformation{SensorSAC: &sac, SensorSIC: &sic, MeasuredRange: &rng, MeasuredAzimuth: &az}
	}
	cases := map[string]func(*v120.MeasuredInformation){
		"typ 8":   func(m *v120.MeasuredInformation) { m.ReportTypeTYP = &typ },
		"nan az":  func(m *v120.MeasuredInformation) { m.MeasuredAzimuth = &nan },
		"inf az":  func(m *v120.MeasuredInformation) { m.MeasuredAzimuth = &inf },
		"nan rng": func(m *v120.MeasuredInformation) { m.MeasuredRange = &nan },
		"inf rng": func(m *v120.MeasuredInformation) { m.MeasuredRange = &inf },
	}
	for name, mod := range cases {
		m := base()
		mod(&m)
		var out bytes.Buffer
		if _, err := m.Encode(&out); err == nil {
			t.Errorf("v120 %s: Encode succeeded, want error", name)
		}
	}
	{
		sac, sic := uint8(1), uint8(2)
		m := v117.MeasuredInformation{SensorSAC: &sac, SensorSIC: &sic, ReportType: &typ}
		var out bytes.Buffer
		if _, err := m.Encode(&out); err == nil {
			t.Error("v117 TYP 8: Encode succeeded, want error")
		}
	}
	for name, v := range map[string]float64{"nan": nan, "inf": inf} {
		sac, sic := uint8(1), uint8(2)
		m := v117.MeasuredInformation{SensorSAC: &sac, SensorSIC: &sic, MeasuredRange: &v, MeasuredAzimuth: &az}
		var out bytes.Buffer
		if _, err := m.Encode(&out); err == nil {
			t.Errorf("v117 %s range: Encode succeeded, want error", name)
		}
		m.MeasuredRange, m.MeasuredAzimuth = &rng, &v
		out.Reset()
		if _, err := m.Encode(&out); err == nil {
			t.Errorf("v117 %s azimuth: Encode succeeded, want error", name)
		}
	}
}
