package pricing

import (
	"strings"
	"time"

	"smartparkinglot/internal/domain"
)

type PricingPolicy interface {
	Name() string
	Evaluate(session domain.ParkingSession) PolicyResult
}

type Decision struct {
	ChosenPolicyName string
	FinalFare        domain.Money
	Evaluations      []PolicyResult
}

type Engine struct {
	policies []PricingPolicy
}

func NewEngine(policies ...PricingPolicy) Engine {
	return Engine{policies: policies}
}

func NewDefaultEngine() Engine {
	return NewEngine(
		NewStandardHourlyPolicy(),
		NewEarlyBirdPolicy(),
		NewNightOwlPolicy(),
	)
}

func (e Engine) Calculate(session domain.ParkingSession) (Decision, error) {
	if err := session.Validate(); err != nil {
		return Decision{}, err
	}

	if len(e.policies) == 0 {
		return Decision{}, ErrNoPoliciesConfigured
	}

	evaluations := make([]PolicyResult, 0, len(e.policies))
	for _, policy := range e.policies {
		if isSpecialPolicyBlockedByLongStay(policy.Name(), session.Duration()) {
			evaluations = append(evaluations, NotApplicableResult(policy.Name(), "invalid for stay longer than 24 hours"))
			continue
		}
		evaluations = append(evaluations, policy.Evaluate(session))
	}

	bestResult, found := minApplicableResult(evaluations)
	if !found {
		return Decision{
			Evaluations: evaluations,
		}, ErrNoApplicablePolicy
	}

	return Decision{
		ChosenPolicyName: bestResult.PolicyName,
		FinalFare:        bestResult.FinalFare,
		Evaluations:      evaluations,
	}, nil
}

func isSpecialPolicyBlockedByLongStay(policyName string, duration time.Duration) bool {
	if duration <= 24*time.Hour {
		return false
	}

	return policyName == EarlyBirdPolicyName || policyName == NightOwlPolicyName
}

func minApplicableResult(results []PolicyResult) (PolicyResult, bool) {
	var best PolicyResult
	found := false

	for _, result := range results {
		if !result.IsApplicable {
			continue
		}

		if !found || result.FinalFare < best.FinalFare {
			best = result
			found = true
			continue
		}

		if result.FinalFare == best.FinalFare && strings.Compare(result.PolicyName, best.PolicyName) < 0 {
			best = result
		}
	}

	return best, found
}
