// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstrading

// ImpactLevel represents the expected market impact of an economic event.
// Its zero value is ImpactUnknown.
type ImpactLevel int

// ImpactUnknown, ImpactLow, ImpactMedium, and ImpactHigh are the supported impact levels.
const (
	ImpactUnknown ImpactLevel = iota // iota starts at 0, so ImpactUnknown = 0
	ImpactLow                        // ImpactLow = 1
	ImpactMedium                     // ImpactMedium = 2
	ImpactHigh                       // ImpactHigh = 3
)

// String returns the lowercase label for i, or "unknown" for an unrecognized value.
func (i ImpactLevel) String() string {
	// Select the display label without changing the numeric impact value.
	switch i {
	case ImpactLow:
		return "low" // Return "low" for ImpactLow
	case ImpactMedium:
		return "medium" // Return "medium" for ImpactMedium
	case ImpactHigh:
		return "high" // Return "high" for ImpactHigh
	default:
		return "unknown" // Return "unknown" for any undefined impact levels
	}
}
