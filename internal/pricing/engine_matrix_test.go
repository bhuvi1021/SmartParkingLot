package pricing

import (
	"testing"
	"time"

	"smartparkinglot/internal/domain"
)

func TestEngineDecisionMatrix(t *testing.T) {
	engine := NewDefaultEngine()
	loc := time.UTC

	testCases := []struct {
		name           string
		session        domain.ParkingSession
		wantPolicyName string
		wantFareCents  int64
	}{
		{
			name: "standard only short non peak",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 11, 45, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantPolicyName: StandardHourlyPolicyName,
			wantFareCents:  500,
		},
		{
			name: "early bird beats standard",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantPolicyName: EarlyBirdPolicyName,
			wantFareCents:  1500,
		},
		{
			name: "night owl valid and cheapest",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 22, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantPolicyName: NightOwlPolicyName,
			wantFareCents:  800,
		},
		{
			name: "night owl with loyalty and multiplier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 22, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeBus,
				LoyaltyTier: domain.LoyaltyTierGold,
			},
			// 800 * 0.8 = 640; bus 2x => 1280
			wantPolicyName: NightOwlPolicyName,
			wantFareCents:  1280,
		},
		{
			name: "long stay blocks special policies",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 8, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 8, 1, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierPlatinum,
			},
			wantPolicyName: StandardHourlyPolicyName,
			wantFareCents:  6300,
		},
		{
			name: "exactly twenty four hours keeps specials evaluable",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantPolicyName: StandardHourlyPolicyName,
			wantFareCents:  5850,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			decision, err := engine.Calculate(tc.session)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if decision.ChosenPolicyName != tc.wantPolicyName {
				t.Fatalf("expected policy %s, got %s", tc.wantPolicyName, decision.ChosenPolicyName)
			}

			if decision.FinalFare.Cents() != tc.wantFareCents {
				t.Fatalf("expected fare %d, got %d", tc.wantFareCents, decision.FinalFare.Cents())
			}

			if len(decision.Evaluations) != 3 {
				t.Fatalf("expected 3 policy evaluations, got %d", len(decision.Evaluations))
			}
		})
	}
}
