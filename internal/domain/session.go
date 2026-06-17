package domain

import (
	"fmt"
	"time"
)

type ParkingSession struct {
	EntryTime   time.Time
	ExitTime    time.Time
	VehicleType VehicleType
	LoyaltyTier LoyaltyTier
}

func (s ParkingSession) Validate() error {
	if err := s.VehicleType.Validate(); err != nil {
		return err
	}

	if err := s.LoyaltyTier.Validate(); err != nil {
		return err
	}

	if s.ExitTime.Before(s.EntryTime) || s.ExitTime.Equal(s.EntryTime) {
		return fmt.Errorf("exit time must be after entry time")
	}

	return nil
}

func (s ParkingSession) Duration() time.Duration {
	return s.ExitTime.Sub(s.EntryTime)
}
