# Smart Parking Lot Billing Engine

Golang implementation of a deterministic parking billing engine for the Smart Parking Lot assignment.

## Scope

Implemented:

- Domain modeling for sessions, vehicles, loyalty, spot compatibility, and money (integer cents)
- Pricing policies:
  - Standard Hourly (with weekday peak-window surcharge)
  - Early Bird
  - Night Owl
- Pricing engine that evaluates all valid policies and chooses the minimum fare
- Mandatory edge rule: if stay is longer than 24 hours, Early Bird and Night Owl are invalid
- Table-driven unit tests for boundaries and edge cases

Out of scope:

- Spot inventory/allocation
- Reservation or gate management
- APIs, DB, frameworks

## Project Layout

- `internal/domain`: domain entities and validation
- `internal/timeutils`: deterministic time helpers
- `internal/pricing`: pricing primitives, policies, and orchestration engine

## Core Business Rules

- Rates are car-based, then transformed by vehicle multiplier:
  - Motorcycle: `0.8x`
  - Car: `1.0x`
  - Bus: `2.0x`
- Loyalty discount tiers for flat-rate policies:
  - Silver: `10%`
  - Gold: `20%`
  - Platinum: `30%`
- Standard hourly:
  - Hour 1: `$5`
  - Hour 2: `$3`
  - Hour 3+: `$2`
  - Duration rounds up to the next full hour
  - Weekday peak windows `07:00-10:00` and `16:00-19:00` apply `1.5x` for overlapping segments

## Determinism Notes

- Money uses integer cents only (no floating point).
- Policy engine evaluates all candidates and selects the minimum fare.
- If fares tie, engine breaks ties by policy name lexicographic order for stable behavior.

## Assumptions

- All timestamps are provided in the same timezone context for a given session.
- `entryTime` is inclusive and `exitTime` is exclusive for overlap-style checks.
- Session with `exitTime <= entryTime` is invalid input.
- Hour rounding for Standard policy is always ceiling to next full hour.
- Peak surcharge applies to an hourly segment if there is any strict overlap with a peak window.
- Peak windows are interpreted as half-open ranges:
  - `07:00 <= t < 10:00`
  - `16:00 <= t < 19:00`
- Early Bird windows are inclusive at both ends:
  - Entry `06:00` through `09:00`
  - Exit `15:30` through `19:00`
- Night Owl windows are inclusive at both ends:
  - Entry `18:00` through `23:59`
  - Exit `05:00` through `10:00` on next day
- Early Bird requires same calendar day entry/exit.
- Night Owl requires next consecutive calendar day exit.
- `> 24h` invalidation rule blocks only Early Bird and Night Owl; Standard remains evaluable.
- Exactly `24h` does not trigger special-policy invalidation.
- Loyalty tier `NONE` means no discount.
- Rounding for fractional cent operations (multiplier/discount) is deterministic half-up.
- Single currency USD is assumed; no conversion or localization is implemented.

## Design Decisions

- Chose package-oriented clean design:
  - `domain` for validation/value objects
  - `timeutils` for reusable temporal primitives
  - `pricing` for policies and orchestration
- Used explicit, focused structs instead of deep inheritance or framework-style layering.
- Introduced `PricingPolicy` interface with `Evaluate` returning `PolicyResult` to keep policy composition simple and extensible.
- Standardized invalid policy outcomes using `PolicyResult` (`IsApplicable` + `ReasonInvalid`) for traceability.
- Centralized best-value resolution in engine rather than embedding precedence in policies.
- Enforced mandatory long-stay business rule in engine orchestration (cross-policy concern).
- Added typed engine errors (`ErrNoPoliciesConfigured`, `ErrNoApplicablePolicy`) for predictable caller handling.
- Kept domain money as integer cents and avoided float math everywhere.
- Implemented policy selection tie-breaker by policy name to guarantee stable output independent of registration order.
- Added broad table-driven tests with boundary-focused cases to protect behavior during future refactors.

## Known Non-Goals

