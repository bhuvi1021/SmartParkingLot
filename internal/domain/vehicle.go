package domain

import "fmt"

type VehicleType string

const (
	VehicleTypeMotorcycle VehicleType = "MOTORCYCLE"
	VehicleTypeCar        VehicleType = "CAR"
	VehicleTypeBus        VehicleType = "BUS"
)

func (v VehicleType) Validate() error {
	switch v {
	case VehicleTypeMotorcycle, VehicleTypeCar, VehicleTypeBus:
		return nil
	default:
		return fmt.Errorf("unsupported vehicle type: %q", string(v))
	}
}
