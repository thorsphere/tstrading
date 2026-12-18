// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstrading_test

// Import packages.
import (
	"crypto/sha256" // sha256 for hashing independent document key test vectors
	"encoding/hex"  // hex for formatting the expected document IDs
	"strings"       // strings for building string output in tests
	"testing"       // testing for writing test cases
	"time"          // time for working with time and dates

	"github.com/thorsphere/lpstats"   // lpstats for utility functions to compare float pointers and format them as strings
	"github.com/thorsphere/tserr"     // tserr for custom error handling
	"github.com/thorsphere/tsfio"     // tsfio for file input/output operations, including handling golden files
	"github.com/thorsphere/tstrading" // tstrading for testing
)

var (
	// Define some sample events for testing purposes
	evNfp *tstrading.Event = &tstrading.Event{
		Name:        "Non-Farm Payrolls",
		Description: "The non-farm payrolls are the non-farm payrolls.",
		Time:        time.Date(2024, 7, 5, 8, 30, 0, 0, time.UTC),
		Country:     "US",
		Currency:    nil,
		Actual:      lpstats.PtrFloat(200.0),
		Estimate:    lpstats.PtrFloat(180.0),
		Previous:    lpstats.PtrFloat(150.0),
		Unit:        lpstats.PtrStr("K"),
		Precision:   0,
		Change:      lpstats.PtrFloat(50.0),
		ChangePct:   lpstats.PtrFloat(33.3),
		Surprise:    lpstats.PtrFloat(-20.0),
		SurprisePct: lpstats.PtrFloat(-11.1),
		Impact:      tstrading.ImpactHigh,
		Source:      "Bureau of Labor Statistics",
	}
	evCc *tstrading.Event = &tstrading.Event{
		Name:        "Consumer Credit",
		Description: "The Consumer Credit report measures the change in the total amount of outstanding consumer credit, including credit cards, auto loans, and personal loans, but excluding mortgages. A positive reading indicates increased consumer borrowing, while a negative reading indicates a decrease.",
		Time:        time.Date(2026, 6, 5, 8, 30, 0, 0, time.UTC),
		Country:     "US",
		Currency:    lpstats.PtrStr("USD"),
		Actual:      lpstats.PtrFloat(20.73),
		Estimate:    lpstats.PtrFloat(17.80),
		Previous:    lpstats.PtrFloat(22.23),
		Unit:        lpstats.PtrStr("B"),
		Precision:   2,
		Change:      lpstats.PtrFloat(-1.5),
		ChangePct:   lpstats.PtrFloat(-6.7),
		Surprise:    lpstats.PtrFloat(-2.9),
		SurprisePct: lpstats.PtrFloat(-16.3),
		Impact:      tstrading.ImpactHigh,
		Source:      "Bureau of Labor Statistics",
	}
	evGdp24 *tstrading.Event = &tstrading.Event{
		ExternalUID: "f837c66ceef0410edbde05566a64c540",
		Name:        "GDP Growth Rate",
		Description: "The GDP growth rate is the annual percentage change in gross domestic product (GDP).",
		Time:        time.Date(2024, 7, 10, 8, 30, 0, 0, time.UTC),
		Country:     "US",
		Currency:    nil,
		Actual:      lpstats.PtrFloat(3.5),
		Estimate:    lpstats.PtrFloat(3.0),
		Previous:    lpstats.PtrFloat(2.8),
		Unit:        lpstats.PtrStr("%"),
		Precision:   1,
		Change:      lpstats.PtrFloat(0.7),
		ChangePct:   lpstats.PtrFloat(25.0),
		Surprise:    lpstats.PtrFloat(-0.5),
		SurprisePct: lpstats.PtrFloat(-16.7),
		Impact:      tstrading.ImpactMedium,
		Source:      "Bureau of Economic Analysis",
	}
	evGdp30 *tstrading.Event = &tstrading.Event{
		ExternalUID: "2e00e0fa979c906cf6d082a06a64c53e",
		Name:        "GDP Growth Rate",
		Description: "The GDP growth rate is the annual percentage change in gross domestic product (GDP).",
		Time:        time.Date(2030, 7, 10, 8, 30, 0, 0, time.UTC),
		Country:     "US",
		Actual:      nil,
		Estimate:    nil,
		Previous:    nil,
		Unit:        lpstats.PtrStr("%"),
		Precision:   1,
		Change:      nil,
		ChangePct:   nil,
		Surprise:    nil,
		SurprisePct: nil,
		Impact:      tstrading.ImpactLow,
		Source:      "Bureau of Economic Analysis",
	}
	// Define a slice of events for testing purposes
	evs []*tstrading.Event = []*tstrading.Event{
		evNfp,
		evCc,
		evGdp24,
		evGdp30,
	}
)

