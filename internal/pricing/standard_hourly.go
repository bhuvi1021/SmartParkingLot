package pricing

import (
	"smartparkinglot/internal/domain"
	"smartparkinglot/internal/timeutils"
	"time"
)

const StandardHourlyPolicyName = "StandardHourly"

var weekdayPeakWindows = []timeutils.TimeWindow{
	{StartHour: 7, StartMinute: 0, EndHour: 10, EndMinute: 0},
	{StartHour: 16, StartMinute: 0, EndHour: 19, EndMinute: 0},
}

type StandardHourlyPolicy struct{}

func NewStandardHourlyPolicy() StandardHourlyPolicy {
	return StandardHourlyPolicy{}
}

func (p StandardHourlyPolicy) Name() string {
	return StandardHourlyPolicyName
}

func (p StandardHourlyPolicy) Evaluate(session domain.ParkingSession) PolicyResult {
	if err := session.Validate(); err != nil {
		return NotApplicableResult(p.Name(), err.Error())
	}

	totalCarFare := domain.Money(0)
	roundedHours := timeutils.RoundDurationUpToHour(session.Duration())

	for hourIndex := 0; hourIndex < roundedHours; hourIndex++ {
		segmentStart := session.EntryTime.Add(time.Duration(hourIndex) * time.Hour)
		segmentEnd := segmentStart.Add(time.Hour)

		hourlyCarRate := carRateForHour(hourIndex + 1)
		if shouldApplyPeakSurcharge(segmentStart, segmentEnd) {
			hourlyCarRate = multiplyByFraction(hourlyCarRate, 3, 2)
		}

		totalCarFare += hourlyCarRate
	}

	finalFare, err := ApplyVehicleMultiplier(totalCarFare, session.VehicleType)
	if err != nil {
		return NotApplicableResult(p.Name(), err.Error())
	}

	return ApplicableResult(p.Name(), finalFare)
}

func carRateForHour(hourNumber int) domain.Money {
	switch hourNumber {
	case 1:
		return domain.MustMoneyFromCents(500)
	case 2:
		return domain.MustMoneyFromCents(300)
	default:
		return domain.MustMoneyFromCents(200)
	}
}

func shouldApplyPeakSurcharge(segmentStart, segmentEnd time.Time) bool {
	if !timeutils.IsWeekday(segmentStart) {
		return false
	}

	return timeutils.OverlapsAnyWindow(segmentStart, segmentEnd, weekdayPeakWindows)
}
