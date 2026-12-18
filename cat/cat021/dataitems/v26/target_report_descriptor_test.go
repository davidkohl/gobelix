package v26_test

import (
	"bytes"
	"testing"

	v26 "github.com/davidkohl/gobelix/cat/cat021/dataitems/v26"
)

// Byte vectors built by hand from EUROCONTROL-SPEC-0149-12 ed. 2.6, 5.2.6:
// octet 1 ATP(8-6) ARC(5-4) RC(3) RAB(2) FX; ext 1 DCR GBS SIM TST SAA CL(3-2)
// FX; ext 2 0 LLC IPC NOGO CPR LDPJ RCF FX; ext 3 TBC (EP bit 8, VAL bits 7-2)
// FX; ext 4 MBC (EP bit 8, VAL bits 7-2) FX.
func TestTargetReportDescriptorVectors(t *testing.T) {
	tests := []struct {
		name string
		raw  []byte
		want v26.TargetReportDescriptor
	}{
		{"1 octet", []byte{0x6C}, v26.TargetReportDescriptor{ATP: 3, ARC: 1, RC: true}},
		{"2 octets", []byte{0x01, 0x0A}, v26.TargetReportDescriptor{SAA: true, CL: 1}},
		{"3 octets", []byte{0x01, 0x01, 0x40}, v26.TargetReportDescriptor{LLC: true}},
		{"4 octets TBC 21", []byte{0x01, 0x01, 0x01, 0xAA}, v26.TargetReportDescriptor{TBCEP: true, TBC: 21}},
		{"4 octets TBC populated, value 0", []byte{0x01, 0x01, 0x01, 0x80}, v26.TargetReportDescriptor{TBCEP: true}},
		{"5 octets TBC 5, MBC 63", []byte{0x01, 0x01, 0x01, 0x8B, 0xFE},
			v26.TargetReportDescriptor{TBCEP: true, TBC: 5, MBCEP: true, MBC: 63}},
		{"5 octets TBC empty, MBC 1", []byte{0x01, 0x01, 0x01, 0x01, 0x82},
			v26.TargetReportDescriptor{MBCEP: true, MBC: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got v26.TargetReportDescriptor
			if _, err := got.Decode(bytes.NewBuffer(tt.raw)); err != nil {
				t.Fatal(err)
			}
			if got.ATP != tt.want.ATP || got.ARC != tt.want.ARC || got.RC != tt.want.RC ||
				got.SAA != tt.want.SAA || got.CL != tt.want.CL || got.LLC != tt.want.LLC ||
				got.TBCEP != tt.want.TBCEP || got.TBC != tt.want.TBC ||
				got.MBCEP != tt.want.MBCEP || got.MBC != tt.want.MBC {
				t.Fatalf("decoded %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestTargetReportDescriptorOctetCounts(t *testing.T) {
	tests := []struct {
		name string
		raw  []byte
		n    int
	}{
		{"1", []byte{0x6C}, 1},
		{"2", []byte{0x01, 0x08}, 2},
		{"3", []byte{0x01, 0x01, 0x40}, 3},
		{"4", []byte{0x01, 0x01, 0x01, 0xAA}, 4},
		{"5", []byte{0x01, 0x01, 0x01, 0x81, 0xFC}, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// A trailing octet must stay unread.
			buf := bytes.NewBuffer(append(append([]byte{}, tt.raw...), 0xEE))
			var d v26.TargetReportDescriptor
			n, err := d.Decode(buf)
			if err != nil || n != tt.n || buf.Len() != 1 {
				t.Fatalf("n=%d err=%v left=%d, want %d octets", n, err, buf.Len(), tt.n)
			}
			var out bytes.Buffer
			if _, err := d.Encode(&out); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out.Bytes(), tt.raw) {
				t.Fatalf("re-encoded % X, want % X", out.Bytes(), tt.raw)
			}
		})
	}
}

// A third extension is TBC, not TYP/STYP/ARA/SPI: 0xFE would have been
// TYP=3 STYP=7 ARA SPI in the old layout.
func TestTargetReportDescriptorThirdExtensionIsTBC(t *testing.T) {
	var d v26.TargetReportDescriptor
	if _, err := d.Decode(bytes.NewBuffer([]byte{0x01, 0x01, 0x01, 0xFE})); err != nil {
		t.Fatal(err)
	}
	if !d.TBCEP || d.TBC != 63 {
		t.Fatalf("got %+v, want TBC 63", d)
	}
}

func TestTargetReportDescriptorEncodeVectors(t *testing.T) {
	tests := []struct {
		name string
		in   v26.TargetReportDescriptor
		want []byte
	}{
		{"TBC only", v26.TargetReportDescriptor{TBCEP: true, TBC: 21}, []byte{0x01, 0x01, 0x01, 0xAA}},
		{"MBC only, TBC octet empty", v26.TargetReportDescriptor{MBCEP: true, MBC: 1}, []byte{0x01, 0x01, 0x01, 0x01, 0x82}},
		{"CL and RCF", v26.TargetReportDescriptor{CL: 2, RCF: true}, []byte{0x01, 0x05, 0x02}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if _, err := tt.in.Encode(&out); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out.Bytes(), tt.want) {
				t.Fatalf("got % X, want % X", out.Bytes(), tt.want)
			}
		})
	}
}

func TestTargetReportDescriptorStrictEncode(t *testing.T) {
	for name, in := range map[string]v26.TargetReportDescriptor{
		"TBC > 63":       {TBCEP: true, TBC: 64},
		"MBC > 63":       {MBCEP: true, MBC: 64},
		"TBC without EP": {TBC: 3},
		"MBC without EP": {MBC: 3},
		"ATP > 7":        {ATP: 8},
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if _, err := in.Encode(&out); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestTargetReportDescriptorLenientDecode(t *testing.T) {
	// VAL with EP=0 is ignored; stray FX after the fourth octet is consumed.
	buf := bytes.NewBuffer([]byte{0x01, 0x01, 0x01, 0x7F, 0x03, 0x00, 0xEE})
	var d v26.TargetReportDescriptor
	n, err := d.Decode(buf)
	if err != nil || n != 6 || buf.Len() != 1 {
		t.Fatalf("n=%d err=%v left=%d", n, err, buf.Len())
	}
	if d.TBCEP || d.TBC != 0 || d.MBCEP || d.MBC != 0 {
		t.Fatalf("got %+v", d)
	}
}

func TestTargetReportDescriptorTruncated(t *testing.T) {
	for _, raw := range [][]byte{
		{0x01, 0x01, 0x01},
		{0x01, 0x01, 0x01, 0x81},
		{0x01, 0x01, 0x01, 0x01, 0x01},
	} {
		var d v26.TargetReportDescriptor
		if _, err := d.Decode(bytes.NewBuffer(raw)); err == nil {
			t.Errorf("% X: want error for a truncated item", raw)
		}
	}
}

func TestTargetReportDescriptorDecodeResets(t *testing.T) {
	var d v26.TargetReportDescriptor
	if _, err := d.Decode(bytes.NewBuffer([]byte{0x01, 0x01, 0x01, 0x01, 0x82})); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Decode(bytes.NewBuffer([]byte{0x00})); err != nil {
		t.Fatal(err)
	}
	if d.MBCEP || d.MBC != 0 {
		t.Fatalf("stale MBC after a 1-octet decode: %+v", d)
	}
	var out bytes.Buffer
	if n, err := d.Encode(&out); err != nil || n != 1 {
		t.Fatalf("re-encode: n=%d err=%v", n, err)
	}
}
