package v16

import (
	"bytes"
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
)

// Service status report values of I065/050 (§5.2.7, page 13).
const (
	ReportServiceDegradation               uint8 = 1
	ReportServiceDegradationEnded          uint8 = 2
	ReportMainRadarOutOfService            uint8 = 3
	ReportServiceInterruptedByOperator     uint8 = 4
	ReportServiceInterruptedContingency    uint8 = 5
	ReportReadyForRestartAfterContingency  uint8 = 6
	ReportServiceEndedByOperator           uint8 = 7
	ReportFailureOfUserMainRadar           uint8 = 8
	ReportServiceRestartedByOperator       uint8 = 9
	ReportMainRadarOperational             uint8 = 10
	ReportMainRadarDegraded                uint8 = 11
	ReportContinuityInterruptedAdjacent    uint8 = 12
	ReportServiceContinuityRestarted       uint8 = 13
	ReportServiceSynchronisedOnBackupRadar uint8 = 14
	ReportServiceSynchronisedOnMainRadar   uint8 = 15
	ReportMainAndBackupRadarFailed         uint8 = 16
)

var reportNames = [...]string{
	1:  "service degradation",
	2:  "service degradation ended",
	3:  "main radar out of service",
	4:  "service interrupted by the operator",
	5:  "service interrupted due to contingency",
	6:  "ready for service restart after contingency",
	7:  "service ended by the operator",
	8:  "failure of user main radar",
	9:  "service restarted by the operator",
	10: "main radar becoming operational",
	11: "main radar becoming degraded",
	12: "service continuity interrupted due to disconnection with adjacent unit",
	13: "service continuity restarted",
	14: "service synchronised on backup radar",
	15: "service synchronised on main radar",
	16: "main and backup radar, if any, failed",
}

// ServiceStatusReport implements I065/050 Service Status Report (§5.2.7,
// page 13): one octet REPORT, bits 8/1. Values 1-16 are defined; the
// edition says nothing about 0 or 17-255, so they decode and encode
// unchanged and Defined reports false.
type ServiceStatusReport struct {
	Report uint8
}

// Decode reads the octet.
func (s *ServiceStatusReport) Decode(buf *bytes.Buffer) (int, error) {
	b, err := buf.ReadByte()
	if err != nil {
		return 0, fmt.Errorf("%w: reading I065/050", asterix.ErrBufferTooShort)
	}
	s.Report = b
	return 1, nil
}

// Encode writes the octet.
func (s *ServiceStatusReport) Encode(buf *bytes.Buffer) (int, error) {
	if err := buf.WriteByte(s.Report); err != nil {
		return 0, fmt.Errorf("writing I065/050: %w", err)
	}
	return 1, nil
}

// Validate accepts every value (the item is the full octet).
func (s *ServiceStatusReport) Validate() error { return nil }

// Defined reports whether Report is one of the values 1-16 of §5.2.7.
func (s *ServiceStatusReport) Defined() bool {
	return s.Report >= 1 && int(s.Report) < len(reportNames)
}

// String returns the meaning of the report.
func (s *ServiceStatusReport) String() string {
	if s.Defined() {
		return reportNames[s.Report]
	}
	return fmt.Sprintf("Undefined(%d)", s.Report)
}