- No persistence, external IO, or side effects.
- No parking slot assignment algorithm beyond compatibility checks.
- No CLI/HTTP API layer (engine is provided as pure library code).

## Usage Example

```go
package main

import (
	"fmt"
	"time"

	"smartparkinglot/internal/domain"
	"smartparkinglot/internal/pricing"
)

func main() {
	engine := pricing.NewDefaultEngine()

	session := domain.ParkingSession{
		EntryTime:   time.Date(2026, 5, 28, 6, 30, 0, 0, time.UTC),
		ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, time.UTC),
		VehicleType: domain.VehicleTypeCar,
		LoyaltyTier: domain.LoyaltyTierGold,
	}

	decision, err := engine.Calculate(session)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Policy: %s, Fare: %d cents\n", decision.ChosenPolicyName, decision.FinalFare.Cents())
}
```

## Test

Run all unit tests:

```bash
go test ./...
```

## Quick start / Requirements

Requires Go 1.23+ installed.

Run unit tests:

To run a single test function:

```bash
go test ./internal/pricing -run TestNightOwlPolicyEvaluate -v
```

Run `go vet` and formatting checks:

```bash
go vet ./...
gofmt -w .
```

## Build & Test (detailed)

- Install Go 1.23 or newer.
- Run full test suite:

    ```bash
    go test ./... -v
    ```

- Run package-specific tests:

    ```bash
    go test ./internal/pricing -v
    ```

- Run tests with coverage:

    ```bash
    go test ./... -coverprofile=coverage.out
    go tool cover -html=coverage.out
    ```

- Linting (recommended):

    ```bash
    # install golangci-lint and run
    golangci-lint run ./...
    ```

## Extending the Engine: Adding a Pricing Policy

Policies implement `PricingPolicy`:

```go
type PricingPolicy interface {
    Name() string
    Evaluate(session domain.ParkingSession) PolicyResult
}
```

Template:

```go
type MyPolicy struct{}

func NewMyPolicy() MyPolicy { return MyPolicy{} }

func (p MyPolicy) Name() string { return "MyPolicy" }

func (p MyPolicy) Evaluate(session domain.ParkingSession) PolicyResult {
    if err := session.Validate(); err != nil {
        return NotApplicableResult(p.Name(), err.Error())
    }
    // check applicability
    if <not applicable> {
        return NotApplicableResult(p.Name(), "reason")
    }

    // compute base car fare (domain.Money)
    // apply loyalty discount if relevant: ApplyLoyaltyDiscount(...)
    // apply vehicle multiplier: ApplyVehicleMultiplier(...)
    return ApplicableResult(p.Name(), finalFare)
}
```

Add the policy to the engine:

```go
engine := NewEngine(
    NewStandardHourlyPolicy(),
    NewEarlyBirdPolicy(),
    NewNightOwlPolicy(),
    NewMyPolicy(), // <- added
)
```

Notes:
- Keep policy logic isolated and pure (no side effects).
- Use `PolicyResult` to return applicability and reason for auditability.

## Changing Rates

Rates are currently hard-coded in the policy files under `internal/pricing/`:

- Standard hourly rates: `standard_hourly.go` (500¢, 300¢, 200¢)
- Early Bird flat rate: `early_bird.go` (1500¢)
- Night Owl flat rate: `night_owl.go` (800¢)

If you plan to support dynamic configuration, extract these values into a central config or service (e.g., JSON/YAML or environment-backed config) and inject into policy constructors. For production, prefer a configuration service or feature-flag controlled rollout.

## Time semantics & window inclusivity (clarification)

- All times are `time.Time` values and should be provided in the same timezone / location for a given session.
- The engine uses two different window semantics:
  - Peak-window overlap logic (used by `StandardHourly`) is overlap-based and treats a touch on the boundary as non-overlap (half-open behavior). Example: `06:00–07:00` touching `07:00` does not count as overlapping `07:00–10:00`.
  - Special-policy windows (Early Bird, Night Owl) are validated inclusively for start/end times.
