package pricing

import (
	"testing"

	"smartparkinglot/internal/domain"
)

func TestApplyVehicleMultiplier(t *testing.T) {
	base := domain.MustMoneyFromCents(1500)

	testCases := []struct {
		name      string
		vehicle   domain.VehicleType
		wantCents int64
		expectErr bool
	}{
		{name: "car keeps base", vehicle: domain.VehicleTypeCar, wantCents: 1500, expectErr: false},
		{name: "motorcycle gets 0.8x", vehicle: domain.VehicleTypeMotorcycle, wantCents: 1200, expectErr: false},
		{name: "bus gets 2x", vehicle: domain.VehicleTypeBus, wantCents: 3000, expectErr: false},
		{name: "invalid vehicle", vehicle: domain.VehicleType("TRUCK"), wantCents: 0, expectErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ApplyVehicleMultiplier(base, tc.vehicle)
			if (err != nil) != tc.expectErr {
				t.Fatalf("expected error=%v, got err=%v", tc.expectErr, err)
			}

			if !tc.expectErr && got.Cents() != tc.wantCents {
				t.Fatalf("expected cents=%d, got %d", tc.wantCents, got.Cents())
			}
		})
	}
}

func TestApplyLoyaltyDiscount(t *testing.T) {
	base := domain.MustMoneyFromCents(1500)

	testCases := []struct {
		name      string
		tier      domain.LoyaltyTier
		wantCents int64
		expectErr bool
	}{
		{name: "none no discount", tier: domain.LoyaltyTierNone, wantCents: 1500, expectErr: false},
		{name: "silver 10 percent", tier: domain.LoyaltyTierSilver, wantCents: 1350, expectErr: false},
		{name: "gold 20 percent", tier: domain.LoyaltyTierGold, wantCents: 1200, expectErr: false},
		{name: "platinum 30 percent", tier: domain.LoyaltyTierPlatinum, wantCents: 1050, expectErr: false},
		{name: "invalid tier", tier: domain.LoyaltyTier("DIAMOND"), wantCents: 0, expectErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ApplyLoyaltyDiscount(base, tc.tier)
			if (err != nil) != tc.expectErr {
				t.Fatalf("expected error=%v, got err=%v", tc.expectErr, err)
			}

			if !tc.expectErr && got.Cents() != tc.wantCents {
				t.Fatalf("expected cents=%d, got %d", tc.wantCents, got.Cents())
			}
		})
	}
}

func TestMultiplyByFractionRoundsHalfUp(t *testing.T) {
	testCases := []struct {
		name      string
		cents     int64
		numerator int64
		denom     int64
		wantCents int64
	}{
		{name: "exact division", cents: 1000, numerator: 8, denom: 10, wantCents: 800},
		{name: "round up half case", cents: 1, numerator: 1, denom: 2, wantCents: 1},
		{name: "round down below half", cents: 1, numerator: 1, denom: 3, wantCents: 0},
		{name: "round up above half", cents: 2, numerator: 1, denom: 3, wantCents: 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := multiplyByFraction(domain.Money(tc.cents), tc.numerator, tc.denom)
			if got.Cents() != tc.wantCents {
				t.Fatalf("expected cents=%d, got %d", tc.wantCents, got.Cents())
			}
		})
	}
}

func TestPolicyResultFactories(t *testing.T) {
	applicable := ApplicableResult("StandardHourly", domain.MustMoneyFromCents(1100))
	if !applicable.IsApplicable {
		t.Fatalf("expected applicable result")
	}
	if applicable.PolicyName != "StandardHourly" {
		t.Fatalf("unexpected policy name: %s", applicable.PolicyName)
	}
	if applicable.FinalFare.Cents() != 1100 {
		t.Fatalf("unexpected final fare: %d", applicable.FinalFare.Cents())
	}
	if applicable.ReasonInvalid != "" {
		t.Fatalf("expected empty invalid reason")
	}

	notApplicable := NotApplicableResult("EarlyBird", "outside entry window")
	if notApplicable.IsApplicable {
		t.Fatalf("expected non-applicable result")
	}
	if notApplicable.PolicyName != "EarlyBird" {
		t.Fatalf("unexpected policy name: %s", notApplicable.PolicyName)
	}
	if notApplicable.FinalFare.Cents() != 0 {
		t.Fatalf("expected zero fare, got: %d", notApplicable.FinalFare.Cents())
	}
	if notApplicable.ReasonInvalid == "" {
		t.Fatalf("expected invalid reason")
	}
}

// contains is a helper function to check if a string contains a substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
