package pricing

import (
	"time"

	"smartparkinglot/internal/domain"
)

const EarlyBirdPolicyName = "EarlyBird"

var earlyBirdBaseCarFare = domain.MustMoneyFromCents(1500)

type EarlyBirdPolicy struct{}

func NewEarlyBirdPolicy() EarlyBirdPolicy {
	return EarlyBirdPolicy{}
}

func (p EarlyBirdPolicy) Name() string {
	return EarlyBirdPolicyName
}

func (p EarlyBirdPolicy) Evaluate(session domain.ParkingSession) PolicyResult {
	if err := session.Validate(); err != nil {
		return NotApplicableResult(p.Name(), err.Error())
	}

	if !isEarlyBirdApplicable(session) {
		return NotApplicableResult(p.Name(), "session does not meet early bird conditions")
	}

	discountedFare, err := ApplyLoyaltyDiscount(earlyBirdBaseCarFare, session.LoyaltyTier)
	if err != nil {
		return NotApplicableResult(p.Name(), err.Error())
	}

	finalFare, err := ApplyVehicleMultiplier(discountedFare, session.VehicleType)
	if err != nil {
		return NotApplicableResult(p.Name(), err.Error())
	}

	return ApplicableResult(p.Name(), finalFare)
}

func isEarlyBirdApplicable(session domain.ParkingSession) bool {
	if !isSameCalendarDay(session.EntryTime, session.ExitTime) {
		return false
	}

	if session.Duration() > 15*time.Hour {
		return false
	}

	if !isWithinDailyWindow(session.EntryTime, 6, 0, 9, 0) {
		return false
	}

	if !isWithinDailyWindow(session.ExitTime, 15, 30, 19, 0) {
		return false
	}

	return true
}

func isSameCalendarDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func isWithinDailyWindow(t time.Time, startHour, startMinute, endHour, endMinute int) bool {
	// Construct start and end times on the same calendar day as t and compare
	// using full time precision (hours, minutes, seconds). This ensures
	// that times like 10:00:01 correctly fall outside an inclusive 10:00 end.
	start := time.Date(t.Year(), t.Month(), t.Day(), startHour, startMinute, 0, 0, t.Location())
	end := time.Date(t.Year(), t.Month(), t.Day(), endHour, endMinute, 0, 0, t.Location())

	// Inclusive range: start <= t <= end
	if t.Before(start) {
		return false
	}
	if t.After(end) {
		return false
	}
	return true
}
