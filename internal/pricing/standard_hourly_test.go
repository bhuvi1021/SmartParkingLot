package pricing

import (
	"testing"
	"time"

	"smartparkinglot/internal/domain"
)

func TestStandardHourlyPolicyEvaluate(t *testing.T) {
	loc := time.UTC
	policy := NewStandardHourlyPolicy()

	testCases := []struct {
		name      string
		session   domain.ParkingSession
		wantCents int64
		wantApply bool
	}{
		{
			name: "non peak rounded single hour car",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 11, 20, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantCents: 500,
			wantApply: true,
		},
		{
			name: "partial overlap morning peak applies surcharge",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 7, 10, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantCents: 750,
			wantApply: true,
		},
		{
			name: "two hours both peak due to overlap",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 8, 1, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			// Hour1: 500*1.5=750, Hour2: 300*1.5=450 => 1200
			wantCents: 1200,
			wantApply: true,
		},
		{
			name: "third hour onward uses 200 base",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 14, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			// 500 + 300 + 200
			wantCents: 1000,
			wantApply: true,
		},
		{
			name: "weekend no peak surcharge",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 30, 7, 30, 0, 0, loc), // Saturday
				ExitTime:    time.Date(2026, 5, 30, 8, 15, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantCents: 500,
			wantApply: true,
		},
		{
			name: "motorcycle multiplier applied after hourly total",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 13, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeMotorcycle,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			// car: 500+300=800, motorcycle: 640
			wantCents: 640,
			wantApply: true,
		},
		{
			name: "invalid session returns not applicable",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 12, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantCents: 0,
			wantApply: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := policy.Evaluate(tc.session)
			if got.IsApplicable != tc.wantApply {
				t.Fatalf("expected applicable=%v, got %v", tc.wantApply, got.IsApplicable)
			}

			if got.FinalFare.Cents() != tc.wantCents {
				t.Fatalf("expected fare=%d, got %d", tc.wantCents, got.FinalFare.Cents())
			}

			if got.PolicyName != StandardHourlyPolicyName {
				t.Fatalf("expected policy name %s, got %s", StandardHourlyPolicyName, got.PolicyName)
			}
		})
	}
}

func TestShouldApplyPeakSurchargeBoundaries(t *testing.T) {
	loc := time.UTC
	testCases := []struct {
		name    string
		start   time.Time
		end     time.Time
		expects bool
	}{
		{
			name:    "touching morning start boundary does not overlap",
			start:   time.Date(2026, 5, 28, 6, 0, 0, 0, loc),
			end:     time.Date(2026, 5, 28, 7, 0, 0, 0, loc),
			expects: false,
		},
		{
			name:    "touching morning end boundary does not overlap",
			start:   time.Date(2026, 5, 28, 10, 0, 0, 0, loc),
			end:     time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
			expects: false,
		},
		{
			name:    "one minute overlap morning applies",
			start:   time.Date(2026, 5, 28, 6, 59, 0, 0, loc),
			end:     time.Date(2026, 5, 28, 7, 1, 0, 0, loc),
			expects: true,
		},
		{
			name:    "one minute overlap evening applies",
			start:   time.Date(2026, 5, 28, 18, 59, 0, 0, loc),
			end:     time.Date(2026, 5, 28, 19, 1, 0, 0, loc),
			expects: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := shouldApplyPeakSurcharge(tc.start, tc.end)
			if got != tc.expects {
				t.Fatalf("expected %v, got %v", tc.expects, got)
			}
		})
	}
}

func TestStandardHourlyPolicyNegativeScenarios(t *testing.T) {
	loc := time.UTC
	policy := NewStandardHourlyPolicy()

	testCases := []struct {
		name            string
		session         domain.ParkingSession
		wantApply       bool
		expectReasonMsg string
	}{
		{
			name: "invalid session exit before entry",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 12, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "exit time must be after entry time",
		},
		{
			name: "invalid session exit equal to entry",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 12, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 12, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "exit time must be after entry time",
		},
		{
			name: "invalid vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 13, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("TRUCK"),
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:       false,
			expectReasonMsg: "unsupported vehicle type",
		},
		{
			name: "invalid loyalty tier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 13, 0, 0, 0, loc),
				VehicleType: domain.VehicleTypeCar,
				LoyaltyTier: domain.LoyaltyTier("DIAMOND"),
			},
			wantApply:       false,
			expectReasonMsg: "unsupported loyalty tier",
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

			if got.PolicyName != StandardHourlyPolicyName {
				t.Fatalf("expected policy name %s, got %s", StandardHourlyPolicyName, got.PolicyName)
			}

			if tc.wantApply && got.FinalFare.Cents() < 0 {
				t.Fatalf("expected non-negative fare for applicable result")
			}
		})
	}
}

func TestStandardHourlyPolicyErrorHandling(t *testing.T) {
	loc := time.UTC
	policy := NewStandardHourlyPolicy()

	testCases := []struct {
		name               string
		session            domain.ParkingSession
		wantApply          bool
		expectReasonMsg    string
		errorSourceChecker string
	}{
		{
			name: "error from ApplyVehicleMultiplier with invalid vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 11, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 13, 0, 0, 0, loc),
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
				EntryTime:   time.Date(2026, 5, 28, 14, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 16, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("BICYCLE"),
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "error from ApplyVehicleMultiplier with empty vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 12, 30, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 14, 30, 0, 0, loc),
				VehicleType: domain.VehicleType(""),
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "non-peak hours with invalid vehicle",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 15, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 17, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("SCOOTER"),
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "peak hours with invalid vehicle multiplier",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 7, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 9, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("INVALID_VEHICLE"),
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "weekend non-peak with invalid vehicle",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 30, 11, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 30, 13, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("UNKNOWN"),
				LoyaltyTier: domain.LoyaltyTierNone,
			},
			wantApply:          false,
			expectReasonMsg:    "unsupported vehicle type",
			errorSourceChecker: "vehicle",
		},
		{
			name: "long duration with invalid vehicle type",
			session: domain.ParkingSession{
				EntryTime:   time.Date(2026, 5, 28, 6, 0, 0, 0, loc),
				ExitTime:    time.Date(2026, 5, 28, 14, 0, 0, 0, loc),
				VehicleType: domain.VehicleType("INVALID"),
				LoyaltyTier: domain.LoyaltyTierNone,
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
			if got.PolicyName != StandardHourlyPolicyName {
				t.Fatalf("expected policy name %s, got %s", StandardHourlyPolicyName, got.PolicyName)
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
			if tc.errorSourceChecker == "vehicle" {
				if !contains(got.ReasonInvalid, "vehicle") {
					t.Fatalf("expected vehicle-related error message, got %q", got.ReasonInvalid)
				}
			}
		})
	}
}