// TestEvents tests the String method of the Event struct by comparing the output to a golden file.
func TestEvents(t *testing.T) {
	// Create a formatted string representation of the sample events using the String method of the Event struct
	var out strings.Builder
	// Iterate over each event in the sample events slice and append its string representation to the output string
	for _, ev := range evs {
		out.WriteString(ev.String())
		out.WriteString("\n")
	}
	// Compare the output to a golden file using the EvalGoldenFile function from the tsfio package,
	// and if there is an error, fail the test with the error message
	if e := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: "events", Data: out.String()}); e != nil {
		t.Fatal(e)
	}
}

// TestImpactLevelString checks the numeric impact values and their display labels.
func TestImpactLevelString(t *testing.T) {
	// Exercise the persisted values and an unsupported value.
	for _, tc := range []struct {
		name  string                // The expected display label.
		level tstrading.ImpactLevel // The impact to render.
		value int                   // The expected numeric value.
	}{
		{"unknown", tstrading.ImpactUnknown, 0},
		{"low", tstrading.ImpactLow, 1},
		{"medium", tstrading.ImpactMedium, 2},
		{"high", tstrading.ImpactHigh, 3},
		{"unknown", 99, 99},
	} {
		// Verify the numeric value independently of its label.
		if int(tc.level) != tc.value {
			// Report any change to the numeric contract.
			t.Errorf("impact %q: value = %d, want %d", tc.name, int(tc.level), tc.value)
		}
		// Compare the rendered label with the expected text.
		if got := tc.level.String(); got != tc.name {
			// Report the actual label for this numeric value.
			t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "ImpactLevel", Actual: got, Want: tc.name}))
		}
	}
}

// TestStringNil1 tests the String method of the Event struct with a nil event.
func TestStringNil1(t *testing.T) {
	var ev *tstrading.Event = nil
	// Get the string representation of the nil event
	actual := ev.String()
	// The expected string representation of a nil event should be "<nil>"
	expected := "<nil>"
	// Check if the string representation of a nil event is "<nil>"
	if actual != expected {
		// If the string representation is not "<nil>", fail the test with an error message
		t.Fatal(tserr.EqualStr(&tserr.EqualStrArgs{Var: "String", Actual: actual, Want: expected}))
	}
}

// TestEventStringInvalidText checks formatting when the header or a row is rejected.
func TestEventStringInvalidText(t *testing.T) {
	// Use a fixed offset to verify that a rejected row does not hide a valid timestamp.
	stamp := time.Date(2026, 7, 5, 8, 30, 0, 0, time.FixedZone("UTC+02", 2*60*60))
	// Cover both an invalid header and an invalid row.
	for _, tc := range []struct {
		name  string          // The subtest name.
		event tstrading.Event // The event to format.
		want  string          // The text that must remain visible.
	}{
		{"invalid header", tstrading.Event{Name: "bad\x00header", Time: stamp}, "<error>"},
		{"invalid row", tstrading.Event{Name: "Release", Time: stamp, Source: "bad\x00source"}, "2026-07-05T08:30:00+02:00"},
	} {
		// Check each rendering independently.
		t.Run(tc.name, func(t *testing.T) {
			// Render the event through its public display API.
			got := tc.event.String()
			// Require the expected text and reject the invalid row label.
			if !strings.Contains(got, tc.want) || strings.Contains(got, "Source") {
				// Include the rendering to show what was retained.
				t.Errorf("String() = %q, want text %q and no Source row", got, tc.want)
			}
		})
	}
}

// TestNearEqual checks identity, time, precision, and optional measurement comparison.
func TestNearEqual(t *testing.T) {
	// Express the same instant in another offset.
	shifted := evNfp.Time.In(time.FixedZone("UTC+02", 2*60*60))
	// Use an exactly representable half-unit boundary at precision zero.
	for _, tc := range []struct {
		name   string   // The subtest name.
		actual *float64 // The substituted actual value.
		want   bool     // Whether the events should compare equal.
	}{
		{"equal values", lpstats.PtrFloat(200.0), true},
		{"exactly at tolerance", lpstats.PtrFloat(200.5), true},
		{"missing actual", nil, false},
		{"outside tolerance", lpstats.PtrFloat(200.75), false},
	} {
		// Run each comparison independently.
		t.Run(tc.name, func(t *testing.T) {
			// Copy the fixture before substituting comparison fields.
			other := *evNfp
			// Give the copy a different database ID.
			other.ID = 99
			// Give the copy a different source UID.
			other.ExternalUID = "different"
			// Retain the same instant with another offset.
			other.Time = shifted
			// Replace the pointer without changing its original target.
			other.Actual = tc.actual
			// Compare both directions to verify symmetry.
			forward, reverse := evNfp.NearEqual(&other), other.NearEqual(evNfp)
			// Check both results against the same expectation.
			if forward != tc.want || reverse != tc.want {
				// Report which direction differed from the expectation.
				t.Errorf("NearEqual() forward = %t, reverse = %t; want %t in both directions", forward, reverse, tc.want)
			}
		})
	}
}

