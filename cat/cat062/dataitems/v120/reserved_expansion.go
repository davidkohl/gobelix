// cat062/dataitems/v120/reserved_expansion.go
package v120

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/davidkohl/gobelix/asterix"
)

// ReservedExpansion implements "RE062", the reserved expansion field, as
// specified in EUROCONTROL-SPEC-0149-9A, CAT062 Appendix A: Reserved
// Expansion Field, edition 1.4 (June 2025). The appendix is versioned apart
// from the core specification; the CAT062 editions 1.17 and 1.20 refer to it
// only as a "separate document", so the same layout is used for both (the
// v117 package aliases these types).
//
// Framing (§2.1, §2.2): LEN (counts itself), the items indicator
//
//	bit 8 CST, 7 CSN, 6 TVS, 5 STS, 4 V3, 3 MOI, 2 MTI, 1 GEN62
//
// and then the indicated items in that order. CST (§2.3), CSN (§2.4), TVS
// (§2.5) and STS (§2.6) are decoded into fields. V3 (§2.7), MOI (§2.8), MTI
// (§2.9) and GEN62 (§2.10) are not decoded: they come after STS, so their
// octets run to the end of the REF and are kept as sent in Undecoded, with
// their indicator bits in UndecodedItems.
//
// Decode always fills Data with the whole item (LEN octet included). When
// the content does not follow the appendix (for example a REF of another
// edition or a producer-specific layout), Decode does not fail: LEN frames
// the item, so the record stays aligned. The structured fields stay empty
// and ContentError says why; Data still holds the octets.
//
// Encode builds the item from the structured fields when any of them is set,
// and otherwise writes Data (a pre-framed payload, LEN octet included; an
// empty Data encodes as LEN = 1).
type ReservedExpansion struct {
	// CST: contributing sensors with local track numbers (§2.3).
	// nil = absent; when present it has 1 to 255 entries.
	CST []ContributingSensorTrack
	// CSN: contributing sensors without local track numbers (§2.4).
	// nil = absent; when present it has 1 to 255 entries.
	CSN []ContributingSensor
	// TVS: calculated track velocity relative to the system reference
	// point (§2.5). nil = absent.
	TVS *TrackVelocitySRP
	// STS: supplementary track status (§2.6). nil = absent.
	STS *SupplementaryTrackStatus

	// UndecodedItems holds the indicator bits of the items that are not
	// decoded (V3 = 0x08, MOI = 0x04, MTI = 0x02, GEN62 = 0x01).
	UndecodedItems uint8
	// Undecoded holds the octets of those items, as sent.
	Undecoded []byte

	// Data holds the whole item as sent or to be sent: the LEN octet,
	// which counts itself, and the LEN-1 octets that follow it.
	Data []byte

	// ContentError is set by Decode when the content after LEN could not be
	// decoded per Appendix A ed 1.4; nil otherwise.
	ContentError error
}

// Items indicator bits (§2.2).
const (
	REFItemCST   uint8 = 0x80
	REFItemCSN   uint8 = 0x40
	REFItemTVS   uint8 = 0x20
	REFItemSTS   uint8 = 0x10
	REFItemV3    uint8 = 0x08
	REFItemMOI   uint8 = 0x04
	REFItemMTI   uint8 = 0x02
	REFItemGEN62 uint8 = 0x01

	refUndecodedMask = REFItemV3 | REFItemMOI | REFItemMTI | REFItemGEN62
)

// Contributing sensor detection types, TYP of CST and CSN (§2.3, §2.4).
// 10 to 15 are reserved for future use.
const (
	CSTypeNoDetection      uint8 = 0
	CSTypeSinglePSR        uint8 = 1
	CSTypeSingleSSR        uint8 = 2
	CSTypeSSRPSR           uint8 = 3
	CSTypeModeSAllCall     uint8 = 4
	CSTypeModeSRollCall    uint8 = 5
	CSTypeModeSAllCallPSR  uint8 = 6
	CSTypeModeSRollCallPSR uint8 = 7
	CSTypeADSB             uint8 = 8
	CSTypeWAM              uint8 = 9
)

