package domain

import "fmt"

type LoyaltyTier string

const (
	LoyaltyTierNone     LoyaltyTier = "NONE"
	LoyaltyTierSilver   LoyaltyTier = "SILVER"
	LoyaltyTierGold     LoyaltyTier = "GOLD"
	LoyaltyTierPlatinum LoyaltyTier = "PLATINUM"
)

func (l LoyaltyTier) Validate() error {
	switch l {
	case LoyaltyTierNone, LoyaltyTierSilver, LoyaltyTierGold, LoyaltyTierPlatinum:
		return nil
	default:
		return fmt.Errorf("unsupported loyalty tier: %q", string(l))
	}
}
