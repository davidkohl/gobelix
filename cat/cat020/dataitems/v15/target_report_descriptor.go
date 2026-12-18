// cat/cat020/dataitems/v15/target_report_descriptor.go
package v15

import (
	"bytes"
	"fmt"
)

// TargetReportDescriptor implements I020/020 - Target Report Descriptor
// (ed 1.11 §5.2.2 p. 12-14; ed 1.5 §5.2.2 p. 12-13). First part: SSR, MS, HF,
// VDL4, UAT, DME, OT, FX. First extension: RAB, SPI, CHN, GBS, CRT, SIM, TST,
// FX. Second extension: CF in bits 8/7, bits 6/2 spare, FX; further extents
// are skipped on decode. This item does not use the CAT 021 layout.
type TargetReportDescriptor struct {
	SSR  bool // SSR detection
	MS   bool // Mode-S detection
	HF   bool // High Frequency Multilateration
	VDL4 bool // VDL Mode 4 Multilateration
	UAT  bool // UAT Multilateration
	DME  bool // DME
	OT   bool // Other Technology
	RAB  bool // Report from target transponder
	SPI  bool // Special Position Identification
	CHN  bool // Chain (1 or 2)
	GBS  bool // Transponder Ground bit set
	CRT  bool // Corrupted reply in multilateration
	SIM  bool // Simulated target
	TST  bool // Test target
	// CF is the address type of the second extension (ed 1.11 §5.2.2 p. 14,
	// bits 8/7): 0 24-bit ICAO address, 1 non-ICAO 24-bit address,
	// 2 non-ADS-B message, 3 information not available. Ed 1.5 has no second
	// extension; CF is then 0.
	CF uint8
}

func (t *TargetReportDescriptor) Decode(buf *bytes.Buffer) (int, error) {
	*t = TargetReportDescriptor{}
	bytesRead := 0

	// First octet
	data, err := buf.ReadByte()
	if err != nil {
		return bytesRead, fmt.Errorf("reading target report descriptor: %w", err)
	}
	bytesRead++

	t.SSR = (data & 0x80) != 0
	t.MS = (data & 0x40) != 0
	t.HF = (data & 0x20) != 0
	t.VDL4 = (data & 0x10) != 0
	t.UAT = (data & 0x08) != 0
	t.DME = (data & 0x04) != 0
	t.OT = (data & 0x02) != 0
	fx1 := (data & 0x01) != 0

	if !fx1 {
		return bytesRead, nil
	}

	// Second octet
	data, err = buf.ReadByte()
	if err != nil {
		return bytesRead, fmt.Errorf("reading target report descriptor octet 2: %w", err)
	}
	bytesRead++

	t.RAB = (data & 0x80) != 0
	t.SPI = (data & 0x40) != 0
	t.CHN = (data & 0x20) != 0
	t.GBS = (data & 0x10) != 0
	t.CRT = (data & 0x08) != 0
	t.SIM = (data & 0x04) != 0
	t.TST = (data & 0x02) != 0
	fx2 := (data & 0x01) != 0

	if !fx2 {
		return bytesRead, nil
	}

	// Third octet
	data, err = buf.ReadByte()
	if err != nil {
		return bytesRead, fmt.Errorf("reading target report descriptor octet 3: %w", err)
	}
	bytesRead++

	t.CF = data >> 6
	// Bits 6/2: spare
	fx3 := (data & 0x01) != 0

	// Further extents are not defined: skip them
	for fx3 {
		data, err = buf.ReadByte()
		if err != nil {
			return bytesRead, fmt.Errorf("reading target report descriptor extension: %w", err)
		}
		bytesRead++
		fx3 = (data & 0x01) != 0
	}

	return bytesRead, nil
}

func (t *TargetReportDescriptor) Encode(buf *bytes.Buffer) (int, error) {
	if err := t.Validate(); err != nil {
		return 0, err
	}
	bytesWritten := 0

	// First octet
	var octet1 uint8
	if t.SSR {
		octet1 |= 0x80
	}
	if t.MS {
		octet1 |= 0x40
	}
	if t.HF {
		octet1 |= 0x20
	}
	if t.VDL4 {
		octet1 |= 0x10
	}
	if t.UAT {
		octet1 |= 0x08
	}
	if t.DME {
		octet1 |= 0x04
	}
	if t.OT {
		octet1 |= 0x02
	}

	// Check if we need more octets
	needOctet2 := t.RAB || t.SPI || t.CHN || t.GBS || t.CRT || t.SIM || t.TST
	needOctet3 := t.CF > 0
	needOctet2 = needOctet2 || needOctet3

	if needOctet2 {
		octet1 |= 0x01 // FX
	}

	err := buf.WriteByte(octet1)
	if err != nil {
		return bytesWritten, fmt.Errorf("writing target report descriptor: %w", err)
	}
	bytesWritten++

	if !needOctet2 {
		return bytesWritten, nil
	}

	// Second octet
	var octet2 uint8
	if t.RAB {
		octet2 |= 0x80
	}
	if t.SPI {
		octet2 |= 0x40
	}
	if t.CHN {
		octet2 |= 0x20
	}
	if t.GBS {
		octet2 |= 0x10
	}
	if t.CRT {
		octet2 |= 0x08
	}
	if t.SIM {
		octet2 |= 0x04
	}
	if t.TST {
		octet2 |= 0x02
	}

	if needOctet3 {
		octet2 |= 0x01 // FX
	}

	err = buf.WriteByte(octet2)
	if err != nil {
		return bytesWritten, fmt.Errorf("writing target report descriptor octet 2: %w", err)
	}
	bytesWritten++

	if !needOctet3 {
		return bytesWritten, nil
	}

	// Third octet: CF in bits 8/7, no further extension
	octet3 := (t.CF & 0x03) << 6
	err = buf.WriteByte(octet3)
	if err != nil {
		return bytesWritten, fmt.Errorf("writing target report descriptor octet 3: %w", err)
	}
	bytesWritten++

	return bytesWritten, nil
}

func (t *TargetReportDescriptor) Validate() error {
	if t.CF > 3 {
		return fmt.Errorf("CF out of range: %d", t.CF)
	}
	return nil
}

func (t *TargetReportDescriptor) String() string {
	sources := []string{}
	if t.SSR {
		sources = append(sources, "SSR")
	}
	if t.MS {
		sources = append(sources, "Mode-S")
	}
	if t.HF {
		sources = append(sources, "HF-MLAT")
	}
	if t.VDL4 {
		sources = append(sources, "VDL4")
	}
	if t.UAT {
		sources = append(sources, "UAT")
	}
	if t.DME {
		sources = append(sources, "DME")
	}
	if t.OT {
		sources = append(sources, "Other")
	}

	flags := []string{}
	if t.SPI {
		flags = append(flags, "SPI")
	}
	if t.SIM {
		flags = append(flags, "SIM")
	}
	if t.TST {
		flags = append(flags, "TST")
	}

	result := "TRD:"
	if len(sources) > 0 {
		result += fmt.Sprintf(" %v", sources)
	}
	if len(flags) > 0 {
		result += fmt.Sprintf(" [%v]", flags)
	}
	return result
}
