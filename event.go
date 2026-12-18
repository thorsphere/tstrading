// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

// Package tstrading provides domain types and data models for trading.
// It focuses on economic calendar events, their impact levels, and time periods,
// with support for formatting, comparison, and NoSQL document-ID generation.
package tstrading

// Import packages.
import (
	"crypto/sha256" // sha256 for hashing event details to generate a unique document ID for NoSQL databases
	"encoding/hex"  // hex for encoding the hash output as a hexadecimal string
	"math"          // math for mathematical functions
	"strconv"       // strconv for encoding identity field lengths in decimal
	"strings"       // strings for string manipulation
	"time"          // time for handling event timestamps and periods

	"github.com/thorsphere/lpstats" // lpstats for utility functions to compare float pointers and format them as strings
	"github.com/thorsphere/tserr"   // tserr for error and test helpers
	"github.com/thorsphere/tstable" // tstable for formatting tables
)

// Event represents a single calendar event with its details.
// Thought: Implement a definition for country codes, currency codes, and units of measurement and use it here for better type safety and validation.
type Event struct {
	ID          int64       `json:"id"`           // Unique identifier for the event. It is expected to be set by the database.
	ExternalUID string      `json:"external_uid"` // External unique identifier for the event.
	Name        string      `json:"name"`         // Name of the economic event, e.g., "Non-Farm Payrolls", "GDP Growth Rate"
	Description string      `json:"description"`  // Description of the economic event, e.g., "GDP growth rate is the annual percentage change in gross domestic product (GDP)."
	Time        time.Time   `json:"time"`         // Release or expected release time; display preserves its offset.
	Country     string      `json:"country"`      // ISO 3166-1 alpha-2 two-letter country code
	Currency    *string     `json:"currency"`     // Currency of the values, e.g., "USD", "EUR", "JPY". Pointer because it can be nil if the value is not yet released
	Actual      *float64    `json:"actual"`       // Pointer, because it can be nil if the value is not yet released
	Estimate    *float64    `json:"estimate"`     // Pointer, because it can be nil if the value is not yet released
	Previous    *float64    `json:"previous"`     // Pointer, because it can be nil if the value is not yet released
	Unit        *string     `json:"unit"`         // Unit of measurement for the values, e.g., "%", "K", "M", "B". Pointer because it can be nil if the value is not yet released
	Precision   int         `json:"precision"`    // Number of decimal places to round the values to, e.g., 2 for USD, 0 for JPY
	Change      *float64    `json:"change"`       // Pointer, because it can be nil if the value is not yet released
	ChangePct   *float64    `json:"change_pct"`   // Pointer, because it can be nil if the value is not yet released
	Surprise    *float64    `json:"surprise"`     // Pointer, because it can be nil if the value is not yet released
	SurprisePct *float64    `json:"surprise_pct"` // Pointer, because it can be nil if the value is not yet released
	Impact      ImpactLevel `json:"impact"`       // Impact level of the event
	Source      string      `json:"source"`       // Source of the data, e.g., "Official Government Website"
}

// Period represents a time period with a start and end date.
type Period struct {
	From time.Time // Start date and time of the period
	To   time.Time // End date and time of the period
}

// NewPeriodForDate returns inclusive UTC bounds for the calendar date in date's location.
// It uses the date's year, month, and day without first converting its instant to UTC.
func NewPeriodForDate(date time.Time) *Period {
	// Construct UTC midnight from the input's calendar date.
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	// Use the last nanosecond before the next UTC midnight.
	endOfDay := startOfDay.AddDate(0, 0, 1).Add(-time.Nanosecond)
	// Return a new Period struct with the calculated start and end times for the specified date
	return &Period{From: startOfDay, To: endOfDay}
}

