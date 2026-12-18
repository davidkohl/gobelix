// dataitems/cat021/target_report_descriptor.go
package v26

import (
	"bytes"
	"fmt"
	"strings"
)

type TargetReportDescriptor struct {
	// Primary field
	ATP uint8 // Address Type 0-7
	ARC uint8 // Altitude Reporting Capability 0-3
	RC  bool  // Range Check
	RAB bool  // Report Type

	// First extension
	DCR bool  // Differential Correction
	GBS bool  // Ground Bit Setting
	SIM bool  // Simulated Target
	TST bool  // Test Target
	SAA bool  // Selected Altitude Available
	CL  uint8 // Confidence Level 0-3

	// Second extension
	LLC  bool // List Lookup Check failed
	IPC  bool // Independent Position Check
	NOGO bool // NOGO-bit set
	CPR  bool // Compact Position Reporting
	LDPJ bool // Local Decoding Position Jump
	RCF  bool // Range Check Failed

	// Third extension (ed. 2.6): TBC#EP (bit 8), TBC#VAL (bits 7-2), FX.
	TBCEP bool  // TBC element populated
	TBC   uint8 // Total Bits Corrected 0-63; meaningful only if TBCEP

	// Fourth extension (ed. 2.6): MBC#EP (bit 8), MBC#VAL (bits 7-2), FX.
	MBCEP bool  // MBC element populated
	MBC   uint8 // Maximum Bits Corrected 0-63; meaningful only if MBCEP

	hasExtensions uint8 // Tracks which extensions are present (0-4)
}

// neededExtensions derives how many extension octets the populated fields
// require (a zero-value literal never set the unexported hasExtensions, which
// silently dropped every extension on encode — 2026-07-08 parity fix).
func (t *TargetReportDescriptor) neededExtensions() uint8 {
	switch {
	case t.MBCEP:
		return 4
	case t.TBCEP:
		return 3
	case t.LLC || t.IPC || t.NOGO || t.CPR || t.LDPJ || t.RCF:
		return 2
	case t.DCR || t.GBS || t.SIM || t.TST || t.SAA || t.CL != 0:
		return 1
	}
	return 0
}

func (t *TargetReportDescriptor) Encode(buf *bytes.Buffer) (int, error) {
	if err := t.Validate(); err != nil {
		return 0, err
	}
	if n := t.neededExtensions(); n > t.hasExtensions {
		t.hasExtensions = n
	}

	bytesWritten := 0

	// First byte
	b := (t.ATP << 5) | (t.ARC << 3)
	if t.RC {
		b |= 0x04
	}
	if t.RAB {
		b |= 0x02
	}
	if t.hasExtensions > 0 {
		b |= 0x01 // FX bit
	}

	if err := buf.WriteByte(b); err != nil {
		return bytesWritten, fmt.Errorf("writing primary field: %w", err)
	}
	bytesWritten++

	// First extension if present
	if t.hasExtensions > 0 {
		b = 0
		if t.DCR {
			b |= 0x80
		}
		if t.GBS {
			b |= 0x40
		}
		if t.SIM {
			b |= 0x20
		}
		if t.TST {
			b |= 0x10
		}
		if t.SAA {
			b |= 0x08
		}
		b |= (t.CL & 0x03) << 1

		if t.hasExtensions > 1 {
			b |= 0x01 // FX bit
		}

		if err := buf.WriteByte(b); err != nil {
			return bytesWritten, fmt.Errorf("writing first extension: %w", err)
		}
		bytesWritten++
	}

	// Second extension if present
	if t.hasExtensions > 1 {
		b = 0
		// CAT021 v2.6 second extension: bit8 spare, bit7 LLC, bit6 IPC,
		// bit5 NOGO, bit4 CPR, bit3 LDPJ, bit2 RCF, bit1 FX
		if t.LLC {
			b |= 0x40
		}
		if t.IPC {
			b |= 0x20
		}
		if t.NOGO {
			b |= 0x10
		}
		if t.CPR {
			b |= 0x08
		}
		if t.LDPJ {
			b |= 0x04
		}
		if t.RCF {
			b |= 0x02
		}

		if t.hasExtensions > 2 {
			b |= 0x01 // FX bit
		}

		if err := buf.WriteByte(b); err != nil {
			return bytesWritten, fmt.Errorf("writing second extension: %w", err)
		}
		bytesWritten++
	}

	// Third extension if present
	if t.hasExtensions > 2 {
		b = 0
		if t.TBCEP {
			b |= 0x80 | (t.TBC&0x3F)<<1
		}

		if t.hasExtensions > 3 {
			b |= 0x01 // FX bit
		}

		if err := buf.WriteByte(b); err != nil {
			return bytesWritten, fmt.Errorf("writing third extension: %w", err)
		}
		bytesWritten++
	}

	// Fourth extension if present
	if t.hasExtensions > 3 {
		b = 0
		if t.MBCEP {
			b |= 0x80 | (t.MBC&0x3F)<<1
		}

		if err := buf.WriteByte(b); err != nil {
			return bytesWritten, fmt.Errorf("writing fourth extension: %w", err)
		}
		bytesWritten++
	}

	return bytesWritten, nil
}