// ContributingSensorTrack is one five-octet entry of I062/REF/CST:
// SAC, SIC, four spare bits and TYP, and the local track number.
type ContributingSensorTrack struct {
	SAC              uint8
	SIC              uint8
	TYP              uint8 // bits 20/17, 0 to 15 (see CSType*)
	LocalTrackNumber uint16
}

// ContributingSensor is one three-octet entry of I062/REF/CSN:
// SAC, SIC, four spare bits and TYP.
type ContributingSensor struct {
	SAC uint8
	SIC uint8
	TYP uint8 // bits 4/1, 0 to 15 (see CSType*)
}

// TrackVelocitySRP is I062/REF/TVS: the calculated track velocity in
// Cartesian co-ordinates relative to the system reference point, two's
// complement, LSB 0.25 m/s, -8192 to 8191.75 m/s. The y-axis points to
// geographical north at the system reference point.
type TrackVelocitySRP struct {
	Vx float64 // m/s
	Vy float64 // m/s
}

// SupplementaryTrackStatus is I062/REF/STS (§2.6): a primary octet and up
// to two extensions defined in ed 1.4. Each element after FDR has an
// "element populated" bit; a nil field is an element not populated.
type SupplementaryTrackStatus struct {
	// Primary octet.
	FDR            bool   // bit 8: flight plan data retained from a no longer active FDPS
	LNAVNotEngaged *bool  // bits 7/6 LNAV: true = LNAV mode not engaged, false = engaged
	ATP            *uint8 // bits 5/2 ATP: 0 ICAO, 1 non-ICAO, 2 surface vehicle, 3 anonymous, 4 fixed ADS-B beacon, 5-7 reserved

	// First extension.
	DAD *bool  // bits 8/7: true = service wide duplicate address present
	DUP *uint8 // bits 6/4: 0 resolved, 1 partly resolved, 2 not resolved, 3 reserved
	CSX *bool  // bits 3/2: true = extended coasting

	// Second extension.
	TLI *bool // bits 8/7: true = below transition level, false = at or above
	TAI *bool // bits 6/5: true = at or below transition altitude, false = above

	// Extensions holds the octets after the second extension, as sent. They
	// are not defined in ed 1.4; each but the last has FX set.
	Extensions []byte
}

func (r *ReservedExpansion) structured() bool {
	return r.CST != nil || r.CSN != nil || r.TVS != nil || r.STS != nil ||
		r.UndecodedItems != 0 || len(r.Undecoded) > 0
}

// Decode reads LEN and the LEN-1 octets after it, then the content.
func (r *ReservedExpansion) Decode(buf *bytes.Buffer) (int, error) {
	l, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading reserved expansion length", asterix.ErrBufferTooShort)
	}
	if l == 0 {
		return 1, fmt.Errorf("%w: reserved expansion LEN is 0 (it counts itself)", asterix.ErrInvalidLength)
	}
	if buf.Len() < int(l)-1 {
		return 1, fmt.Errorf("%w: reserved expansion LEN %d needs %d octets, have %d", asterix.ErrBufferTooShort, l, int(l)-1, buf.Len())
	}
	*r = ReservedExpansion{Data: make([]byte, l)}
	r.Data[0] = l
	copy(r.Data[1:], buf.Next(int(l)-1))

	var c ReservedExpansion
	if err := c.decodeContent(r.Data[1:]); err != nil {
		r.ContentError = err
		return int(l), nil
	}
	c.Data = r.Data
	*r = c
	return int(l), nil
}

// errREF marks a REF whose content does not follow Appendix A ed 1.4.
var errREF = errors.New("RE062 content")