// fmtVal formats a float pointer value with its unit and currency.
// If the value is nil, it returns an empty string.
// If the value is not nil, it formats it with the currency (if available), the value, and the unit (if available).
func (ev *Event) fmtVal(value *float64) string {
	// If the value is nil, return an empty string
	if value == nil {
		return ""
	}
	// Create a new string builder
	var b strings.Builder
	// If the currency is not nil, append it to the string builder
	if ev.Currency != nil && *ev.Currency != "" {
		// Append the currency to the string builder
		b.WriteString(*ev.Currency)
		// Append a space to the string builder
		b.WriteByte(' ')
	}
	// Append the value to the string builder
	b.WriteString(lpstats.FmtFloatPtr(value, ev.Precision))
	// If the unit is not nil, append it to the string builder
	if ev.Unit != nil && *ev.Unit != "" {
		// Append the unit to the string builder
		b.WriteString(*ev.Unit)
	}
	// Return the formatted string
	return b.String()
}

// fmtPct formats a float pointer value as a percentage.
// If the value is nil, it returns an empty string.
// If the value is not nil, it formats it as a percentage with a percent sign.
func (ev *Event) fmtPct(value *float64) string {
	// If the value is nil, return an empty string
	if value == nil {
		return ""
	}
	// Create a new string builder
	var b strings.Builder
	// Append the value to the string builder
	b.WriteString(lpstats.FmtFloatPtr(value, 1))
	// Append a percent sign to the string builder
	b.WriteByte('%')
	// Return the formatted string
	return b.String()
}

// String returns a formatted table for ev, or "<nil>" if ev is nil.
// It returns "<error>" if the table cannot be initialized or configured.
// Rows with nil numeric values or text rejected by the table formatter are omitted.
func (ev *Event) String() string {
	// Handle a nil receiver before reading its fields.
	if ev == nil {
		// Preserve the nil string representation.
		return "<nil>"
	}
	// Use the event name as the value column header.
	tbl, err := tstable.New([]string{"Event", ev.Name})
	// Reject an invalid header.
	if err != nil {
		// Preserve the formatting error marker.
		return "<error>"
	}
	// Enable wrapping for the column selected by the event name.
	if err := tbl.SetMultiline(ev.Name); err != nil {
		// Report a table setup failure.
		return "<error>"
	}
	// Preserve the existing wrap width.
	if err := tbl.SetMultilineWidth(30); err != nil {
		// Report a table setup failure.
		return "<error>"
	}
	// Keep the display best-effort without losing the other rows when one is rejected.
	addRow := func(label, value string) {
		// Check whether the formatter accepted the row.
		if err := tbl.AddRow([]string{label, value}); err != nil {
			// Skip the rejected row and continue formatting the event.
			return
		}
	}
	// Include optional measurements only when present.
	addValueRow := func(label string, value *float64, format func(*float64) string) {
		// Omit rows for unreleased values.
		if value == nil {
			// Leave the table unchanged.
			return
		}
		// Format and append the measurement.
		addRow(label, format(value))
	}
	// Show the country first.
	addRow("Country", ev.Country)
	// Preserve the event timestamp's offset.
	addRow("Time", ev.Time.Format(time.RFC3339))
	// Show the impact label rather than its numeric value.
	addRow("Impact", ev.Impact.String())
	// Show released results before comparisons with estimates and prior values.
	addValueRow("Actual", ev.Actual, ev.fmtVal)
	// Show the estimate before the previous value.
	addValueRow("Estimate", ev.Estimate, ev.fmtVal)
	// Show the previous value before derived statistics.
	addValueRow("Previous", ev.Previous, ev.fmtVal)
	// Show surprise in the event's units.
	addValueRow("Surprise", ev.Surprise, ev.fmtVal)
	// Follow the absolute surprise with its percentage.
	addValueRow("Surprise in %", ev.SurprisePct, ev.fmtPct)
	// Show change in the event's units.
	addValueRow("Change", ev.Change, ev.fmtVal)
	// Follow the absolute change with its percentage.
	addValueRow("Change in %", ev.ChangePct, ev.fmtPct)
	// Show the explanatory text after the measurements.
	addRow("Description", ev.Description)
	// Close with the source attribution.
	addRow("Source", ev.Source)
	// Render the accepted rows in insertion order.
	return tbl.String()
}

