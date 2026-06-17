package pricing

import (
	"testing"
	"time"

	"smartparkinglot/internal/domain"
)

func TestNightOwlPolicyEvaluate(t *testing.T) {
	loc := time.UTC
	policy := NewNightOwlPolicy()

	testCases := []struct {
		name      string
		session   domain.ParkingSession
		wantApply bool
		wantCents int64
	}{
		{
			name: "valid night owl no discount car",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 5, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: true,
			wantCents: 800,
		},
		{
			name: "valid night owl with platinum discount",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 23, 59, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 10, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierPlatinum,
			},
			// 800 * 0.7 = 560
			wantApply: true,
			wantCents: 560,
		},
		{
			name: "valid night owl motorcycle silver discount",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 19, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 30, 0, 0, loc),
				VehicleType: domain.VehicleTypeMotorcycle,
				LoyaltyTier: domain.LoyaltyTierSilver,
			},
			// 800 * 0.9 = 720; motorcycle 0.8x => 576
			wantApply: true,
			wantCents: 576,
		},
		{
			name: "entry before window invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 17, 59, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "exit before window invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 4, 59, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "exit after window invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 10, 1, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "not next day invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 30, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "same day invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 22, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "duration above 18 hours invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 12, 1, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "exactly 18 hours can still fail by exit window",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 12, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "invalid session returns not applicable",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 29, 7, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := policy.Evaluate(tc.session)
			if got.IsApplicable != tc.wantApply {
				t.Fatalf("expected applicable=%v, got %v", tc.wantApply, got.IsApplicable)
			}
			if got.FinalFare.Cents() != tc.wantCents {
				t.Fatalf("expected cents=%d, got %d", tc.wantCents, got.FinalFare.Cents())
			}
			if got.PolicyName != NightOwlPolicyName {
				t.Fatalf("expected policy name=%s, got %s", NightOwlPolicyName, got.PolicyName)
			}
			if !tc.wantApply && got.ReasonInvalid == "" {
				t.Fatalf("expected invalid reason for non-applicable case")
			}
		})
	}
}

func TestIsNextConsecutiveDay(t *testing.T) {
	loc := time.UTC

	testCases := []struct {
		name      string
		entryTime time.Time
		exitTime  time.Time
		expect    bool
	}{
		{
			name:      "exact next day true",
			entryTime: time.Date(2026, 5, 28, 23, 0, 0, 0, loc),
			exitTime:  time.Date(2026, 5, 29, 1, 0, 0, 0, loc),
			expect:    true,
		},
		{
			name:      "same day false",
			entryTime: time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
			exitTime:  time.Date(2026, 5, 28, 23, 0, 0, 0, loc),
			expect:    false,
		},
		{
			name:      "two days later false",
			entryTime: time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
			exitTime:  time.Date(2026, 5, 30, 5, 0, 0, 0, loc),
			expect:    false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := isNextConsecutiveDay(tc.entryTime, tc.exitTime)
			if got != tc.expect {
				t.Fatalf("expected %v, got %v", tc.expect, got)
			}
		})
	}
}

func TestNightOwlPolicyNegativeScenarios(t *testing.T) {
	loc := time.UTC
	policy := NewNightOwlPolicy()

	testCases := []struct {
		name            string
		session         domain.ParkingSession
		wantApply       bool
		expectReasonMsg string
	}{
		{
			name: "invalid session exit before entry",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 5, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "exit time must be after entry time",
		},
		{
			name: "invalid session exit equal to entry",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "exit time must be after entry time",
		},
		{
			name: "invalid vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 20, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("TRUCK"),
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "unsupported vehicle type",
		},
		{
			name: "invalid loyalty tier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 20, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTier("DIAMOND"),
			},
			wantApply:       false,
			expectReasonMsg: "unsupported loyalty tier",
		},
		{
			name: "entry window not met one minute too early",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 17, 59, 59, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet night owl conditions",
		},
		{
			name: "entry window not met one minute too late (midnight boundary)",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 29, 0, 0, 1, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet night owl conditions",
		},
		{
			name: "exit window not met one minute too early",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 20, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 4, 59, 59, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet night owl conditions",
		},
		{
			name: "exit window not met one minute too late",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 20, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 10, 0, 1, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet night owl conditions",
		},
		{
			name: "duration exceeds 18 hours by one minute",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 12, 0, 1, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet night owl conditions",
		},
		{
			name: "same calendar day invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 20, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 23, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet night owl conditions",
		},
		{
			name: "two days later instead of next day",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 20, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 30, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet night owl conditions",
		},
		{
			name: "entry at exact 11:59 PM boundary valid but exit outside window",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 23, 59, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 10, 1, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet night owl conditions",
		},
		{
			name: "entry before 6 PM with next day exit in window",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 17, 59, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 8, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet night owl conditions",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := policy.Evaluate(tc.session)

			if got.IsApplicable != tc.wantApply {
				t.Fatalf("expected applicable=%v, got %v", tc.wantApply, got.IsApplicable)
			}

			if !tc.wantApply {
				if got.ReasonInvalid == "" {
					t.Fatalf("expected reason for non-applicable result, got empty")
				}
				if !contains(got.ReasonInvalid, tc.expectReasonMsg) {
					t.Fatalf("expected reason containing %q, got %q", tc.expectReasonMsg, got.ReasonInvalid)
				}
			}

			if got.PolicyName != NightOwlPolicyName {
				t.Fatalf("expected policy name %s, got %s", NightOwlPolicyName, got.PolicyName)
			}

			if tc.wantApply && got.FinalFare.Cents() < 0 {
				t.Fatalf("expected non-negative fare for applicable result")
			}
		})
	}
}