// TestNearEqualNil1 checks that a nil event never compares equal.
func TestNearEqualNil1(t *testing.T) {
	// Define a sample event for testing purposes
	ev1 := evNfp
	// Define a nil event for testing purposes
	var ev2 *tstrading.Event = nil
	// Define another nil event for testing purposes
	var ev3 *tstrading.Event = nil
	// Check if the events are nearly equal
	if ev1.NearEqual(ev2) {
		// If the events are nearly equal, fail the test with an error message
		t.Fatal(tserr.NotEqual(&tserr.NotEqualArgs{X: ev1.String(), Y: "nil"}))
	}
	// Check if the events are nearly equal
	if ev2.NearEqual(ev1) {
		// If the events are nearly equal, fail the test with an error message
		t.Fatal(tserr.NotEqual(&tserr.NotEqualArgs{X: "nil", Y: ev1.String()}))
	}
	// Check if the events are nearly equal
	if ev2.NearEqual(ev3) {
		// If the events are nearly equal, fail the test with an error message
		t.Fatal(tserr.NotEqual(&tserr.NotEqualArgs{X: "nil", Y: "nil"}))
	}
}

// TestGenerateDocID tests the GenerateDocID method of the Event struct by comparing the document IDs
// of the sample events to a golden file.
func TestGenerateDocID(t *testing.T) {
	// Create a strings.Builder to build the document IDs for the sample events
	b := strings.Builder{}
	// Iterate over each event in the sample events slice and append its document ID to the builder
	for _, ev := range evs {
		docID, err := ev.GenerateDocID()
		if err != nil {
			t.Fatal(tserr.Op(&tserr.OpArgs{Op: "GenerateDocID", Fn: ev.Name, Err: err}))
		}
		b.WriteString(docID)
		b.WriteRune(',')
	}
	// Compare the document IDs to a golden file using the EvalGoldenFile function from the tsfio package,
	// and if there is an error, fail the test with the error message
	if e := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: "docid", Data: b.String()}); e != nil {
		t.Fatal(e)
	}
}

// TestGenerateDocIDEncoding checks the exact key format for ambiguous and non-ASCII fields.
func TestGenerateDocIDEncoding(t *testing.T) {
	// Use a fixed whole-second timestamp for fallback keys.
	stamp := time.Date(2026, 7, 5, 8, 30, 0, 0, time.UTC)
	// Include both sides of each former delimiter collision and check byte counts.
	for _, tc := range []struct {
		name  string          // The subtest name.
		event tstrading.Event // The input to GenerateDocID.
		key   string          // The expected bytes before hashing.
	}{
		{"UID contains delimiter", tstrading.Event{ExternalUID: "vendor|123", Source: "feed"}, "tstrading:docid:v2:uid:10:vendor|1234:feed"},
		{"source contains delimiter", tstrading.Event{ExternalUID: "vendor", Source: "123|feed"}, "tstrading:docid:v2:uid:6:vendor8:123|feed"},
		{"country contains delimiter", tstrading.Event{Time: stamp, Country: "US|GDP", Name: "Growth"}, "tstrading:docid:v2:fallback:20:2026-07-05T08:30:00Z6:US|GDP6:Growth"},
		{"name contains delimiter", tstrading.Event{Time: stamp, Country: "US", Name: "GDP|Growth"}, "tstrading:docid:v2:fallback:20:2026-07-05T08:30:00Z2:US10:GDP|Growth"},
		{"Unicode UID and empty source", tstrading.Event{ExternalUID: "é:日"}, "tstrading:docid:v2:uid:6:é:日0:"},
		{"empty country and Unicode name", tstrading.Event{Time: stamp, Name: "日"}, "tstrading:docid:v2:fallback:20:2026-07-05T08:30:00Z0:3:日"},
	} {
		// Check each input independently through the public API.
		t.Run(tc.name, func(t *testing.T) {
			// Hash the explicit key without relying on the production encoder.
			hash := sha256.Sum256([]byte(tc.key))
			// Format the expected digest in lowercase hex.
			want := hex.EncodeToString(hash[:])
			// Generate the actual document ID.
			got, err := tc.event.GenerateDocID()
			// Stop if the event could not be hashed.
			if err != nil {
				// Report the unexpected operation error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "GenerateDocID", Err: err}))
			}
			// Check that the event hashed to its specific expected digest.
			if got != want {
				// Report the mismatch against the independent vector.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "DocID", Actual: got, Want: want}))
			}
		})
	}
}

