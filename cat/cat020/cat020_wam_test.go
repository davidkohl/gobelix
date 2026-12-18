package cat020_test

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"github.com/davidkohl/gobelix/asterix"
	"github.com/davidkohl/gobelix/cat/cat020"
	v15 "github.com/davidkohl/gobelix/cat/cat020/dataitems/v15"
	common "github.com/davidkohl/gobelix/cat/common/dataitems"
)

func TestCat020PositionAccuracy(t *testing.T) {
	wire := []byte{
		0xE0,                               // DOP, SDP, SDH
		0x00, 0x04, 0x00, 0x08, 0x00, 0x02, // DOP x 1.0, y 2.0, xy 0.5
		0x00, 0x50, 0x00, 0xA0, 0xFF, 0xFE, // sigma x 20 m, y 40 m, rho -0.5
		0x00, 0x14, // sigma GH 10 m
	}
	var p v15.PositionAccuracy
	n, err := p.Decode(bytes.NewBuffer(wire))
	if err != nil || n != len(wire) {
		t.Fatalf("decode: n=%d err=%v", n, err)
	}
	if !p.HasDOP || !p.HasSDP || !p.HasSDH {
		t.Fatalf("flags %+v", p)
	}
	if p.DOPxValue() != 1.0 || p.DOPyValue() != 2.0 || p.DOPxyValue() != 0.5 {
		t.Errorf("DOP %v %v %v", p.DOPxValue(), p.DOPyValue(), p.DOPxyValue())
	}
	if p.SigmaX != 0x50 || p.SigmaXMeters() != 20.0 || p.SigmaY != 0xA0 || p.SigmaYMeters() != 40.0 {
		t.Errorf("sigma %+v", p)
	}
	if p.RhoRaw != -2 || p.Rho() != -0.5 {
		t.Errorf("rho %d %v", p.RhoRaw, p.Rho())
	}
	if p.SigmaGH != 0x14 || p.SigmaGHMeters() != 10.0 {
		t.Errorf("sigma GH %d", p.SigmaGH)
	}
	if !bytes.Equal(p.RawData, wire) {
		t.Errorf("RawData % X", p.RawData)
	}

	// Encode from the structured fields only gives the same octets.
	q := v15.PositionAccuracy{HasDOP: true, DOPx: 4, DOPy: 8, DOPxy: 2,
		HasSDP: true, SigmaX: 0x50, SigmaY: 0xA0, RhoRaw: -2, HasSDH: true, SigmaGH: 0x14}
	var out bytes.Buffer
	if n, err := q.Encode(&out); err != nil || n != len(wire) || !bytes.Equal(out.Bytes(), wire) {
		t.Fatalf("encode: % X n=%d err=%v", out.Bytes(), n, err)
	}

	// Every strict prefix fails; a reused struct is reset.
	for i := 0; i < len(wire); i++ {
		if _, err := (&v15.PositionAccuracy{}).Decode(bytes.NewBuffer(wire[:i])); err == nil {
			t.Errorf("%d-octet prefix decoded", i)
		}
	}
	var again v15.PositionAccuracy
	_, _ = again.Decode(bytes.NewBuffer(wire))
	if _, err := again.Decode(bytes.NewBuffer([]byte{0x20, 0x00, 0x04})); err != nil {
		t.Fatal(err)
	}
	if again.HasDOP || again.HasSDP || again.SigmaX != 0 || again.RhoRaw != 0 || again.SigmaGH != 4 || !bytes.Equal(again.RawData, []byte{0x20, 0, 4}) {
		t.Errorf("not reset: %+v", again)
	}
	// Failed decode leaves an empty struct.
	_, _ = again.Decode(bytes.NewBuffer([]byte{0x80, 0x00}))
	if again.HasSDH || again.SigmaGH != 0 || again.RawData != nil {
		t.Errorf("not reset after error: %+v", again)
	}
	// Each subfield alone, and spare bits.
	for _, w := range [][]byte{{0x80, 0, 1, 0, 2, 0, 3}, {0x40, 0, 1, 0, 2, 0xFF, 0xFF}, {0x20, 0, 1}, {0x00}} {
		var x v15.PositionAccuracy
		if _, err := x.Decode(bytes.NewBuffer(w)); err != nil {
			t.Fatalf("% X: %v", w, err)
		}
		var b bytes.Buffer
		if _, err := x.Encode(&b); err != nil || !bytes.Equal(b.Bytes(), w) {
			t.Errorf("round trip % X: got % X err %v", w, b.Bytes(), err)
		}
	}
	for _, w := range [][]byte{{0x10}, {0x01}} {
		if _, err := (&v15.PositionAccuracy{}).Decode(bytes.NewBuffer(w)); !errors.Is(err, asterix.ErrInvalidField) {
			t.Errorf("% X: err %v", w, err)
		}
	}
	if _, err := (&v15.PositionAccuracy{}).Encode(&bytes.Buffer{}); err == nil {
		t.Error("empty item encoded")
	}
}