func (t *TargetReportDescriptor) Decode(buf *bytes.Buffer) (int, error) {
	*t = TargetReportDescriptor{}
	bytesRead := 0

	// First byte
	b, err := buf.ReadByte()
	if err != nil {
		return bytesRead, fmt.Errorf("reading primary field: %w", err)
	}
	bytesRead++

	t.ATP = (b >> 5) & 0x07
	t.ARC = (b >> 3) & 0x03
	t.RC = (b & 0x04) != 0
	t.RAB = (b & 0x02) != 0
	fx := (b & 0x01) != 0

	// First extension
	if fx {
		t.hasExtensions = 1
		b, err = buf.ReadByte()
		if err != nil {
			return bytesRead, fmt.Errorf("reading first extension: %w", err)
		}
		bytesRead++

		t.DCR = (b & 0x80) != 0
		t.GBS = (b & 0x40) != 0
		t.SIM = (b & 0x20) != 0
		t.TST = (b & 0x10) != 0
		t.SAA = (b & 0x08) != 0
		t.CL = (b >> 1) & 0x03
		fx = (b & 0x01) != 0

		// Second extension
		if fx {
			t.hasExtensions = 2
			b, err = buf.ReadByte()
			if err != nil {
				return bytesRead, fmt.Errorf("reading second extension: %w", err)
			}
			bytesRead++

			t.LLC = (b & 0x40) != 0
			t.IPC = (b & 0x20) != 0
			t.NOGO = (b & 0x10) != 0
			t.CPR = (b & 0x08) != 0
			t.LDPJ = (b & 0x04) != 0
			t.RCF = (b & 0x02) != 0
			fx = (b & 0x01) != 0

			// Third extension
			if fx {
				t.hasExtensions = 3
				b, err = buf.ReadByte()
				if err != nil {
					return bytesRead, fmt.Errorf("reading third extension: %w", err)
				}
				bytesRead++

				t.TBCEP = (b & 0x80) != 0
				t.TBC = 0
				if t.TBCEP {
					t.TBC = (b >> 1) & 0x3F
				}
				fx = (b & 0x01) != 0

				// Fourth extension
				if fx {
					t.hasExtensions = 4
					b, err = buf.ReadByte()
					if err != nil {
						return bytesRead, fmt.Errorf("reading fourth extension: %w", err)
					}
					bytesRead++

					t.MBCEP = (b & 0x80) != 0
					t.MBC = 0
					if t.MBCEP {
						t.MBC = (b >> 1) & 0x3F
					}
					// Lenient decode: ed. 2.6 defines no fifth octet. Octets
					// announced by a stray FX are consumed and ignored so the
					// record stays aligned.
					for b&0x01 != 0 {
						b, err = buf.ReadByte()
						if err != nil {
							return bytesRead, fmt.Errorf("reading extension beyond the fourth: %w", err)
						}
						bytesRead++
					}
				}
			}
		}
	}

	return bytesRead, t.Validate()
}

func (t *TargetReportDescriptor) Validate() error {
	if t.ATP > 7 {
		return fmt.Errorf("invalid ATP value: %d", t.ATP)
	}
	if t.ARC > 3 {
		return fmt.Errorf("invalid ARC value: %d", t.ARC)
	}
	if t.CL > 3 {
		return fmt.Errorf("invalid confidence level: %d", t.CL)
	}
	if t.TBC > 63 {
		return fmt.Errorf("invalid total bits corrected: %d", t.TBC)
	}
	if t.MBC > 63 {
		return fmt.Errorf("invalid maximum bits corrected: %d", t.MBC)
	}
	if !t.TBCEP && t.TBC != 0 {
		return fmt.Errorf("TBC %d set while TBC#EP is 0", t.TBC)
	}
	if !t.MBCEP && t.MBC != 0 {
		return fmt.Errorf("MBC %d set while MBC#EP is 0", t.MBC)
	}
	return nil
}

func (t *TargetReportDescriptor) String() string {
	var details []string

	// Add ATP (Address Type)
	atpDesc := "Unknown"
	switch t.ATP {
	case 0:
		atpDesc = "24-Bit ICAO address"
	case 1:
		atpDesc = "Duplicate address"
	case 2:
		atpDesc = "Surface vehicle address"
	case 3:
		atpDesc = "Anonymous address"
	}
	details = append(details, fmt.Sprintf("ATP: %s", atpDesc))

	// Add ARC (Altitude Reporting Capability)
	arcDesc := "Unknown"
	switch t.ARC {
	case 0:
		arcDesc = "25ft"
	case 1:
		arcDesc = "100ft"
	case 2:
		arcDesc = "Unknown"
	case 3:
		arcDesc = "Invalid"
	}
	details = append(details, fmt.Sprintf("ARC: %s", arcDesc))

	// Add RC and RAB
	if t.RC {
		details = append(details, "RC: Range Check Passed")
	}
	if t.RAB {
		details = append(details, "RAB: Field Monitor")
	}

	// Include important status indicators from extensions
	if t.DCR {
		details = append(details, "DCR: Differential Correction")
	}
	if t.GBS {
		details = append(details, "GBS: Ground Bit Set")
	}
	if t.SIM {
		details = append(details, "SIM: Simulated Target")
	}
	if t.TST {
		details = append(details, "TST: Test Target")
	}

	if t.TBCEP {
		details = append(details, fmt.Sprintf("TBC: %d", t.TBC))
	}
	if t.MBCEP {
		details = append(details, fmt.Sprintf("MBC: %d", t.MBC))
	}

	return strings.Join(details, ", ")
}
