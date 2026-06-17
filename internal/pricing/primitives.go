package pricing

import (
	"fmt"

	"smartparkinglot/internal/domain"
)

type PolicyResult struct {
	PolicyName    string
	IsApplicable  bool
	FinalFare     domain.Money
	ReasonInvalid string
}

func ApplicableResult(policyName string, finalFare domain.Money) PolicyResult {
	return PolicyResult{
		PolicyName:   policyName,
		IsApplicable: true,
		FinalFare:    finalFare,
	}
}

func NotApplicableResult(policyName string, reason string) PolicyResult {
	return PolicyResult{
		PolicyName:    policyName,
		IsApplicable:  false,
		FinalFare:     0,
		ReasonInvalid: reason,
	}
}

func ApplyVehicleMultiplier(carBasedFare domain.Money, vehicleType domain.VehicleType) (domain.Money, error) {
	switch vehicleType {
	case domain.VehicleTypeCar:
		return carBasedFare, nil
	case domain.VehicleTypeMotorcycle:
		return multiplyByFraction(carBasedFare, 8, 10), nil
	case domain.VehicleTypeBus:
		return multiplyByFraction(carBasedFare, 2, 1), nil
	default:
		return 0, fmt.Errorf("unsupported vehicle type: %q", string(vehicleType))
	}
}

func ApplyLoyaltyDiscount(baseFare domain.Money, loyaltyTier domain.LoyaltyTier) (domain.Money, error) {
	switch loyaltyTier {
	case domain.LoyaltyTierNone:
		return baseFare, nil
	case domain.LoyaltyTierSilver:
		return applyPercentDiscount(baseFare, 10), nil
	case domain.LoyaltyTierGold:
		return applyPercentDiscount(baseFare, 20), nil
	case domain.LoyaltyTierPlatinum:
		return applyPercentDiscount(baseFare, 30), nil
	default:
		return 0, fmt.Errorf("unsupported loyalty tier: %q", string(loyaltyTier))
	}
}

func applyPercentDiscount(amount domain.Money, percent int64) domain.Money {
	remainingPercent := int64(100) - percent
	return multiplyByFraction(amount, remainingPercent, 100)
}

func multiplyByFraction(amount domain.Money, numerator int64, denominator int64) domain.Money {
	cents := amount.Cents()
	scaled := cents * numerator

	quotient := scaled / denominator
	remainder := scaled % denominator
	if remainder == 0 {
		return domain.Money(quotient)
	}

	absRemainder := remainder
	if absRemainder < 0 {
		absRemainder = -absRemainder
	}

	absDenominator := denominator
	if absDenominator < 0 {
		absDenominator = -absDenominator
	}

	// Round half up to keep cents deterministic without floating point.
	if absRemainder*2 >= absDenominator {
		if scaled >= 0 {
			quotient++
		} else {
			quotient--
		}
	}

	return domain.Money(quotient)
}
