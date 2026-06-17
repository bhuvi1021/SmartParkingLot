---
name: test-parking-engine
description: Invoke the Smart Parking Lot billing engine with EntryTime, ExitTime, VehicleType, and LoyaltyTier, then return the computed decision and policy evaluations. Use when the user asks to test fare output for specific session inputs.
disable-model-invocation: true
---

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