func TestCat020DescriptorCF(t *testing.T) {
	cases := []struct {
		wire []byte
		cf   uint8
	}{
		{[]byte{0x81, 0x01, 0x40}, 1},
		{[]byte{0x81, 0x01, 0x80}, 2},
		{[]byte{0x81, 0x01, 0xC0}, 3},
		{[]byte{0x81, 0x01, 0x00}, 0},
		// a 4th extent (and a 5th) is skipped
		{[]byte{0x81, 0x01, 0x81, 0x00}, 2},
		{[]byte{0x81, 0x01, 0x81, 0xFF, 0x00}, 2},
	}
	for _, c := range cases {
		var d v15.TargetReportDescriptor
		n, err := d.Decode(bytes.NewBuffer(append(append([]byte(nil), c.wire...), 0xAA)))
		if err != nil || n != len(c.wire) {
			t.Fatalf("% X: n=%d err=%v", c.wire, n, err)
		}
		if d.CF != c.cf || !d.SSR {
			t.Errorf("% X: %+v", c.wire, d)
		}
		// the CAT 021 bits (SAA, CL, ...) must not be read
		if reflect.ValueOf(d).FieldByName("SAA").IsValid() {
			t.Error("CAT 021 layout present")
		}
		if len(c.wire) == 3 && c.cf != 0 { // CF 0 needs no extension
			var b bytes.Buffer
			if _, err := d.Encode(&b); err != nil || !bytes.Equal(b.Bytes(), c.wire) {
				t.Errorf("encode % X: got % X err %v", c.wire, b.Bytes(), err)
			}
		}
		for i := 0; i < len(c.wire); i++ {
			if _, err := (&v15.TargetReportDescriptor{}).Decode(bytes.NewBuffer(c.wire[:i])); err == nil {
				t.Errorf("% X: %d-octet prefix decoded", c.wire, i)
			}
		}
	}
	// a reused struct is reset
	d := v15.TargetReportDescriptor{CF: 3, SIM: true, SSR: true}
	_, _ = d.Decode(bytes.NewBuffer([]byte{0x40}))
	if !d.MS || d.SSR || d.SIM || d.CF != 0 {
		t.Errorf("not reset: %+v", d)
	}
	if err := (&v15.TargetReportDescriptor{CF: 4}).Validate(); err == nil {
		t.Error("CF 4 valid")
	}
}

func TestCat020MeasuredHeight(t *testing.T) {
	for _, c := range []struct {
		wire []byte
		ft   float64
	}{
		{[]byte{0xFF, 0xF0}, -100},
		{[]byte{0x00, 0x10}, 100},
		{[]byte{0x80, 0x00}, -204800},
		{[]byte{0x7F, 0xFF}, 204793.75},
	} {
		var h v15.MeasuredHeight
		if n, err := h.Decode(bytes.NewBuffer(c.wire)); err != nil || n != 2 || h.Height != c.ft {
			t.Errorf("% X: %+v n=%d err=%v", c.wire, h, n, err)
		}
		var b bytes.Buffer
		if _, err := h.Encode(&b); err != nil || !bytes.Equal(b.Bytes(), c.wire) {
			t.Errorf("encode %v: % X err %v", c.ft, b.Bytes(), err)
		}
	}
	for i := 0; i < 2; i++ {
		if _, err := (&v15.MeasuredHeight{}).Decode(bytes.NewBuffer(make([]byte, i))); err == nil {
			t.Errorf("%d-octet prefix decoded", i)
		}
	}
	if _, err := (&v15.MeasuredHeight{Height: 204800}).Encode(&bytes.Buffer{}); err == nil {
		t.Error("out of range encoded")
	}
}