- Practical rule of thumb:
  - For surge/overlap detection, we treat windows as half-open: `[start, end)`.
  - For special-flat-rate windows, we validate inclusively: `start <= t <= end`.
- Note: Timestamps must include seconds and timezone to avoid subtle off-by-one-second cases. Tests run in UTC; production callers should consistently pass times in the same timezone.

## Operational Notes (Logging & Monitoring)

- The engine is a pure library and does not perform logging by default. For production:
  - Log decision `Decision` objects (ChosenPolicyName, FinalFare, and Evaluations) for auditing.
  - Expose metrics:
    - Policy selection counts
    - Average fare by vehicle type
    - Loyalty discount usage rates
  - Example fields to log: session id, entry/exit times, vehicle, loyalty, chosen policy, fare (cents), evaluation reasons.

- Consider adding rate-limiting and input validation at the API/gate level before invoking the engine.

## Contributing

- Run tests and linters before opening PRs:
  - `go test ./...`
  - `gofmt -w .`
  - `golangci-lint run ./...` (if installed)
- Add unit tests for any new policy or change in business rules.
- Keep functions small and pure; avoid package-global mutable state.

## License & Contact

Add your license here (e.g., MIT, Apache 2.0) and contact information. Example:

```
MIT License
Copyright (c) 2026 <Your Name>

Contact: <your-email@company.com>
```

## Versioning / Changelog (suggestion)

Keep a `CHANGELOG.md` with notable changes and follow semantic versioning (vMAJOR.MINOR.PATCH).



# Test Parking Engine

Run the local billing engine for one parking session and return the response.

## Required Inputs

- `EntryTime` in one of:
  - `RFC3339` (example: `2026-05-28T06:30:00Z`)
  - `dd-mm-yyyy hh:mm:ss` (example: `28-05-2026 06:30:00`)
  - `dd-mm-yyyy hh:mm`
  - `yyyy-mm-dd hh:mm:ss`
  - `yyyy-mm-dd hh:mm`
- `ExitTime` in one of the same supported formats
- `VehicleType` as one of: `MOTORCYCLE`, `CAR`, `BUS`
- `LoyaltyTier` as one of: `NONE`, `SILVER`, `GOLD`, `PLATINUM`

## Execute

From repository root, run:

```bash
go run .cursor/skills/test-parking-engine/scripts/run_engine.go --entry "<EntryTime>" --exit "<ExitTime>" --vehicle "<VehicleType>" --loyalty "<LoyaltyTier>"
```

## Response Contract

1. Execute the command exactly once unless input validation fails.
2. Return the parsed JSON response to the user.
3. If command fails, return stderr details and suggest one of the supported time formats.

## Example

```bash
go run .cursor/skills/test-parking-engine/scripts/run_engine.go --entry "2026-05-28T06:30:00Z" --exit "2026-05-28T16:00:00Z" --vehicle "CAR" --loyalty "GOLD"
```

```bash
go run .cursor/skills/test-parking-engine/scripts/run_engine.go --entry "28-05-2026 06:30:00" --exit "28-05-2026 16:00:00" --vehicle "CAR" --loyalty "GOLD"
```

## Timezone Input Examples (RFC3339)

```bash
go run .cursor/skills/test-parking-engine/scripts/run_engine.go --entry "2026-05-28T06:30:00+05:30" --exit "2026-05-28T16:00:00+05:30" --vehicle "CAR" --loyalty "GOLD"
```

```bash
go run .cursor/skills/test-parking-engine/scripts/run_engine.go --entry "2026-05-28T06:30:00-07:00" --exit "2026-05-28T16:00:00-07:00" --vehicle "MOTORCYCLE" --loyalty "SILVER"
```

```bash
go run .cursor/skills/test-parking-engine/scripts/run_engine.go --entry "2026-05-28T23:30:00+02:00" --exit "2026-05-29T07:15:00+09:00" --vehicle "BUS" --loyalty "NONE"
```