// NearEqual reports whether ev and other are non-nil and match apart from ID and ExternalUID.
// It compares times by instant and uses a tolerance of 0.5 × 10^(-Precision) for every numeric pointer field.
func (ev *Event) NearEqual(other *Event) bool {
	// Check if one of the events is nil
	if ev == nil || other == nil {
		// If one of the events is nil, return false
		return false
	}
	// Tolerance: half of the smallest displayable unit.
	tolerance := 0.5 * math.Pow10(-ev.Precision)
	// Check if all fields are equal
	return ev.Name == other.Name &&
		ev.Time.Equal(other.Time) &&
		ev.Country == other.Country &&
		ev.Description == other.Description &&
		lpstats.NearEqualFloatPtr(ev.Actual, other.Actual, tolerance) &&
		lpstats.NearEqualFloatPtr(ev.Estimate, other.Estimate, tolerance) &&
		lpstats.NearEqualFloatPtr(ev.Previous, other.Previous, tolerance) &&
		lpstats.NearEqualFloatPtr(ev.Surprise, other.Surprise, tolerance) &&
		lpstats.NearEqualFloatPtr(ev.SurprisePct, other.SurprisePct, tolerance) &&
		lpstats.NearEqualFloatPtr(ev.Change, other.Change, tolerance) &&
		lpstats.NearEqualFloatPtr(ev.ChangePct, other.ChangePct, tolerance) &&
		lpstats.EqualStrPtr(ev.Unit, other.Unit) &&
		lpstats.EqualStrPtr(ev.Currency, other.Currency) &&
		ev.Precision == other.Precision &&
		ev.Impact == other.Impact &&
		ev.Source == other.Source
}

// GenerateDocID returns the lowercase SHA-256 hex digest of the event's identity key.
// The key begins with "tstrading:docid:v2:uid:" and encodes ExternalUID and Source
// when ExternalUID is set. Otherwise it begins with "tstrading:docid:v2:fallback:"
// and encodes Time, Country, and Name. Each field is encoded as its decimal byte
// length, a colon, and its raw bytes, so separators inside fields are unambiguous.
// In the fallback key, Time is formatted in UTC as time.RFC3339 without fractional seconds.
// GenerateDocID returns an error if ev is nil.
func (ev *Event) GenerateDocID() (string, error) {
	// Check if the event is nil
	if ev == nil {
		// Return an error if the event is nil
		return "", tserr.NilPtr()
	}
	// Select the identity scheme according to whether a source UID is available.
	var key string
	// Prefer the UID-based key when present.
	if ev.ExternalUID != "" {
		// Scope the UID to its source without including the release time.
		key = encodeDocIDKey("tstrading:docid:v1:uid:", ev.ExternalUID, ev.Source)
	} else {
		// Retain whole-second UTC timestamps for events without a source UID.
		key = encodeDocIDKey("tstrading:docid:v1:fallback:", ev.Time.UTC().Format(time.RFC3339), ev.Country, ev.Name)
	}
	// Hash the string to ensure it is URL-safe and of predictable length
	hash := sha256.Sum256([]byte(key))
	// Encode the hash as a hexadecimal string to use as the document ID and nil to indicate success
	return hex.EncodeToString(hash[:]), nil
}

// encodeDocIDKey returns a key with the given prefix and an unambiguous encoding of fields.
func encodeDocIDKey(prefix string, fields ...string) string {
	// Build the key in field order.
	var key strings.Builder
	// Start with the version and identity scheme.
	key.WriteString(prefix)
	// Encode each field, including empty strings.
	for _, field := range fields {
		// Record the byte count, not the number of Unicode code points.
		key.WriteString(strconv.Itoa(len(field)))
		// Separate the decimal count from the field bytes.
		key.WriteString(":")
		// Append exactly the bytes counted above.
		key.WriteString(field)
	}
	// Return the complete hash input.
	return key.String()
}
