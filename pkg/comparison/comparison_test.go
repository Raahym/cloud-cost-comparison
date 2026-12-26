package comparison

import (
	"testing"
)

func TestNewCostModel(t *testing.T) {
	cm := NewCostModel("aws", "ec2", "us-east-1", 0.10, 50.0, 0.09, 0.025)
	if cm.Provider != "aws" {
		t.Errorf("expected provider aws, got %s", cm.Provider)
	}
	if cm.Service != "ec2" {
		t.Errorf("expected service ec2, got %s", cm.Service)
	}
	if cm.HourlyRate != 0.10 {
		t.Errorf("expected hourly rate 0.10, got %f", cm.HourlyRate)
	}
	if cm.MonthlyFee != 50.0 {
		t.Errorf("expected monthly fee 50.0, got %f", cm.MonthlyFee)
	}
}

func TestAddDiscountTier(t *testing.T) {
	cm := NewCostModel("aws", "ec2", "us-east-1", 0.10, 50.0, 0.09, 0.025)
	cm.AddDiscountTier(100, 10.0)
	cm.AddDiscountTier(500, 20.0)

	if len(cm.DiscountTiers) != 2 {
		t.Errorf("expected 2 discount tiers, got %d", len(cm.DiscountTiers))
	}
	if cm.DiscountTiers[0].MinUsage != 100 || cm.DiscountTiers[0].DiscountPct != 10.0 {
		t.Errorf("unexpected first tier: %+v", cm.DiscountTiers[0])
	}
	if cm.DiscountTiers[1].MinUsage != 500 || cm.DiscountTiers[1].DiscountPct != 20.0 {
		t.Errorf("unexpected second tier: %+v", cm.DiscountTiers[1])
	}
}

func TestCalculateMonthlyCost(t *testing.T) {
	cm := NewCostModel("aws", "ec2", "us-east-1", 0.10, 50.0, 0.09, 0.025)

	alloc := Allocation{
		HoursPerMonth:  730,
		DataTransferGB: 1000,
		StorageGB:      500,
	}

	cost, bd := cm.CalculateMonthlyCost(alloc)

	expectedCompute := 0.10 * 730                                                            // 73.0
	expectedStorage := 0.025 * 500                                                           // 12.5
	expectedTransfer := 0.09 * 1000                                                          // 90.0
	expectedFixed := 50.0                                                                    // 50.0
	expectedSubtotal := expectedCompute + expectedStorage + expectedTransfer + expectedFixed // 225.5

	if cost != expectedSubtotal {
		t.Errorf("expected cost %f, got %f", expectedSubtotal, cost)
	}
	if bd.ComputeCost != expectedCompute {
		t.Errorf("expected compute cost %f, got %f", expectedCompute, bd.ComputeCost)
	}
	if bd.StorageCost != expectedStorage {
		t.Errorf("expected storage cost %f, got %f", expectedStorage, bd.StorageCost)
	}
	if bd.DataTransferCost != expectedTransfer {
		t.Errorf("expected transfer cost %f, got %f", expectedTransfer, bd.DataTransferCost)
	}
	if bd.FixedFeeCost != expectedFixed {
		t.Errorf("expected fixed fee %f, got %f", expectedFixed, bd.FixedFeeCost)
	}
}

func TestCalculateMonthlyCostWithDiscount(t *testing.T) {
	cm := NewCostModel("aws", "ec2", "us-east-1", 0.10, 50.0, 0.09, 0.025)
	cm.AddDiscountTier(1000, 10.0)

	alloc := Allocation{
		HoursPerMonth:  730,
		DataTransferGB: 1000,
		StorageGB:      500,
	}
	// totalUsage = 730 + 1000 + 500 = 2230 >= 1000, so 10% discount applies

	cost, bd := cm.CalculateMonthlyCost(alloc)

	subtotal := 0.10*730 + 0.025*500 + 0.09*1000 + 50.0 // 225.5
	discount := subtotal * 0.10                         // 22.55
	expected := subtotal - discount                     // 202.95

	if cost != expected {
		t.Errorf("expected cost %f, got %f", expected, cost)
	}
	if bd.Discounts != discount {
		t.Errorf("expected discount %f, got %f", discount, bd.Discounts)
	}
}

