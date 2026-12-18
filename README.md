# tstrading

[![Go Reference](https://pkg.go.dev/badge/github.com/thorsphere/tstrading.svg)](https://pkg.go.dev/github.com/thorsphere/tstrading)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/thorsphere/tstrading)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/thorsphere/tstrading)
![GitHub Top Language](https://img.shields.io/github/languages/top/thorsphere/tstrading)
[![CodeFactor](https://www.codefactor.io/repository/github/thorsphere/tstrading/badge)](https://www.codefactor.io/repository/github/thorsphere/tstrading)
![OSS Lifecycle](https://img.shields.io/osslifecycle/thorsphere/tstrading)

A Go library for modeling economic calendar events, market impact levels, and date ranges. Use it to format events for display, compare event updates, and generate deterministic document IDs.

## Quick start

From your Go module, use a toolchain that meets the minimum version in [`go.mod`](go.mod), then run:

```sh
go get github.com/thorsphere/tstrading
```

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/thorsphere/tstrading"
)

func main() {
    event := tstrading.Event{
        ExternalUID: "jobs-2026-07",
        Name:        "Non-Farm Payrolls",
        Time:        time.Date(2026, time.July, 2, 12, 30, 0, 0, time.UTC),
        Country:     "US",
        Impact:      tstrading.ImpactHigh,
        Source:      "example-feed",
    }

    id, err := event.GenerateDocID()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(id)
    fmt.Println(&event)
}
```

## Types

### `Event`

Represents a single economic calendar event.

```go
type Event struct {
    ID          int64       `json:"id"`
    ExternalUID string      `json:"external_uid"`
    Name        string      `json:"name"`
    Description string      `json:"description"`
    Time        time.Time   `json:"time"`
    Country     string      `json:"country"`
    Currency    *string     `json:"currency"`
    Actual      *float64    `json:"actual"`
    Estimate    *float64    `json:"estimate"`
    Previous    *float64    `json:"previous"`
    Unit        *string     `json:"unit"`
    Precision   int         `json:"precision"`
    Change      *float64    `json:"change"`
    ChangePct   *float64    `json:"change_pct"`
    Surprise    *float64    `json:"surprise"`
    SurprisePct *float64    `json:"surprise_pct"`
    Impact      ImpactLevel `json:"impact"`
    Source      string      `json:"source"`
}
```

**Key methods:**

- `String() string` returns a formatted table, or `"<nil>"` for a nil receiver. It preserves the timestamp's offset, omits nil numeric rows, and displays percentages with one decimal place.
- `NearEqual(other *Event) bool` ignores `ID` and `ExternalUID`, compares timestamps by instant, and returns `false` if either event is nil. Float pointers are compared with a tolerance of half a unit at the event's `Precision`; `Unit` and `Currency` are compared safely even when nil.
- `GenerateDocID() (string, error)` returns a lowercase SHA-256 hex digest, or an error for a nil receiver. When `ExternalUID` is set, the key starts with `tstrading:docid:v1:uid:` and uses `ExternalUID` and `Source`, so rescheduling does not change the ID as long as both stay the same. Otherwise, the key starts with `tstrading:docid:v1:fallback:` and uses `Time` (UTC, whole seconds), `Country`, and `Name`, so rescheduling to a different second changes the ID. Each field is encoded as its decimal byte length, a colon, and its raw bytes. Treat changes to the key format as a migration if you persist these IDs.

In JSON, nil pointer fields are encoded as `null`, and `Impact` is encoded as a number rather than a display label.

### `Period`

A time span defined by `From` and `To`.

```go
type Period struct {
    From time.Time
    To   time.Time
}
```

**Constructor:**

- `NewPeriodForDate(date time.Time) *Period` uses the calendar date in `date`'s location, then returns inclusive UTC bounds for that same date: `00:00:00` through `23:59:59.999999999`. For example, July 2 at `00:30` in UTC+02:00 yields July 2 UTC bounds, even though the input instant falls on July 1 in UTC.

### `ImpactLevel`

An integer‑based enum representing the expected market impact of an economic event.

```go
type ImpactLevel int

const (
    ImpactUnknown ImpactLevel = iota // default zero value – used when impact is not set or unrecognised
    ImpactLow                        // 1
    ImpactMedium                     // 2
    ImpactHigh                       // 3
)
```

`ImpactLevel` implements the `fmt.Stringer` interface:

- `ImpactLow` → `"low"`
- `ImpactMedium` → `"medium"`
- `ImpactHigh` → `"high"`
- `ImpactUnknown` (or any invalid value) → `"unknown"`

## Dependencies

- [`tstable`](https://github.com/thorsphere/tstable) – table formatting used by `Event.String()`
- [`tserr`](https://github.com/thorsphere/tserr) – error and test helpers
- [`lpstats`](https://github.com/thorsphere/lpstats) – float pointer comparison, formatting, and string pointer utilities

## Documentation & Resources

- [Go Package Documentation](https://pkg.go.dev/github.com/thorsphere/tstrading) — Complete API reference
- [Open Source Insights](https://deps.dev/go/github.com%2Fthorsphere%2Ftstrading) — Dependency analysis

## ⚖️ License & Commercial Usage

Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)

This project is publicly available under the [PolyForm Noncommercial License 1.0.0](LICENSE.md) (`PolyForm-Noncommercial-1.0.0`). That license permits noncommercial purposes and certain uses by qualifying organizations. If your intended use is not permitted by the public license, contact thorsphere for a separate license.

### 💼 Commercial Licensing & Inquiries

To purchase a commercial license or discuss custom terms, please reach out directly:

- 📩 **Contact:** business at thorsphere dot com
- 💬 **Response Time:** Usually within a couple of business days.

*Please include your company name and a brief overview of your use case so I can provide the right licensing details.*
