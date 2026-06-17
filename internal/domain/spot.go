package domain

import "fmt"

type SpotType string

const (
	SpotTypeCompact SpotType = "COMPACT"
	SpotTypeLarge   SpotType = "LARGE"
)

func (s SpotType) Validate() error {
	switch s {
	case SpotTypeCompact, SpotTypeLarge:
		return nil
	default:
		return fmt.Errorf("unsupported spot type: %q", string(s))
	}
}

func (s SpotType) CanFit(vehicleType VehicleType) bool {
	switch s {
	case SpotTypeCompact:
		return vehicleType == VehicleTypeMotorcycle || vehicleType == VehicleTypeCar
	case SpotTypeLarge:
		return vehicleType == VehicleTypeBus
	default:
		return false
	}
}