func TestNightOwlPolicyErrorHandling(t *testing.T) {
	loc := time.UTC
	policy := NewNightOwlPolicy()

	testCases := []struct {
		name               string
		session            domain.ParkingSession
		wantApply          bool
		expectReasonMsg    string
		errorSourceChecker string // indicates which error source we're testing
	}{
		{
			name: "error from ApplyLoyaltyDiscount with invalid loyalty tier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 20, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTier("INVALID_TIER"),
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported loyalty tier",
			errorSourceChecker: "loyalty",
		},
		{
			name: "error from ApplyLoyaltyDiscount with custom invalid tier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 21, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 7, 30, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTier("BRONZE"),
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported loyalty tier",
			errorSourceChecker: "loyalty",
		},
		{
			name: "error from ApplyVehicleMultiplier with invalid vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 20, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 6, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("TRUCK"),
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "error from ApplyVehicleMultiplier with custom invalid vehicle",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 19, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 5, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("BICYCLE"),
				LoyaltyTier: domain.LoyaltyTierGold,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "error from ApplyVehicleMultiplier with empty vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 22, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 8, 0, 0, 0, loc),
				VehicleType: domain.VehicleType(""),
				LoyaltyTier: domain.LoyaltyTierSilver,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "error from ApplyLoyaltyDiscount with empty loyalty tier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 18, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 5, 30, 0, 0, loc),
				VehicleType: domain.VehicleTypeBus,
				LoyaltyTier: domain.LoyaltyTier(""),
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported loyalty tier",
			errorSourceChecker: "loyalty",
		},
		{
			name: "both valid applicability but invalid vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 23, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 9, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("SCOOTER"),
				LoyaltyTier: domain.LoyaltyTierPlatinum,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "both valid applicability but invalid loyalty tier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 19, 45, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 7, 45, 0, 0, loc),
				VehicleType: domain.VehicleTypeMotorcycle,
				LoyaltyTier: domain.LoyaltyTier("VVIP"),
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported loyalty tier",
			errorSourceChecker: "loyalty",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := policy.Evaluate(tc.session)

			// Verify it's not applicable
			if got.IsApplicable != tc.wantApply {
				t.Fatalf("expected applicable=%v, got %v", tc.wantApply, got.IsApplicable)
			}

			// Verify policy name is correct
			if got.PolicyName != NightOwlPolicyName {
				t.Fatalf("expected policy name %s, got %s", NightOwlPolicyName, got.PolicyName)
			}

			// Verify final fare is 0 for non-applicable
			if !tc.wantApply && got.FinalFare.Cents() != 0 {
				t.Fatalf("expected fare=0 for non-applicable, got %d", got.FinalFare.Cents())
			}

			// Verify error reason is populated and contains expected message
			if !tc.wantApply {
				if got.ReasonInvalid == "" {
					t.Fatalf("expected reason for error scenario, got empty string")
				}
				if !contains(got.ReasonInvalid, tc.expectReasonMsg) {
					t.Fatalf("expected reason containing %q, got %q", tc.expectReasonMsg, got.ReasonInvalid)
				}
			}

			// Additional verification: ensure error source is from the right place
			if tc.errorSourceChecker == "loyalty" {
				if !contains(got.ReasonInvalid, "loyalty") {
					t.Fatalf("expected loyalty-related error message, got %q", got.ReasonInvalid)
				}
			}
			if tc.errorSourceChecker == "vehicle" {
				if !contains(got.ReasonInvalid, "vehicle") {
					t.Fatalf("expected vehicle-related error message, got %q", got.ReasonInvalid)
				}
			}
		})
	}
}
