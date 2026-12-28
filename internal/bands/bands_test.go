package bands

import "testing"

// steady alternates around a mean of 10 with a sigma close to 1.
func steady(extra ...float64) []float64 {
	var readings []float64
	for i := range 100 {
		readings = append(readings, 9+2*float64(i%2))
	}
	return append(readings, extra...)
}

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name  string
		extra []float64
		want  Tier
	}{
		{"normal", []float64{10}, Normal},
		{"far below is fine", []float64{0}, Normal},
		{"above 1 sigma", []float64{11.5}, Sigma1},
		{"above 2 sigma", []float64{12.5}, Sigma2},
		{"above 3 sigma", []float64{14}, Sigma3},
		{"drift of 4 in 5", []float64{11.6, 11.6, 9, 11.6, 11.6}, Sigma2},
		{"drift of 8 in a row", []float64{10.5, 10.5, 10.5, 10.5, 10.5, 10.5, 10.5, 10.5}, Sigma2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(steady(tt.extra...), 0.01)
			if err != nil {
				t.Fatal(err)
			}
			if result.Tier != tt.want {
				t.Fatalf("tier = %s (%s), want %s", result.Tier, result.Rule, tt.want)
			}
		})
	}
}

func TestEvaluateNeedsABaseline(t *testing.T) {
	if _, err := Evaluate(make([]float64, minBaseline), 0.01); err == nil {
		t.Fatal("accepted a short baseline")
	}
}

func TestReplayKeepsIncidentsOutOfTheBaseline(t *testing.T) {
	result, err := Replay(steady(), []float64{50, 50, 50, 50, 14}, 0.01)
	if err != nil {
		t.Fatal(err)
	}
	if result.Tier != Sigma3 || result.Mean > 10.1 {
		t.Fatalf("result = %+v", result)
	}
	if result, _ = Replay(steady(), []float64{50, 50, 10}, 0.01); result.Tier != Normal {
		t.Fatalf("after recovery = %+v", result)
	}
}
