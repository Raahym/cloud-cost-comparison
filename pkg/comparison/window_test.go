package comparison

import "testing"

func TestCompareProvidersNegativeWindowDoesNotPanic(t *testing.T) {
	model := NewCostModel("AWS", "EC2", "us-east-1", 0.0416, 0, 0.09, 0.023)

	// Previously panicked: make([]float64, negative length).
	results := CompareProviders([]*CostModel{model}, Allocation{HoursPerMonth: 730}, Window{StartMonth: 10, EndMonth: 5})
	if len(results) != 0 {
		t.Errorf("expected no results for an inverted window, got %d", len(results))
	}
}