func (r *ReservedExpansion) decodeContent(p []byte) error {
	if len(p) == 0 {
		return fmt.Errorf("%w: no items indicator", errREF)
	}
	ind := p[0]
	p = p[1:]
	if ind&REFItemCST != 0 {
		if len(p) < 1 {
			return fmt.Errorf("%w: CST repetition factor missing", errREF)
		}
		n := int(p[0])
		if n == 0 {
			return fmt.Errorf("%w: CST REP is 0", errREF)
		}
		if len(p) < 1+5*n {
			return fmt.Errorf("%w: CST REP %d needs %d octets, have %d", errREF, n, 5*n, len(p)-1)
		}
		r.CST = make([]ContributingSensorTrack, n)
		for i := range r.CST {
			e := p[1+5*i:]
			r.CST[i] = ContributingSensorTrack{SAC: e[0], SIC: e[1], TYP: e[2] & 0x0F,
				LocalTrackNumber: uint16(e[3])<<8 | uint16(e[4])}
		}
		p = p[1+5*n:]
	}
	if ind&REFItemCSN != 0 {
		if len(p) < 1 {
			return fmt.Errorf("%w: CSN repetition factor missing", errREF)
		}
		n := int(p[0])
		if n == 0 {
			return fmt.Errorf("%w: CSN REP is 0", errREF)
		}
		if len(p) < 1+3*n {
			return fmt.Errorf("%w: CSN REP %d needs %d octets, have %d", errREF, n, 3*n, len(p)-1)
		}
		r.CSN = make([]ContributingSensor, n)
		for i := range r.CSN {
			e := p[1+3*i:]
			r.CSN[i] = ContributingSensor{SAC: e[0], SIC: e[1], TYP: e[2] & 0x0F}
		}
		p = p[1+3*n:]
	}
	if ind&REFItemTVS != 0 {
		if len(p) < 4 {
			return fmt.Errorf("%w: TVS needs 4 octets, have %d", errREF, len(p))
		}
		r.TVS = &TrackVelocitySRP{
			Vx: float64(int16(uint16(p[0])<<8|uint16(p[1]))) * 0.25,
			Vy: float64(int16(uint16(p[2])<<8|uint16(p[3]))) * 0.25,
		}
		p = p[4:]
	}
	if ind&REFItemSTS != 0 {
		s, n, err := decodeSTS(p)
		if err != nil {
			return err
		}
		r.STS = s
		p = p[n:]
	}
	r.UndecodedItems = ind & refUndecodedMask
	if r.UndecodedItems != 0 {
		r.Undecoded = bytes.Clone(p)
	} else if len(p) > 0 {
		return fmt.Errorf("%w: %d octets after the indicated items", errREF, len(p))
	}
	return nil
}

func decodeSTS(p []byte) (*SupplementaryTrackStatus, int, error) {
	s := &SupplementaryTrackStatus{}
	i := 0
	for {
		if i >= len(p) {
			return nil, 0, fmt.Errorf("%w: STS octet %d missing (FX set)", errREF, i+1)
		}
		b := p[i]
		switch i {
		case 0:
			s.FDR = b&0x80 != 0
			if b&0x40 != 0 {
				v := b&0x20 != 0
				s.LNAVNotEngaged = &v
			}
			if b&0x10 != 0 {
				v := (b >> 1) & 0x07
				s.ATP = &v
			}
		case 1:
			if b&0x80 != 0 {
				v := b&0x40 != 0
				s.DAD = &v
			}
			if b&0x20 != 0 {
				v := (b >> 3) & 0x03
				s.DUP = &v
			}
			if b&0x04 != 0 {
				v := b&0x02 != 0
				s.CSX = &v
			}
		case 2:
			if b&0x80 != 0 {
				v := b&0x40 != 0
				s.TLI = &v
			}
			if b&0x20 != 0 {
				v := b&0x10 != 0
				s.TAI = &v
			}
		default:
			s.Extensions = append(s.Extensions, b)
		}
		i++
		if b&0x01 == 0 {
			return s, i, nil
		}
	}
}

func (s *SupplementaryTrackStatus) encode() []byte {
	var o [3]byte
	if s.FDR {
		o[0] |= 0x80
	}
	if s.LNAVNotEngaged != nil {
		o[0] |= 0x40
		if *s.LNAVNotEngaged {
			o[0] |= 0x20
		}
	}
	if s.ATP != nil {
		o[0] |= 0x10 | (*s.ATP&0x07)<<1
	}
	if s.DAD != nil {
		o[1] |= 0x80
		if *s.DAD {
			o[1] |= 0x40
		}
	}
	if s.DUP != nil {
		o[1] |= 0x20 | (*s.DUP&0x03)<<3
	}
	if s.CSX != nil {
		o[1] |= 0x04
		if *s.CSX {
			o[1] |= 0x02
		}
	}
	if s.TLI != nil {
		o[2] |= 0x80
		if *s.TLI {
			o[2] |= 0x40
		}
	}
	if s.TAI != nil {
		o[2] |= 0x20
		if *s.TAI {
			o[2] |= 0x10
		}
	}
	n := 1
	if s.TLI != nil || s.TAI != nil || len(s.Extensions) > 0 {
		n = 3
	} else if s.DAD != nil || s.DUP != nil || s.CSX != nil {
		n = 2
	}
	out := make([]byte, 0, n+len(s.Extensions))
	for i := 0; i < n; i++ {
		b := o[i]
		if i < n-1 || len(s.Extensions) > 0 {
			b |= 0x01
		}
		out = append(out, b)
	}
	return append(out, s.Extensions...)
}