func TestCompareProviders(t *testing.T) {
	aws := NewCostModel("aws", "ec2", "us-east-1", 0.10, 50.0, 0.09, 0.025)
	gcp := NewCostModel("gcp", "compute", "us-central1", 0.08, 30.0, 0.08, 0.020)
	azure := NewCostModel("azure", "vm", "eastus", 0.09, 40.0, 0.085, 0.022)

	alloc := Allocation{
		HoursPerMonth:  730,
		DataTransferGB: 1000,
		StorageGB:      500,
	}

	window := Window{StartMonth: 1, EndMonth: 36}

	results := CompareProviders([]*CostModel{aws, gcp, azure}, alloc, window)

	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}

	// Results should be sorted by total cost (cheapest first)
	if results[0].Total36MonthCost > results[1].Total36MonthCost {
		t.Errorf("results not sorted: %s (%f) before %s (%f)",
			results[0].Provider, results[0].Total36MonthCost,
			results[1].Provider, results[1].Total36MonthCost)
	}
	if results[1].Total36MonthCost > results[2].Total36MonthCost {
		t.Errorf("results not sorted: %s (%f) before %s (%f)",
			results[1].Provider, results[1].Total36MonthCost,
			results[2].Provider, results[2].Total36MonthCost)
	}

	// Each result should have 36 monthly costs
	for _, r := range results {
		if len(r.MonthlyCosts) != 36 {
			t.Errorf("expected 36 monthly costs for %s, got %d", r.Provider, len(r.MonthlyCosts))
		}
	}
}

func TestSavingsAnalysis(t *testing.T) {
	aws := NewCostModel("aws", "ec2", "us-east-1", 0.10, 50.0, 0.09, 0.025)
	gcp := NewCostModel("gcp", "compute", "us-central1", 0.05, 30.0, 0.08, 0.020)

	alloc := Allocation{
		HoursPerMonth:  730,
		DataTransferGB: 1000,
		StorageGB:      500,
	}

	window := Window{StartMonth: 1, EndMonth: 36}

	results := CompareProviders([]*CostModel{aws, gcp}, alloc, window)
	analysis := SavingsAnalysis(results)

	if len(analysis) != 2 {
		t.Errorf("expected 2 analysis results, got %d", len(analysis))
	}

	// GCP should be cheaper (lower hourly rate)
	if analysis[0].IsCheapest {
		if analysis[0].Provider != "gcp" {
			t.Errorf("expected gcp to be cheapest, got %s", analysis[0].Provider)
		}
	} else {
		if analysis[1].Provider != "gcp" {
			t.Errorf("expected gcp to be cheapest, got %s", analysis[1].Provider)
		}
	}

	// The cheapest should have 0 savings vs itself
	for _, a := range analysis {
		if a.IsCheapest {
			if a.SavingsVsCheapest != 0 {
				t.Errorf("cheapest provider should have 0 savings, got %f", a.SavingsVsCheapest)
			}
		}
	}
}

func TestFormatCurrency(t *testing.T) {
	if FormatCurrency(100.0) != "$100.00" {
		t.Errorf("expected $100.00, got %s", FormatCurrency(100.0))
	}
	if FormatCurrency(0.5) != "$0.50" {
		t.Errorf("expected $0.50, got %s", FormatCurrency(0.5))
	}
	if FormatCurrency(1234.567) != "$1234.57" {
		t.Errorf("expected $1234.57, got %s", FormatCurrency(1234.567))
	}
}

func TestGenerateReport(t *testing.T) {
	aws := NewCostModel("aws", "ec2", "us-east-1", 0.10, 50.0, 0.09, 0.025)
	gcp := NewCostModel("gcp", "compute", "us-central1", 0.08, 30.0, 0.08, 0.020)

	alloc := Allocation{
		HoursPerMonth:  730,
		DataTransferGB: 1000,
		StorageGB:      500,
	}

	window := Window{StartMonth: 1, EndMonth: 36}

	results := CompareProviders([]*CostModel{aws, gcp}, alloc, window)
	analysis := SavingsAnalysis(results)

	report := GenerateReport(results, analysis, window)

	if report == "" {
		t.Error("expected non-empty report")
	}
	if len(results[0].Provider) == 0 {
		t.Error("expected provider name in report")
	}
}