// TestGenerateDocIDIdentity checks which event changes affect each document ID scheme.
func TestGenerateDocIDIdentity(t *testing.T) {
	// Use timestamp variations that distinguish UTC normalization from second truncation.
	stamp := evNfp.Time
	// Keep the same instant while changing its offset.
	shifted := stamp.In(time.FixedZone("UTC+02", 2*60*60))
	// Exercise both key formats with the same base fields.
	for _, tc := range []struct {
		name   string    // The subtest name.
		uid    string    // The external UID, if present.
		time   time.Time // The modified event time.
		source string    // The modified event source.
		same   bool      // Whether the ID should remain unchanged.
	}{
		{"UID survives rescheduling", "uid", stamp.Add(time.Hour), evNfp.Source, true},
		{"UID is scoped to source", "uid", stamp, "other source", false},
		{"fallback uses UTC", "", shifted, evNfp.Source, true},
		{"fallback ignores fractional seconds", "", stamp.Add(time.Nanosecond), evNfp.Source, true},
		{"fallback uses whole seconds", "", stamp.Add(time.Second), evNfp.Source, false},
	} {
		// Compare the original and changed key for this case.
		t.Run(tc.name, func(t *testing.T) {
			// Copy the fixture to avoid altering the golden test inputs.
			original := *evNfp
			// Choose the identity scheme for this case.
			original.ExternalUID = tc.uid
			// Generate the original ID.
			before, err := original.GenerateDocID()
			// Stop if the original ID cannot be generated.
			if err != nil {
				// Report the unexpected error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "original GenerateDocID", Err: err}))
			}
			// Change the fields under test.
			original.Time, original.Source = tc.time, tc.source
			// Generate the ID with the changed fields.
			after, err := original.GenerateDocID()
			// Stop if the changed ID cannot be generated.
			if err != nil {
				// Report the unexpected error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "changed GenerateDocID", Err: err}))
			}
			// Compare the two digests according to the key contract.
			if (before == after) != tc.same {
				// Report both digests for an unexpected comparison.
				t.Errorf("GenerateDocID() before = %q, after = %q; want equality %t", before, after, tc.same)
			}
		})
	}
}

// TestGenerateDocIDNil checks the empty ID and error for a nil event.
func TestGenerateDocIDNil(t *testing.T) {
	// Create a nil event
	var ev *tstrading.Event = nil
	// Get the document ID of the nil event
	docID, err := ev.GenerateDocID()
	// The expected document ID for a nil event should be an empty string
	expected := ""
	// Check if the document ID of a nil event is an empty string
	if docID != expected {
		// If the document ID is not an empty string, fail the test with an error message
		t.Fatal(tserr.EqualStr(&tserr.EqualStrArgs{Var: "DocID", Actual: docID, Want: expected}))
	}
	// Check if the error is nil
	if err == nil {
		// If the error is not nil, fail the test with an error message
		t.Fatal(tserr.NilFailed("GenerateDocID"))
	}
}

// TestNewPeriodForDate checks inclusive UTC bounds for the input's calendar date.
func TestNewPeriodForDate(t *testing.T) {
	// Test a leap day and offsets whose UTC instants fall on adjacent dates.
	for _, tc := range []struct {
		name string    // The subtest name.
		date time.Time // The time whose local date determines the period.
		from time.Time // The expected inclusive UTC start.
		to   time.Time // The expected inclusive UTC end.
	}{
		{"UTC leap day", time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC),
			time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC), time.Date(2024, 2, 29, 23, 59, 59, 999999999, time.UTC)},
		{"positive offset", time.Date(2026, 1, 1, 1, 0, 0, 0, time.FixedZone("UTC+02", 2*60*60)),
			time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 1, 23, 59, 59, 999999999, time.UTC)},
		{"negative offset", time.Date(2026, 12, 31, 23, 0, 0, 0, time.FixedZone("UTC-02", -2*60*60)),
			time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 31, 23, 59, 59, 999999999, time.UTC)},
	} {
		// Check each input date independently.
		t.Run(tc.name, func(t *testing.T) {
			// Construct the period from the fixed input.
			got := tstrading.NewPeriodForDate(tc.date)
			// Compare both instants and their location using time.Time's equality operator.
			if got == nil || got.From != tc.from || got.To != tc.to {
				// Report the complete range if either bound differs.
				t.Errorf("NewPeriodForDate(%v) = %+v, want %+v", tc.date, got, &tstrading.Period{From: tc.from, To: tc.to})
			}
		})
	}
}
