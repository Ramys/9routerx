// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package pricing

import "testing"

// SubQ Savant list price from the vendor docs (preview): $0.10 input,
// $0.01 cached input, $0.50 output including reasoning, per 1M tokens,
// flat at every prompt length.
func TestGetPricingForModel_SubqSavant(t *testing.T) {
	want := ModelPricing{InputPer1M: 0.10, OutputPer1M: 0.50, CachedPer1M: 0.01, ReasoningPer1M: 0.50}
	for _, model := range []string{"subq-savant-1.4", "subq-savant-latest"} {
		got, found := GetPricingForModel("subq", model)
		if !found {
			t.Fatalf("%s: pricing not found", model)
		}
		if got != want {
			t.Errorf("%s pricing = %+v, want %+v", model, got, want)
		}
	}
	// Snap is a decision model with no chat pricing published here; a
	// fabricated rate would mis-bill, so it stays absent.
	if _, found := GetPricingForModel("subq", "subq-snap-1.3"); found {
		t.Error("subq-snap-1.3 unexpectedly has chat pricing")
	}
}
