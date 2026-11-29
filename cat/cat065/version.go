// Package cat065 provides ASTERIX Category 065 (SDPS Service Status
// Reports) implementation, EUROCONTROL-SPEC-0149-15 edition 1.6.
package cat065

import (
	"fmt"

	"github.com/davidkohl/gobelix/asterix"
	"github.com/davidkohl/gobelix/cat/cat065/uap"
)

// Version constants
const (
	Version16 = "1.6"
)

// NewUAP returns the UAP for the specified version of CAT065
func NewUAP(version string) (asterix.UAP, error) {
	switch version {
	case Version16:
		return uap.NewUAP065()
	default:
		return nil, fmt.Errorf("unsupported CAT065 version: %s", version)
	}
}

// LatestVersion returns the latest available version
func LatestVersion() string {
	return Version16
}

// AvailableVersions returns all supported versions
func AvailableVersions() []string {
	return []string{Version16}
}
