// cat062/dataitems/v117/reserved_expansion.go
package v117

import v120 "github.com/davidkohl/gobelix/cat/cat062/dataitems/v120"

// The reserved expansion field "RE062" is specified in CAT062 Appendix A
// (EUROCONTROL-SPEC-0149-9A, ed 1.4), which is versioned apart from the core
// specification; edition 1.17 refers to it only as a separate document. The
// 1.17 UAP therefore uses the same types as 1.20.
type (
	ReservedExpansion        = v120.ReservedExpansion
	ContributingSensorTrack  = v120.ContributingSensorTrack
	ContributingSensor       = v120.ContributingSensor
	TrackVelocitySRP         = v120.TrackVelocitySRP
	SupplementaryTrackStatus = v120.SupplementaryTrackStatus
)
