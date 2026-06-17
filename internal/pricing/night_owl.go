package pricing

import (
	"time"

	"smartparkinglot/internal/domain"
)

const NightOwlPolicyName = "NightOwl"

var nightOwlBaseCarFare = domain.MustMoneyFromCents(800)

type NightOwlPolicy struct{}

func NewNightOwlPolicy() NightOwlPolicy {
	return NightOwlPolicy{}
}

func (p NightOwlPolicy) Name() string {
	return NightOwlPolicyName
}

func (p NightOwlPolicy) Evaluate(session domain.ParkingSession) PolicyResult {
	if err := session.Validate(); err != nil {
		return NotApplicableResult(p.Name(), err.Error())
	}

	if !isNightOwlApplicable(session) {
		return NotApplicableResult(p.Name(), "session does not meet night owl conditions")
	}

	discountedFare, err := ApplyLoyaltyDiscount(nightOwlBaseCarFare, session.LoyaltyTier)
	if err != nil {
		return NotApplicableResult(p.Name(), err.Error())
	}

	finalFare, err := ApplyVehicleMultiplier(discountedFare, session.VehicleType)
	if err != nil {
		return NotApplicableResult(p.Name(), err.Error())
	}

	return ApplicableResult(p.Name(), finalFare)
}

func isNightOwlApplicable(session domain.ParkingSession) bool {
	if !isNextConsecutiveDay(session.EntryTime, session.ExitTime) {
		return false
	}

	if session.Duration() > 18*time.Hour {
		return false
	}

	if !isWithinDailyWindow(session.EntryTime, 18, 0, 23, 59) {
		return false
	}

	if !isWithinDailyWindow(session.ExitTime, 5, 0, 10, 0) {
		return false
	}

	return true
}

func isNextConsecutiveDay(entryTime, exitTime time.Time) bool {
	entryDay := time.Date(entryTime.Year(), entryTime.Month(), entryTime.Day(), 0, 0, 0, 0, entryTime.Location())
	exitDay := time.Date(exitTime.Year(), exitTime.Month(), exitTime.Day(), 0, 0, 0, 0, exitTime.Location())

	return exitDay.Equal(entryDay.Add(24 * time.Hour))
}
