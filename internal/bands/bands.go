// Package bands decides whether a metric has left its normal range. It is
// plain statistics: no model is involved.
package bands

import (
	"errors"
	"math"
)

// Tier says how far a reading is from normal.
type Tier string

// Tiers, from normal to worst.
const (
	Normal Tier = "none"
	Sigma1 Tier = "1sigma"
	Sigma2 Tier = "2sigma"
	Sigma3 Tier = "3sigma"
)

// minBaseline is a day of hourly readings.
const minBaseline = 24

// Result explains a decision.
type Result struct {
	Tier    Tier    `json:"tier"`
	Rule    string  `json:"rule,omitempty"`
	Reading float64 `json:"reading"`
	Mean    float64 `json:"mean"`
	Sigma   float64 `json:"sigma"`
}

// Breached reports whether the result needs a response.
func (r Result) Breached() bool { return r.Tier == Sigma2 || r.Tier == Sigma3 }

// Evaluate compares the last reading with those before it. minSigma, in the
// metric's own units, stops a very flat baseline from flagging every blip.
// Only high readings matter for error rates and response times.
func Evaluate(readings []float64, minSigma float64) (Result, error) {
	if len(readings) <= minBaseline {
		return Result{}, errors.New("need at least a day of readings before the newest one")
	}
	newest := len(readings) - 1
	mean, sigma := stats(readings[:newest])
	sigma = max(sigma, minSigma)

	above := func(line float64, need, last int) bool {
		count := 0
		for _, reading := range readings[len(readings)-last:] {
			if reading > line {
				count++
			}
		}
		return count >= need
	}
	rules := []struct { // worst first
		tier    Tier
		rule    string
		tripped bool
	}{
		{Sigma3, "reading above 3 sigma", above(mean+3*sigma, 1, 1)},
		{Sigma2, "reading above 2 sigma", above(mean+2*sigma, 1, 1)},
		{Sigma2, "drift: 4 of the last 5 readings above 1 sigma", above(mean+sigma, 4, 5)},
		{Sigma2, "drift: 8 readings in a row above the mean", above(mean, 8, 8)},
		{Sigma1, "reading above 1 sigma", above(mean+sigma, 1, 1)},
	}
	result := Result{Tier: Normal, Reading: round(readings[newest]), Mean: round(mean), Sigma: round(sigma)}
	for _, rule := range rules {
		if rule.tripped {
			result.Tier, result.Rule = rule.tier, rule.rule
			break
		}
	}
	return result, nil
}

// Replay evaluates each live reading in turn and returns the last result.
// Readings that breached stay out of the baseline, so one incident cannot
// widen the bands and hide the next.
func Replay(history, live []float64, minSigma float64) (Result, error) {
	if len(live) == 0 {
		return Result{}, errors.New("no live readings yet")
	}
	series := append([]float64(nil), history...)
	var result Result
	for _, reading := range live {
		var err error
		if result, err = Evaluate(append(series, reading), minSigma); err != nil {
			return Result{}, err
		}
		if !result.Breached() {
			series = append(series, reading)
		}
	}
	return result, nil
}

func stats(values []float64) (mean, deviation float64) {
	for _, value := range values {
		mean += value
	}
	mean /= float64(len(values))
	for _, value := range values {
		deviation += (value - mean) * (value - mean)
	}
	return mean, math.Sqrt(deviation / float64(len(values)-1))
}

func round(value float64) float64 { return math.Round(value*10000) / 10000 }