func TestCat020VFI(t *testing.T) {
	for _, c := range []struct{ wire, vfi byte }{{0x10, 16}, {0x0A, 10}, {0x00, 0}} {
		var v v15.VehicleFleetIdentification
		if n, err := v.Decode(bytes.NewBuffer([]byte{c.wire})); err != nil || n != 1 || v.VFI != c.vfi {
			t.Errorf("0x%02X: %+v n=%d err=%v", c.wire, v, n, err)
		}
		var b bytes.Buffer
		if _, err := (&v15.VehicleFleetIdentification{VFI: c.vfi}).Encode(&b); err != nil || !bytes.Equal(b.Bytes(), []byte{c.wire}) {
			t.Errorf("encode %d: % X err %v", c.vfi, b.Bytes(), err)
		}
	}
	if _, err := (&v15.VehicleFleetIdentification{}).Decode(&bytes.Buffer{}); err == nil {
		t.Error("empty buffer decoded")
	}
	if _, err := (&v15.VehicleFleetIdentification{VFI: 17}).Encode(&bytes.Buffer{}); err == nil {
		t.Error("VFI 17 encoded")
	}
}

// TestCat020WAMRecord decodes a record that carries the changed items, through the UAP.
func TestCat020WAMRecord(t *testing.T) {
	u, err := cat020.NewUAP(cat020.Version15)
	if err != nil {
		t.Fatal(err)
	}
	d := asterix.NewDecoder(asterix.WithPreloadedUAPs(u))
	rec, err := asterix.NewRecord(asterix.Cat020, u)
	if err != nil {
		t.Fatal(err)
	}
	items := map[string]asterix.DataItem{
		"I020/010": &common.DataSourceIdentifier{SAC: 1, SIC: 2},
		"I020/140": &common.TimeOfDay{Time: 10},
		"I020/020": &v15.TargetReportDescriptor{MS: true, CF: 1},
		"I020/110": &v15.MeasuredHeight{Height: -100},
		"I020/300": &v15.VehicleFleetIdentification{VFI: 16},
		"I020/500": &v15.PositionAccuracy{HasSDP: true, SigmaX: 80, SigmaY: 160, RhoRaw: -2},
	}
	for id, it := range items {
		if err := rec.SetDataItem(id, it); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	db, err := asterix.NewDataBlock(asterix.Cat020, u)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AddRecord(rec); err != nil {
		t.Fatal(err)
	}
	wire, err := db.Encode()
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.Decode(wire)
	if err != nil {
		t.Fatalf("decode % X: %v", wire, err)
	}
	r := got.Records()[0]
	trd, _ := r.GetDataItem("I020/020")
	h, _ := r.GetDataItem("I020/110")
	v, _ := r.GetDataItem("I020/300")
	pa, _ := r.GetDataItem("I020/500")
	if trd.(*v15.TargetReportDescriptor).CF != 1 || h.(*v15.MeasuredHeight).Height != -100 ||
		v.(*v15.VehicleFleetIdentification).VFI != 16 || pa.(*v15.PositionAccuracy).SigmaYMeters() != 40 {
		t.Errorf("decoded %v %v %v %v", trd, h, v, pa)
	}
}

func FuzzCat020Items(f *testing.F) {
	f.Add([]byte{0xE0, 0, 4, 0, 8, 0, 2, 0, 0x50, 0, 0xA0, 0xFF, 0xFE, 0, 0x14})
	f.Add([]byte{0x81, 0x01, 0x81, 0x00})
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, it := range []asterix.DataItem{&v15.PositionAccuracy{}, &v15.TargetReportDescriptor{}, &v15.MeasuredHeight{}, &v15.VehicleFleetIdentification{}} {
			if _, err := it.Decode(bytes.NewBuffer(data)); err == nil {
				_, _ = it.Encode(&bytes.Buffer{})
			}
		}
	})
}
