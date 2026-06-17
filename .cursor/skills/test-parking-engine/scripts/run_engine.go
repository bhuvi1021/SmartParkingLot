package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"smartparkinglot/internal/domain"
	"smartparkinglot/internal/pricing"
)

type output struct {
	Input struct {
		EntryTime   string `json:"entryTime"`
		ExitTime    string `json:"exitTime"`
		VehicleType string `json:"vehicleType"`
		LoyaltyTier string `json:"loyaltyTier"`
	} `json:"input"`
	Decision struct {
		ChosenPolicy string `json:"chosenPolicy"`
		FinalFare    struct {
			Cents int64  `json:"cents"`
			USD   string `json:"usd"`
		} `json:"finalFare"`
		Evaluations []evaluation `json:"evaluations"`
	} `json:"decision"`
}

type evaluation struct {
	PolicyName    string `json:"policyName"`
	IsApplicable  bool   `json:"isApplicable"`
	FinalFare     *money `json:"finalFare,omitempty"`
	ReasonInvalid string `json:"reasonInvalid,omitempty"`
}

type money struct {
	Cents int64  `json:"cents"`
	USD   string `json:"usd"`
}

func main() {
	entryRaw := flag.String("entry", "", "Entry time in supported format")
	exitRaw := flag.String("exit", "", "Exit time in supported format")
	vehicleRaw := flag.String("vehicle", "", "Vehicle type: MOTORCYCLE|CAR|BUS")
	loyaltyRaw := flag.String("loyalty", "", "Loyalty tier: NONE|SILVER|GOLD|PLATINUM")
	flag.Parse()

	if *entryRaw == "" || *exitRaw == "" || *vehicleRaw == "" || *loyaltyRaw == "" {
		exitf("missing required flags; expected --entry --exit --vehicle --loyalty")
	}

	entryTime, err := parseFlexibleTime(*entryRaw)
	if err != nil {
		exitf("invalid --entry %q: %v", *entryRaw, err)
	}

	exitTime, err := parseFlexibleTime(*exitRaw)
	if err != nil {
		exitf("invalid --exit %q: %v", *exitRaw, err)
	}

	session := domain.ParkingSession{
		EntryTime:   entryTime,
		ExitTime:    exitTime,
		VehicleType: domain.VehicleType(*vehicleRaw),
		LoyaltyTier: domain.LoyaltyTier(*loyaltyRaw),
	}

	decision, err := pricing.NewDefaultEngine().Calculate(session)
	if err != nil {
		exitf("engine error: %v", err)
	}

	result := output{}
	result.Input.EntryTime = entryTime.Format(time.RFC3339)
	result.Input.ExitTime = exitTime.Format(time.RFC3339)
	result.Input.VehicleType = *vehicleRaw
	result.Input.LoyaltyTier = *loyaltyRaw
	result.Decision.ChosenPolicy = decision.ChosenPolicyName
	result.Decision.FinalFare.Cents = int64(decision.FinalFare.Cents())
	result.Decision.FinalFare.USD = formatUSD(decision.FinalFare.Cents())

	evals := make([]evaluation, 0, len(decision.Evaluations))
	for _, eval := range decision.Evaluations {
		item := evaluation{
			PolicyName:    eval.PolicyName,
			IsApplicable:  eval.IsApplicable,
			ReasonInvalid: eval.ReasonInvalid,
		}

		if eval.IsApplicable {
			item.FinalFare = &money{
				Cents: int64(eval.FinalFare.Cents()),
				USD:   formatUSD(eval.FinalFare.Cents()),
			}
		}

		evals = append(evals, item)
	}
	result.Decision.Evaluations = evals

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		exitf("failed to encode output: %v", err)
	}
}

func formatUSD(cents int64) string {
	sign := ""
	abs := cents
	if cents < 0 {
		sign = "-"
		abs = -cents
	}

	return fmt.Sprintf("%s%d.%02d", sign, abs/100, abs%100)
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func parseFlexibleTime(raw string) (time.Time, error) {
	supportedLayouts := []string{
		time.RFC3339,
		"02-01-2006 15:04:05",
		"02-01-2006 15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	}

	for _, layout := range supportedLayouts {
		var (
			t   time.Time
			err error
		)
		if layout == time.RFC3339 {
			t, err = time.Parse(layout, raw)
		} else {
			t, err = time.ParseInLocation(layout, raw, time.UTC)
		}
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unsupported datetime format; supported: RFC3339, dd-mm-yyyy hh:mm:ss, dd-mm-yyyy hh:mm, yyyy-mm-dd hh:mm:ss, yyyy-mm-dd hh:mm")
}
