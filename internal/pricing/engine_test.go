package pricing

import (
	"errors"
	"testing"
	"time"

	"smartparkinglot/internal/domain"
)

func TestEngineCalculateChoosesMinimumApplicableFare(t *testing.T) {
	engine := NewDefaultEngine()
	loc := time.UTC

	// This satisfies Standard and Early Bird on weekday; engine must choose minimum.
	session := domain.ParkingSession{
		EntryTime:   time.Date(2026, 5, 28, 6, 30, 0, 0, loc),
		ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
		VehicleType: domain.VehicleTypeCar,
		LoyaltyTier: domain.LoyaltyTierNone,
	}

	decision, err := engine.Calculate(session)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if decision.ChosenPolicyName != EarlyBirdPolicyName {
		t.Fatalf("expected chosen policy %s, got %s", EarlyBirdPolicyName, decision.ChosenPolicyName)
	}

	if decision.FinalFare.Cents() != 1500 {
		t.Fatalf("expected final fare 1500, got %d", decision.FinalFare.Cents())
	}

	if len(decision.Evaluations) != 3 {
		t.Fatalf("expected 3 evaluations, got %d", len(decision.Evaluations))
	}
}

func TestEngineCalculateEnforcesLongStayRule(t *testing.T) {
	engine := NewDefaultEngine()
	loc := time.UTC

	session := domain.ParkingSession{
		EntryTime:   time.Date(2026, 5, 28, 8, 0, 0, 0, loc),
		ExitTime:    time.Date(2026, 5, 29, 8, 1, 0, 0, loc), // 24h + 1m
		VehicleType: domain.VehicleTypeCar,
		LoyaltyTier: domain.LoyaltyTierGold,
	}

	decision, err := engine.Calculate(session)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if decision.ChosenPolicyName != StandardHourlyPolicyName {
		t.Fatalf("expected chosen policy %s, got %s", StandardHourlyPolicyName, decision.ChosenPolicyName)
	}

	if len(decision.Evaluations) != 3 {
		t.Fatalf("expected 3 evaluations, got %d", len(decision.Evaluations))
	}

	for _, eval := range decision.Evaluations {
		if eval.PolicyName == EarlyBirdPolicyName || eval.PolicyName == NightOwlPolicyName {
			if eval.IsApplicable {
				t.Fatalf("expected %s to be blocked for >24h", eval.PolicyName)
			}
			if eval.ReasonInvalid == "" {
				t.Fatalf("expected invalid reason for %s", eval.PolicyName)
			}
		}
	}
}

func TestEngineCalculateReturnsErrorWhenNoPolicies(t *testing.T) {
	engine := NewEngine()
	loc := time.UTC

	session := domain.ParkingSession{
		EntryTime:   time.Date(2026, 5, 28, 8, 0, 0, 0, loc),
		ExitTime:    time.Date(2026, 5, 28, 10, 0, 0, 0, loc),
		VehicleType: domain.VehicleTypeCar,
		LoyaltyTier: domain.LoyaltyTierNone,
	}

	_, err := engine.Calculate(session)
	if !errors.Is(err, ErrNoPoliciesConfigured) {
		t.Fatalf("expected ErrNoPoliciesConfigured, got %v", err)
	}
}

func TestEngineCalculateReturnsErrorForInvalidSession(t *testing.T) {
	engine := NewDefaultEngine()
	loc := time.UTC

	session := domain.ParkingSession{
		EntryTime:   time.Date(2026, 5, 28, 10, 0, 0, 0, loc),
		ExitTime:    time.Date(2026, 5, 28, 9, 0, 0, 0, loc),
		VehicleType: domain.VehicleTypeCar,
		LoyaltyTier: domain.LoyaltyTierNone,
	}

	_, err := engine.Calculate(session)
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestMinApplicableResult(t *testing.T) {
	results := []PolicyResult{
		NotApplicableResult("P1", "n/a"),
		ApplicableResult("P2", domain.MustMoneyFromCents(700)),
		ApplicableResult("P3", domain.MustMoneyFromCents(650)),
	}

	best, ok := minApplicableResult(results)
	if !ok {
		t.Fatalf("expected applicable result")
	}
	if best.PolicyName != "P3" {
		t.Fatalf("expected P3, got %s", best.PolicyName)
	}
	if best.FinalFare.Cents() != 650 {
		t.Fatalf("expected 650, got %d", best.FinalFare.Cents())
	}
}

func TestMinApplicableResultTieBreaksByPolicyName(t *testing.T) {
	results := []PolicyResult{
		ApplicableResult("StandardHourly", domain.MustMoneyFromCents(1000)),
		ApplicableResult("EarlyBird", domain.MustMoneyFromCents(1000)),
	}

	best, ok := minApplicableResult(results)
	if !ok {
		t.Fatalf("expected applicable result")
	}
	if best.PolicyName != "EarlyBird" {
		t.Fatalf("expected EarlyBird tie-break winner, got %s", best.PolicyName)
	}
}

type alwaysNotApplicablePolicy struct {
	name string
}

func (p alwaysNotApplicablePolicy) Name() string {
	return p.name
}

func (p alwaysNotApplicablePolicy) Evaluate(_ domain.ParkingSession) PolicyResult {
	return NotApplicableResult(p.name, "forced invalid")
}

func TestEngineCalculateReturnsNoApplicablePolicyError(t *testing.T) {
	engine := NewEngine(alwaysNotApplicablePolicy{name: "NeverApplies"})
	loc := time.UTC

	session := domain.ParkingSession{
		EntryTime:   time.Date(2026, 5, 28, 10, 0, 0, 0, loc),
		ExitTime:    time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
		VehicleType: domain.VehicleTypeCar,
		LoyaltyTier: domain.LoyaltyTierNone,
	}

	decision, err := engine.Calculate(session)
	if !errors.Is(err, ErrNoApplicablePolicy) {
		t.Fatalf("expected ErrNoApplicablePolicy, got %v", err)
	}
	if len(decision.Evaluations) != 1 {
		t.Fatalf("expected 1 evaluation, got %d", len(decision.Evaluations))
	}
}
