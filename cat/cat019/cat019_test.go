package cat019_test

import (
	"bytes"
	"math"
	"reflect"
	"testing"

	"github.com/davidkohl/gobelix/asterix"
	"github.com/davidkohl/gobelix/cat/cat019"
	v13 "github.com/davidkohl/gobelix/cat/cat019/dataitems/v13"
)

func newUAP(t testing.TB) asterix.UAP {
	u, err := cat019.NewUAP(cat019.Version13)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func newDecoder(t testing.TB) *asterix.Decoder {
	return asterix.NewDecoder(asterix.WithPreloadedUAPs(newUAP(t)))
}

func TestCat019Version(t *testing.T) {
	if cat019.LatestVersion() != "1.3" || !reflect.DeepEqual(cat019.AvailableVersions(), []string{"1.3"}) {
		t.Errorf("versions %v %s", cat019.AvailableVersions(), cat019.LatestVersion())
	}
	if _, err := cat019.NewUAP("9.9"); err == nil {
		t.Error("expected error for unsupported version")
	}
	u := newUAP(t)
	if u.Category() != asterix.Cat019 || u.Version() != "1.3" {
		t.Errorf("uap %v %s", u.Category(), u.Version())
	}
	if _, err := u.CreateDataItem("I019/999"); err == nil {
		t.Error("expected error for unknown item")
	}
}

func encodeRecord(t *testing.T, u asterix.UAP, items ...asterix.DataItem) []byte {
	t.Helper()
	rec, err := asterix.NewRecord(asterix.Cat019, u)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[reflect.Type]string{
		reflect.TypeOf(&v13.DataSourceIdentifier{}):       "I019/010",
		reflect.TypeOf(&v13.MessageType{}):                "I019/000",
		reflect.TypeOf(&v13.TimeOfDay{}):                  "I019/140",
		reflect.TypeOf(&v13.SystemStatus{}):               "I019/550",
		reflect.TypeOf(&v13.TrackingProcessorStatus{}):    "I019/551",
		reflect.TypeOf(&v13.RemoteSensorStatus{}):         "I019/552",
		reflect.TypeOf(&v13.ReferenceTransponderStatus{}): "I019/553",
		reflect.TypeOf(&v13.ReferencePosition{}):          "I019/600",
		reflect.TypeOf(&v13.ReferenceHeight{}):            "I019/610",
		reflect.TypeOf(&v13.Undulation{}):                 "I019/620",
	}
	for _, it := range items {
		if err := rec.SetDataItem(ids[reflect.TypeOf(it)], it); err != nil {
			t.Fatal(err)
		}
	}
	db, err := asterix.NewDataBlock(asterix.Cat019, u)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AddRecord(rec); err != nil {
		t.Fatal(err)
	}
	out, err := db.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCat019RoundTrip(t *testing.T) {
	u := newUAP(t)
	d := newDecoder(t)
	src := &v13.DataSourceIdentifier{SAC: 25, SIC: 7}
	tod := &v13.TimeOfDay{Time: 43200.5}
	status := &v13.SystemStatus{NOGO: 1, OVL: true, TTF: true}
	tp := &v13.TrackingProcessorStatus{TP: [4]v13.TPStatus{{Exec: true, Good: true}, {Exec: false, Good: true}}}
	rs := &v13.RemoteSensorStatus{Entries: []v13.RemoteSensorEntry{
		{ID: 1, Rx1090: true, Tx1030: true, Good: true, Online: true},
		{ID: 2, Rx1090: true, Tx1090: true},
	}}
	rt := &v13.ReferenceTransponderStatus{Status: []uint8{3, 2, 1, 0}}
	pos := &v13.ReferencePosition{Latitude: 50.0, Longitude: 9.65}
	h := &v13.ReferenceHeight{Meters: -12.25}
	und := &v13.Undulation{Meters: -3}

	cases := []struct {
		name  string
		typ   uint8
		items []asterix.DataItem
		ids   []string
	}{
		{"type 1 start of update cycle", 1,
			[]asterix.DataItem{src, tod, status, tp, rs, rt, pos, h, und},
			[]string{"I019/550", "I019/551", "I019/552", "I019/553", "I019/600", "I019/610", "I019/620"}},
		{"type 2 periodic", 2,
			[]asterix.DataItem{src, tod, status, tp, rs, rt, pos, h, und},
			[]string{"I019/550", "I019/551", "I019/552", "I019/553", "I019/600", "I019/610", "I019/620"}},
		{"type 3 event", 3,
			[]asterix.DataItem{src, tod, status, tp, rs, rt},
			[]string{"I019/550", "I019/551", "I019/552", "I019/553"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			items := append([]asterix.DataItem{&v13.MessageType{Type: c.typ}}, c.items...)
			wire := encodeRecord(t, u, items...)
			db, err := d.Decode(wire)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			rec := db.Records()[0]
			mt, _ := rec.GetDataItem("I019/000")
			if mt.(*v13.MessageType).Type != c.typ {
				t.Errorf("type %v", mt)
			}
			if it, ok := rec.GetDataItem("I019/010"); !ok || *it.(*v13.DataSourceIdentifier) != *src {
				t.Errorf("I019/010 %v", it)
			}
			if it, ok := rec.GetDataItem("I019/140"); !ok || it.(*v13.TimeOfDay).Time != 43200.5 {
				t.Errorf("I019/140 %v", it)
			}
			for _, id := range c.ids {
				if !rec.HasDataItem(id) {
					t.Errorf("%s missing", id)
				}
			}
			if c.typ == 3 && (rec.HasDataItem("I019/600") || rec.HasDataItem("I019/610") || rec.HasDataItem("I019/620")) {
				t.Error("type 3 must not carry the reference point items")
			}
			if got, _ := rec.GetDataItem("I019/550"); !reflect.DeepEqual(got, status) {
				t.Errorf("I019/550 %+v", got)
			}
			if got, _ := rec.GetDataItem("I019/551"); !reflect.DeepEqual(got, tp) {
				t.Errorf("I019/551 %+v", got)
			}
			if got, _ := rec.GetDataItem("I019/552"); !reflect.DeepEqual(got, rs) {
				t.Errorf("I019/552 %+v", got)
			}
			if got, _ := rec.GetDataItem("I019/553"); !reflect.DeepEqual(got, rt) {
				t.Errorf("I019/553 %+v", got)
			}
			if c.typ != 3 {
				p, _ := rec.GetDataItem("I019/600")
				lsb := 180.0 / (1 << 30)
				if math.Abs(p.(*v13.ReferencePosition).Latitude-50.0) > lsb || math.Abs(p.(*v13.ReferencePosition).Longitude-9.65) > lsb {
					t.Errorf("I019/600 %+v", p)
				}
				hh, _ := rec.GetDataItem("I019/610")
				if hh.(*v13.ReferenceHeight).Meters != -12.25 {
					t.Errorf("I019/610 %+v", hh)
				}
				uu, _ := rec.GetDataItem("I019/620")
				if uu.(*v13.Undulation).Meters != -3 {
					t.Errorf("I019/620 %+v", uu)
				}
			}
			out, err := db.Encode()
			if err != nil || !bytes.Equal(out, wire) {
				t.Errorf("re-encode: err %v\n got % X\nwant % X", err, out, wire)
			}
		})
	}
}

func TestCat019Status(t *testing.T) {
	cases := []struct {
		b    byte
		want v13.SystemStatus
	}{
		{0x00, v13.SystemStatus{}},
		{0x40, v13.SystemStatus{NOGO: 1}},
		{0x80, v13.SystemStatus{NOGO: 2}},
		{0xC0, v13.SystemStatus{NOGO: 3}},
		{0x20, v13.SystemStatus{OVL: true}},
		{0x10, v13.SystemStatus{TSV: true}},
		{0x08, v13.SystemStatus{TTF: true}},
	}
	for _, c := range cases {
		var s v13.SystemStatus
		if n, err := s.Decode(bytes.NewBuffer([]byte{c.b})); err != nil || n != 1 || s != c.want {
			t.Errorf("0x%02X: %+v, %d, %v; want %+v", c.b, s, n, err, c.want)
		}
		var buf bytes.Buffer
		if _, err := c.want.Encode(&buf); err != nil || buf.Bytes()[0] != c.b {
			t.Errorf("encode %+v: % X, %v", c.want, buf.Bytes(), err)
		}
	}
	// Spare bits are ignored on decode.
	var s v13.SystemStatus
	if _, err := s.Decode(bytes.NewBuffer([]byte{0x07})); err != nil || s != (v13.SystemStatus{}) {
		t.Errorf("spare bits: %+v, %v", s, err)
	}
}

func TestCat019ItemsKnownBytes(t *testing.T) {
	cases := []struct {
		name string
		wire []byte
		want asterix.DataItem
		newF func() asterix.DataItem
	}{
		{"I019/000", []byte{0x02}, &v13.MessageType{Type: 2}, func() asterix.DataItem { return &v13.MessageType{} }},
		{"I019/010", []byte{0x19, 0x07}, &v13.DataSourceIdentifier{SAC: 25, SIC: 7}, func() asterix.DataItem { return &v13.DataSourceIdentifier{} }},
		{"I019/140", []byte{0x00, 0x00, 0x80}, &v13.TimeOfDay{Time: 1}, func() asterix.DataItem { return &v13.TimeOfDay{} }},
		{"I019/551", []byte{0xB4}, &v13.TrackingProcessorStatus{TP: [4]v13.TPStatus{{Exec: true, Good: false}, {Exec: true, Good: true}, {Exec: false, Good: true}, {Exec: false, Good: false}}}, func() asterix.DataItem { return &v13.TrackingProcessorStatus{} }},
		{"I019/552", []byte{0x01, 0x05, 0x7C}, &v13.RemoteSensorStatus{Entries: []v13.RemoteSensorEntry{{ID: 5, Rx1090: true, Tx1030: true, Tx1090: true, Good: true, Online: true}}}, func() asterix.DataItem { return &v13.RemoteSensorStatus{} }},
		{"I019/553 one", []byte{0xCC}, &v13.ReferenceTransponderStatus{Status: []uint8{3, 3}}, func() asterix.DataItem { return &v13.ReferenceTransponderStatus{} }},
		{"I019/553 two", []byte{0x81, 0x4C}, &v13.ReferenceTransponderStatus{Status: []uint8{2, 0, 1, 3}}, func() asterix.DataItem { return &v13.ReferenceTransponderStatus{} }},
		{"I019/610", []byte{0xFF, 0xCF}, &v13.ReferenceHeight{Meters: -12.25}, func() asterix.DataItem { return &v13.ReferenceHeight{} }},
		{"I019/620", []byte{0xFD}, &v13.Undulation{Meters: -3}, func() asterix.DataItem { return &v13.Undulation{} }},
		{"RE019", []byte{0x03, 0xAA, 0xBB}, &v13.ReservedExpansion{Data: []byte{3, 0xAA, 0xBB}}, func() asterix.DataItem { return &v13.ReservedExpansion{} }},
		{"SP019", []byte{0x02, 0xAA}, &v13.SpecialPurpose{Data: []byte{2, 0xAA}}, func() asterix.DataItem { return &v13.SpecialPurpose{} }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := c.newF()
			n, err := got.Decode(bytes.NewBuffer(append([]byte(nil), c.wire...)))
			if err != nil || n != len(c.wire) || !reflect.DeepEqual(got, c.want) {
				t.Fatalf("decode: %+v n=%d err=%v; want %+v", got, n, err, c.want)
			}
			var buf bytes.Buffer
			if n, err := c.want.Encode(&buf); err != nil || n != len(c.wire) || !bytes.Equal(buf.Bytes(), c.wire) {
				t.Fatalf("encode: % X n=%d err=%v; want % X", buf.Bytes(), n, err, c.wire)
			}
			// Every strict prefix fails and a failed or successful decode resets a dirty struct.
			for i := 0; i < len(c.wire); i++ {
				if _, err := c.newF().Decode(bytes.NewBuffer(append([]byte(nil), c.wire[:i]...))); err == nil {
					t.Errorf("%d-octet prefix decoded", i)
				}
			}
			dirty := c.newF()
			_, _ = dirty.Decode(bytes.NewBuffer(append([]byte(nil), c.wire...)))
			_, _ = dirty.Decode(bytes.NewBuffer(append([]byte(nil), c.wire...)))
			if !reflect.DeepEqual(dirty, c.want) {
				t.Errorf("second decode into used struct: %+v", dirty)
			}
		})
	}
}

func TestCat019ReferencePosition(t *testing.T) {
	var p v13.ReferencePosition
	if _, err := p.Decode(bytes.NewBuffer([]byte{0x11, 0xC7, 0x1C, 0x72, 0x00, 0x00, 0x00, 0x00})); err != nil {
		t.Fatal(err)
	}
	lsb := 180.0 / (1 << 30)
	if math.Abs(p.Latitude-50.0) > lsb || p.Longitude != 0 {
		t.Errorf("%+v", p)
	}
	for _, bad := range []v13.ReferencePosition{{Latitude: 91}, {Longitude: -181}, {Latitude: math.NaN()}} {
		if _, err := bad.Encode(&bytes.Buffer{}); err == nil {
			t.Errorf("%+v encoded", bad)
		}
	}
	neg := v13.ReferencePosition{Latitude: -33.9, Longitude: -151.2}
	var buf bytes.Buffer
	if _, err := neg.Encode(&buf); err != nil {
		t.Fatal(err)
	}
	var back v13.ReferencePosition
	_, _ = back.Decode(&buf)
	if math.Abs(back.Latitude-neg.Latitude) > lsb || math.Abs(back.Longitude-neg.Longitude) > lsb {
		t.Errorf("%+v", back)
	}
}

func TestCat019Validation(t *testing.T) {
	bad := []asterix.DataItem{
		&v13.SystemStatus{NOGO: 4},
		&v13.RemoteSensorStatus{},
		&v13.ReferenceTransponderStatus{},
		&v13.ReferenceTransponderStatus{Status: []uint8{4}},
		&v13.ReferenceHeight{Meters: 8192},
		&v13.Undulation{Meters: 128},
		&v13.TimeOfDay{Time: -1},
	}
	for _, it := range bad {
		if _, err := it.Encode(&bytes.Buffer{}); err == nil {
			t.Errorf("%T %+v encoded", it, it)
		}
	}
	var rs v13.RemoteSensorStatus
	if _, err := rs.Decode(bytes.NewBuffer([]byte{0x00})); err == nil {
		t.Error("REP 0 decoded")
	}
}

func TestCat019MalformedRecordsFail(t *testing.T) {
	d := newDecoder(t)
	wire := []byte{0, 0, 0x19, 0x07, 0x02, 0x00, 0x00, 0x80, 0x20, 0xB4, 0x01, 0x05, 0x7C, 0xCC}
	body := func(r []byte) []byte { return append([]byte{19, 0, byte(len(r) + 3)}, r...) }
	// FSPEC 0xFE: FRN 1 to 7, no extension.
	full := append([]byte{0xFE}, wire[2:]...)
	if _, err := d.Decode(body(full)); err != nil {
		t.Fatalf("valid record: %v", err)
	}
	for i := 1; i < len(full); i++ {
		if _, err := d.Decode(body(full[:i])); err == nil {
			t.Errorf("truncated record of %d octets decoded", i)
		}
	}
	// Spare FRN 11 and FRN 12 set.
	if _, err := d.Decode(body([]byte{0x01, 0x10})); err == nil {
		t.Error("spare FRN 11 decoded")
	}
	if _, err := d.Decode(body([]byte{0x01, 0x08})); err == nil {
		t.Error("spare FRN 12 decoded")
	}
}

func FuzzCat019Decode(f *testing.F) {
	d := newDecoder(f)
	f.Add([]byte{19, 0, 16, 0xFE, 0x19, 0x07, 0x02, 0x00, 0x00, 0x80, 0x20, 0xB4, 0x01, 0x05, 0x7C, 0xCC})
	f.Fuzz(func(t *testing.T, data []byte) {
		db, err := d.Decode(data)
		if err != nil {
			return
		}
		_, _ = db.Encode()
	})
}