func (s *SupplementaryTrackStatus) validate() error {
	if s.ATP != nil && *s.ATP > 7 {
		return fmt.Errorf("%w: STS ATP %d > 7", asterix.ErrInvalidField, *s.ATP)
	}
	if s.DUP != nil && *s.DUP > 3 {
		return fmt.Errorf("%w: STS DUP %d > 3", asterix.ErrInvalidField, *s.DUP)
	}
	for i, b := range s.Extensions {
		last := i == len(s.Extensions)-1
		if (b&0x01 != 0) == last {
			return fmt.Errorf("%w: STS extension octet %d has FX=%d", asterix.ErrInvalidField, i+3, b&0x01)
		}
	}
	return nil
}

// tvsRaw converts m/s to the LSB 0.25 m/s count, rounded to the nearest
// LSB and saturated at the 16-bit two's complement range.
func tvsRaw(v float64) uint16 {
	r := math.Round(v / 0.25)
	switch {
	case math.IsNaN(r):
		return 0
	case r > math.MaxInt16:
		r = math.MaxInt16
	case r < math.MinInt16:
		r = math.MinInt16
	}
	return uint16(int16(r))
}

// Encode writes the item: built from the structured fields when any is set,
// otherwise Data. An empty Data encodes as LEN = 1.
func (r *ReservedExpansion) Encode(buf *bytes.Buffer) (int, error) {
	if err := r.Validate(); err != nil {
		return 0, err
	}
	if !r.structured() {
		if len(r.Data) == 0 {
			return buf.Write([]byte{1})
		}
		return buf.Write(r.Data)
	}
	b, err := r.build()
	if err != nil {
		return 0, err
	}
	if r.dataMatchesFields(b) {
		return buf.Write(r.Data)
	}
	return buf.Write(b)
}

// dataMatchesFields reports whether Data is a well-framed item that decodes
// to the same fields as the current ones (built is their canonical
// encoding). Then the fields are unchanged since Decode and Data is written
// as received, which keeps the spare bits and the VAL bits whose EP bit is
// 0 that the canonical rebuild would clear.
func (r *ReservedExpansion) dataMatchesFields(built []byte) bool {
	if len(r.Data) < 2 || int(r.Data[0]) != len(r.Data) {
		return false
	}
	var c ReservedExpansion
	if c.decodeContent(r.Data[1:]) != nil {
		return false
	}
	orig, err := c.build()
	return err == nil && bytes.Equal(orig, built)
}

func (r *ReservedExpansion) build() ([]byte, error) {
	out := []byte{0, 0} // LEN, items indicator
	if r.CST != nil {
		out[1] |= REFItemCST
		out = append(out, byte(len(r.CST)))
		for _, e := range r.CST {
			out = append(out, e.SAC, e.SIC, e.TYP&0x0F, byte(e.LocalTrackNumber>>8), byte(e.LocalTrackNumber))
		}
	}
	if r.CSN != nil {
		out[1] |= REFItemCSN
		out = append(out, byte(len(r.CSN)))
		for _, e := range r.CSN {
			out = append(out, e.SAC, e.SIC, e.TYP&0x0F)
		}
	}
	if r.TVS != nil {
		out[1] |= REFItemTVS
		vx, vy := tvsRaw(r.TVS.Vx), tvsRaw(r.TVS.Vy)
		out = append(out, byte(vx>>8), byte(vx), byte(vy>>8), byte(vy))
	}
	if r.STS != nil {
		out[1] |= REFItemSTS
		out = append(out, r.STS.encode()...)
	}
	out[1] |= r.UndecodedItems
	out = append(out, r.Undecoded...)
	if len(out) > 255 {
		return nil, fmt.Errorf("%w: reserved expansion of %d octets exceeds LEN 255", asterix.ErrInvalidLength, len(out))
	}
	out[0] = byte(len(out))
	return out, nil
}

