package domain

import (
	"testing"
	"time"
)

func TestVehicleTypeValidate(t *testing.T) {
	testCases := []struct {
		name      string
		value     VehicleType
		expectErr bool
	}{
		{name: "motorcycle valid", value: VehicleTypeMotorcycle, expectErr: false},
		{name: "car valid", value: VehicleTypeCar, expectErr: false},
		{name: "bus valid", value: VehicleTypeBus, expectErr: false},
		{name: "invalid vehicle", value: VehicleType("TRUCK"), expectErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.value.Validate()
			if (err != nil) != tc.expectErr {
				t.Fatalf("expected error=%v, got err=%v", tc.expectErr, err)
			}
		})
	}
}

func TestLoyaltyTierValidate(t *testing.T) {
	testCases := []struct {
		name      string
		value     LoyaltyTier
		expectErr bool
	}{
		{name: "none valid", value: LoyaltyTierNone, expectErr: false},
		{name: "silver valid", value: LoyaltyTierSilver, expectErr: false},
		{name: "gold valid", value: LoyaltyTierGold, expectErr: false},
		{name: "platinum valid", value: LoyaltyTierPlatinum, expectErr: false},
		{name: "invalid tier", value: LoyaltyTier("DIAMOND"), expectErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.value.Validate()
			if (err != nil) != tc.expectErr {
				t.Fatalf("expected error=%v, got err=%v", tc.expectErr, err)
			}
		})
	}
}

func TestParkingSessionValidate(t *testing.T) {
	now := time.Date(2026, 5, 28, 8, 0, 0, 0, time.UTC)

	testCases := []struct {
		name      string
		session   ParkingSession
		expectErr bool
	}{
		{
			name: "valid session",
			session: ParkingSession{
				EntryTime:   now,
				ExitTime:    now.Add(90 * time.Minute),
				VehicleType: VehicleTypeCar,
				LoyaltyTier: LoyaltyTierNone,
			},
			expectErr: false,
		},
		{
			name: "exit equal to entry invalid",
			session: ParkingSession{
				EntryTime:   now,
				ExitTime:    now,
				VehicleType: VehicleTypeCar,
				LoyaltyTier: LoyaltyTierNone,
			},
			expectErr: true,
		},
		{
			name: "exit before entry invalid",
			session: ParkingSession{
				EntryTime:   now,
				ExitTime:    now.Add(-time.Minute),
				VehicleType: VehicleTypeCar,
				LoyaltyTier: LoyaltyTierNone,
			},
			expectErr: true,
		},
		{
			name: "invalid vehicle type",
			session: ParkingSession{
				EntryTime:   now,
				ExitTime:    now.Add(time.Hour),
				VehicleType: VehicleType("TRUCK"),
				LoyaltyTier: LoyaltyTierNone,
			},
			expectErr: true,
		},
		{
			name: "invalid loyalty tier",
			session: ParkingSession{
				EntryTime:   now,
				ExitTime:    now.Add(time.Hour),
				VehicleType: VehicleTypeCar,
				LoyaltyTier: LoyaltyTier("BRONZE"),
			},
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.session.Validate()
			if (err != nil) != tc.expectErr {
				t.Fatalf("expected error=%v, got err=%v", tc.expectErr, err)
			}
		})
	}
}

func TestParkingSessionDuration(t *testing.T) {
	entry := time.Date(2026, 5, 28, 9, 30, 0, 0, time.UTC)
	session := ParkingSession{
		EntryTime:   entry,
		ExitTime:    entry.Add(2*time.Hour + 15*time.Minute),
		VehicleType: VehicleTypeCar,
		LoyaltyTier: LoyaltyTierNone,
	}

	if session.Duration() != 2*time.Hour+15*time.Minute {
		t.Fatalf("unexpected duration: %s", session.Duration())
	}
}

func TestSpotTypeCanFit(t *testing.T) {
	testCases := []struct {
		name      string
		spotType  SpotType
		vehicle   VehicleType
		canFit    bool
		expectErr bool
	}{
		{name: "compact fits motorcycle", spotType: SpotTypeCompact, vehicle: VehicleTypeMotorcycle, canFit: true, expectErr: false},
		{name: "compact fits car", spotType: SpotTypeCompact, vehicle: VehicleTypeCar, canFit: true, expectErr: false},
		{name: "compact does not fit bus", spotType: SpotTypeCompact, vehicle: VehicleTypeBus, canFit: false, expectErr: false},
		{name: "large fits bus", spotType: SpotTypeLarge, vehicle: VehicleTypeBus, canFit: true, expectErr: false},
		{name: "large does not fit car", spotType: SpotTypeLarge, vehicle: VehicleTypeCar, canFit: false, expectErr: false},
		{name: "invalid spot type", spotType: SpotType("MEGA"), vehicle: VehicleTypeCar, canFit: false, expectErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.spotType.Validate()
			if (err != nil) != tc.expectErr {
				t.Fatalf("expected validation error=%v, got err=%v", tc.expectErr, err)
			}

			if got := tc.spotType.CanFit(tc.vehicle); got != tc.canFit {
				t.Fatalf("expected canFit=%v, got %v", tc.canFit, got)
			}
		})
	}
}

func TestMoneyConstruction(t *testing.T) {
	testCases := []struct {
		name      string
		cents     int64
		expectErr bool
	}{
		{name: "zero valid", cents: 0, expectErr: false},
		{name: "positive valid", cents: 1234, expectErr: false},
		{name: "negative invalid", cents: -1, expectErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m, err := NewMoneyFromCents(tc.cents)
			if (err != nil) != tc.expectErr {
				t.Fatalf("expected error=%v, got err=%v", tc.expectErr, err)
			}

			if !tc.expectErr && m.Cents() != tc.cents {
				t.Fatalf("expected cents=%d, got %d", tc.cents, m.Cents())
			}
		})
	}
}
