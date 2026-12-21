package llm

import (
	"math"
	"testing"

	"pocketone.dev/ext/contracts/types/llm/call/v1"
)

// Prices are in the contract's units, as the drivers' models() give them.
func TestEstimate(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-12 }
	cases := []struct {
		name   string
		prices []llmcalltypesv1.Price
		u      llmcalltypesv1.Usage
		x      used
		want   float64
		ok     bool
	}{
		{"output only", []llmcalltypesv1.Price{{Unit: llmcalltypesv1.UnitOutputTokens, USD: 3}},
			llmcalltypesv1.Usage{InputTokens: 787, OutputTokens: 190}, used{}, 190 * 3e-6, true},
		{"input and output", []llmcalltypesv1.Price{{Unit: llmcalltypesv1.UnitInputTokens, USD: 0.293}, {Unit: llmcalltypesv1.UnitOutputTokens, USD: 2.253}},
			llmcalltypesv1.Usage{InputTokens: 1000, OutputTokens: 500}, used{}, 1000*0.293/1e6 + 500*2.253/1e6, true},
		{"cached input billed at its own price", []llmcalltypesv1.Price{{Unit: llmcalltypesv1.UnitCachedTokens, USD: 0.075},
			{Unit: llmcalltypesv1.UnitInputTokens, USD: 0.15}, {Unit: llmcalltypesv1.UnitOutputTokens, USD: 0.6}},
			llmcalltypesv1.Usage{InputTokens: 949, CachedTokens: 256, OutputTokens: 117}, used{}, 693*0.15/1e6 + 256*0.075/1e6 + 117*0.6/1e6, true},
		{"cached tokens at the input price when no cached price is listed", []llmcalltypesv1.Price{{Unit: llmcalltypesv1.UnitInputTokens, USD: 1}},
			llmcalltypesv1.Usage{InputTokens: 100, CachedTokens: 40}, used{}, 100 / 1e6, true},
		{"per picture", []llmcalltypesv1.Price{{Unit: llmcalltypesv1.UnitImage, USD: 0.04}}, llmcalltypesv1.Usage{}, used{files: 2}, 0.08, true},
		{"per second of audio", []llmcalltypesv1.Price{{Unit: llmcalltypesv1.UnitSecond, USD: 0.002}}, llmcalltypesv1.Usage{Seconds: 10}, used{}, 0.02, true},
		{"per thousand characters", []llmcalltypesv1.Price{{Unit: llmcalltypesv1.UnitCharacters, USD: 0.015}}, llmcalltypesv1.Usage{}, used{chars: 2000}, 0.03, true},
		{"per request", []llmcalltypesv1.Price{{Unit: llmcalltypesv1.UnitRequest, USD: 0.005}}, llmcalltypesv1.Usage{}, used{}, 0.005, true},
		{"a unit it can't count", []llmcalltypesv1.Price{{Unit: llmcalltypesv1.UnitMegapixel, USD: 0.01}}, llmcalltypesv1.Usage{InputTokens: 5}, used{files: 1}, 0, false},
		{"no prices", nil, llmcalltypesv1.Usage{InputTokens: 5, OutputTokens: 5}, used{}, 0, false},
	}
	for _, c := range cases {
		got, ok := estimate(c.prices, c.u, c.x)
		if ok != c.ok || !near(got, c.want) {
			t.Errorf("%s: got %v %v, want %v %v", c.name, got, ok, c.want, c.ok)
		}
	}
}