// String returns a string representation.
func (r *ReservedExpansion) String() string {
	if !r.structured() {
		if len(r.Data) <= 1 {
			return "ReservedExpansion[empty]"
		}
		return fmt.Sprintf("ReservedExpansion[%d bytes]", len(r.Data)-1)
	}
	var parts []string
	if r.CST != nil {
		var s []string
		for _, e := range r.CST {
			s = append(s, fmt.Sprintf("%d/%d typ=%d ltn=%d", e.SAC, e.SIC, e.TYP, e.LocalTrackNumber))
		}
		parts = append(parts, "CST=["+strings.Join(s, " ")+"]")
	}
	if r.CSN != nil {
		var s []string
		for _, e := range r.CSN {
			s = append(s, fmt.Sprintf("%d/%d typ=%d", e.SAC, e.SIC, e.TYP))
		}
		parts = append(parts, "CSN=["+strings.Join(s, " ")+"]")
	}
	if r.TVS != nil {
		parts = append(parts, fmt.Sprintf("TVS=(%.2f,%.2f) m/s", r.TVS.Vx, r.TVS.Vy))
	}
	if r.STS != nil {
		parts = append(parts, fmt.Sprintf("STS=% X", r.STS.encode()))
	}
	if r.UndecodedItems != 0 || len(r.Undecoded) > 0 {
		parts = append(parts, fmt.Sprintf("undecoded(items %02X)=% X", r.UndecodedItems, r.Undecoded))
	}
	return "ReservedExpansion[" + strings.Join(parts, ", ") + "]"
}

// Validate checks the structured fields when any is set, otherwise that
// Data starts with a LEN octet equal to its length.
func (r *ReservedExpansion) Validate() error {
	if !r.structured() {
		if len(r.Data) > 255 {
			return fmt.Errorf("%w: reserved expansion longer than 255 octets", asterix.ErrInvalidLength)
		}
		if len(r.Data) > 0 && int(r.Data[0]) != len(r.Data) {
			return fmt.Errorf("%w: reserved expansion LEN %d does not match %d octets", asterix.ErrInvalidLength, r.Data[0], len(r.Data))
		}
		return nil
	}
	if r.CST != nil && (len(r.CST) == 0 || len(r.CST) > 255) {
		return fmt.Errorf("%w: CST has %d entries, want 1 to 255", asterix.ErrInvalidField, len(r.CST))
	}
	for i, e := range r.CST {
		if e.TYP > 15 {
			return fmt.Errorf("%w: CST entry %d TYP %d > 15", asterix.ErrInvalidField, i, e.TYP)
		}
	}
	if r.CSN != nil && (len(r.CSN) == 0 || len(r.CSN) > 255) {
		return fmt.Errorf("%w: CSN has %d entries, want 1 to 255", asterix.ErrInvalidField, len(r.CSN))
	}
	for i, e := range r.CSN {
		if e.TYP > 15 {
			return fmt.Errorf("%w: CSN entry %d TYP %d > 15", asterix.ErrInvalidField, i, e.TYP)
		}
	}
	if r.TVS != nil {
		for _, v := range []float64{r.TVS.Vx, r.TVS.Vy} {
			if !(v >= -8192 && v <= 8191.75) {
				return fmt.Errorf("%w: TVS velocity %v m/s outside [-8192, 8191.75]", asterix.ErrInvalidField, v)
			}
		}
	}
	if r.STS != nil {
		if err := r.STS.validate(); err != nil {
			return err
		}
	}
	if r.UndecodedItems&^refUndecodedMask != 0 {
		return fmt.Errorf("%w: UndecodedItems %02X sets a decoded item's bit", asterix.ErrInvalidField, r.UndecodedItems)
	}
	if len(r.Undecoded) > 0 && r.UndecodedItems == 0 {
		return fmt.Errorf("%w: Undecoded octets without an item bit in UndecodedItems", asterix.ErrInvalidField)
	}
	return nil
}
