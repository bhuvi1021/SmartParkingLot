package pricing

import (
	"testing"
	"time"

	"smartparkinglot/internal/domain"
)

func TestEarlyBirdPolicyEvaluate(t *testing.T) {
	loc := time.UTC
	policy := NewEarlyBirdPolicy()

	testCases := []struct {
		name      string
		session   domain.ParkingSession
		wantApply bool
		wantCents int64
	}{
		{
			name: "valid early bird no discount car",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 15, 30, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: true,
			wantCents: 1500,
		},
		{
			name: "valid early bird with gold discount",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 8, 59, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierGold,
			},
			// 1500 * 0.8
			wantApply: true,
			wantCents: 1200,
		},
		{
			name: "valid early bird bus with silver discount and multiplier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 7, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 17, 30, 0, 0, loc),
				VehicleType: domain.VehicleTypeBus,
				LoyaltyTier: domain.LoyaltyTierSilver,
			},
			// 1500 * 0.9 = 1350; bus 2x => 2700
			wantApply: true,
			wantCents: 2700,
		},
		{
			name: "entry before window invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 5, 59, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "entry after window invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 9, 1, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "exit before window invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 15, 29, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "exit after window invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 19, 1, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "duration above 15 hours invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 21, 1, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: false,
			wantCents: 0,
		},
		{
			name: "exactly 15 hours valid when windows satisfy",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 19, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply: true,
			wantCents: 1500,
		},
		{
			name: "cross day invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 8, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 16, 0, 0, 0, loc),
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
			if got.PolicyName != EarlyBirdPolicyName {
				t.Fatalf("expected policy name=%s, got %s", EarlyBirdPolicyName, got.PolicyName)
			}
			if !tc.wantApply && got.ReasonInvalid == "" {
				t.Fatalf("expected invalid reason for non-applicable case")
			}
		})
	}
}

func TestIsWithinDailyWindow(t *testing.T) {
	loc := time.UTC
	baseDay := time.Date(2026, 5, 28, 0, 0, 0, 0, loc)

	testCases := []struct {
		name      string
		timeValue time.Time
		expect    bool
	}{
		{name: "exact start included", timeValue: baseDay.Add(6 * time.Hour), expect: true},
		{name: "exact end included", timeValue: baseDay.Add(9 * time.Hour), expect: true},
		{name: "inside window", timeValue: baseDay.Add(7*time.Hour + 10*time.Minute), expect: true},
		{name: "before start excluded", timeValue: baseDay.Add(5*time.Hour + 59*time.Minute), expect: false},
		{name: "after end excluded", timeValue: baseDay.Add(9*time.Hour + time.Minute), expect: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := isWithinDailyWindow(tc.timeValue, 6, 0, 9, 0)
			if got != tc.expect {
				t.Fatalf("expected %v, got %v", tc.expect, got)
			}
		})
	}
}

func TestEarlyBirdPolicyNegativeScenarios(t *testing.T) {
	loc := time.UTC
	policy := NewEarlyBirdPolicy()

	testCases := []struct {
		name            string
		session         domain.ParkingSession
		wantApply       bool
		expectReasonMsg string
	}{
		{
			name: "invalid session exit before entry",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 8, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 7, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "exit time must be after entry time",
		},
		{
			name: "invalid session exit equal to entry",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 8, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 8, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "exit time must be after entry time",
		},
		{
			name: "invalid vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 7, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("TRUCK"),
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "unsupported vehicle type",
		},
		{
			name: "invalid loyalty tier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 7, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTier("DIAMOND"),
			},
			wantApply:       false,
			expectReasonMsg: "unsupported loyalty tier",
		},
		{
			name: "entry window not met one minute too early",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 5, 59, 59, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet early bird conditions",
		},
		{
			name: "entry window not met one minute too late",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 9, 0, 1, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet early bird conditions",
		},
		{
			name: "exit window not met one minute too early",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 7, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 15, 29, 59, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet early bird conditions",
		},
		{
			name: "exit window not met one minute too late",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 7, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 19, 0, 1, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet early bird conditions",
		},
		{
			name: "duration exceeds 15 hours by one minute",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 21, 0, 1, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet early bird conditions",
		},
		{
			name: "cross calendar day invalid",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 8, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 29, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet early bird conditions",
		},
		{
			name: "morning entry on different day",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 27, 8, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "does not meet early bird conditions",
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

			if got.PolicyName != EarlyBirdPolicyName {
				t.Fatalf("expected policy name %s, got %s", EarlyBirdPolicyName, got.PolicyName)
			}

			if tc.wantApply && got.FinalFare.Cents() < 0 {
				t.Fatalf("expected non-negative fare for applicable result")
			}
		})
	}
}

func TestEarlyBirdPolicyErrorHandling(t *testing.T) {
	loc := time.UTC
	policy := NewEarlyBirdPolicy()

	testCases := []struct {
		name               string
		session            domain.ParkingSession
		wantApply          bool
		expectReasonMsg    string
		errorSourceChecker string
	}{
		{
			name: "error from ApplyLoyaltyDiscount with invalid loyalty tier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 7, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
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
				EntryTime:   time.Date(2026, 5, 28, 8, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 17, 0, 0, 0, loc),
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
				EntryTime:   time.Date(2026, 5, 28, 6, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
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
				EntryTime:   time.Date(2026, 5, 28, 7, 15, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 15, 30, 0, 0, loc),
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
				EntryTime:   time.Date(2026, 5, 28, 8, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 18, 0, 0, 0, loc),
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
				EntryTime:   time.Date(2026, 5, 28, 6, 45, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 17, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeBus,
				LoyaltyTier: domain.LoyaltyTier(""),
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported loyalty tier",
			errorSourceChecker: "loyalty",
		},
		{
			name: "valid applicability but invalid vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 9, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 19, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("SCOOTER"),
				LoyaltyTier: domain.LoyaltyTierPlatinum,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "valid applicability but invalid loyalty tier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 8, 15, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 45, 0, 0, loc),
				VehicleType: domain.VehicleTypeMotorcycle,
				LoyaltyTier: domain.LoyaltyTier("VVIP"),
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported loyalty tier",
			errorSourceChecker: "loyalty",
		},
		{
			name: "multiple error conditions but vehicle invalid caught first",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 7, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 18, 30, 0, 0, loc),
				VehicleType: domain.VehicleType("INVALID"),
				LoyaltyTier: domain.LoyaltyTier("INVALID_LOYALTY"),
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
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
			if got.PolicyName != EarlyBirdPolicyName {
				t.Fatalf("expected policy name %s, got %s", EarlyBirdPolicyName, got.PolicyName)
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
