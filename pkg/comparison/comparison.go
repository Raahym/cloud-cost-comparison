package comparison

import (
	"fmt"
	"sort"
)

// CostModel defines the pricing model for a cloud service.
type CostModel struct {
	Provider         string
	Service          string
	Region           string
	HourlyRate       float64 // USD per hour
	MonthlyFee       float64 // USD per month fixed fee
	DataTransferRate float64 // USD per GB
	StorageRate      float64 // USD per GB per month
	DiscountTiers    []DiscountTier
}

// DiscountTier represents a volume discount tier.
type DiscountTier struct {
	MinUsage    float64 // Minimum monthly usage (hours or GB) to qualify
	DiscountPct float64 // Discount percentage (0-100)
}

// Allocation represents a resource allocation for cost calculation.
type Allocation struct {
	Service        string
	Region         string
	HoursPerMonth  float64
	DataTransferGB float64
	StorageGB      float64
}

// Window represents a cost comparison time window.
type Window struct {
	StartMonth int // 1-36 (month 1 = first month of analysis)
	EndMonth   int // 1-36
}

// ComparisonResult holds the cost comparison results for one provider.
type ComparisonResult struct {
	Provider         string
	Service          string
	Region           string
	MonthlyCosts     []float64 // Cost per month (index 0 = month 1)
	Total36MonthCost float64
	AverageMonthly   float64
	Breakdown        CostBreakdown
	IsCheapest       bool
}

// CostBreakdown provides detailed cost components.
type CostBreakdown struct {
	ComputeCost      float64
	StorageCost      float64
	DataTransferCost float64
	FixedFeeCost     float64
	Discounts        float64
}

// NewCostModel creates a new cost model with the given parameters.
func NewCostModel(provider, service, region string, hourlyRate, monthlyFee, dataTransferRate, storageRate float64) *CostModel {
	return &CostModel{
		Provider:         provider,
		Service:          service,
		Region:           region,
		HourlyRate:       hourlyRate,
		MonthlyFee:       monthlyFee,
		DataTransferRate: dataTransferRate,
		StorageRate:      storageRate,
	}
}

// AddDiscountTier adds a volume discount tier to the cost model.
func (cm *CostModel) AddDiscountTier(minUsage, discountPct float64) {
	cm.DiscountTiers = append(cm.DiscountTiers, DiscountTier{
		MinUsage:    minUsage,
		DiscountPct: discountPct,
	})
}

// CalculateMonthlyCost computes the monthly cost for an allocation.
func (cm *CostModel) CalculateMonthlyCost(alloc Allocation) (float64, CostBreakdown) {
	// Compute cost based on hours
	computeCost := cm.HourlyRate * alloc.HoursPerMonth

	// Storage cost
	storageCost := cm.StorageRate * alloc.StorageGB

	// Data transfer cost
	dataTransferCost := cm.DataTransferRate * alloc.DataTransferGB

	// Fixed monthly fee
	fixedFeeCost := cm.MonthlyFee

	// Subtotal before discounts
	subtotal := computeCost + storageCost + dataTransferCost + fixedFeeCost

	// Apply discount based on total usage (hours + GB as proxy)
	totalUsage := alloc.HoursPerMonth + alloc.DataTransferGB + alloc.StorageGB
	discountPct := cm.getDiscountPct(totalUsage)
	discountAmount := subtotal * (discountPct / 100.0)

	total := subtotal - discountAmount

	breakdown := CostBreakdown{
		ComputeCost:      computeCost,
		StorageCost:      storageCost,
		DataTransferCost: dataTransferCost,
		FixedFeeCost:     fixedFeeCost,
		Discounts:        discountAmount,
	}

	return total, breakdown
}

// getDiscountPct returns the applicable discount percentage for a given usage.
func (cm *CostModel) getDiscountPct(usage float64) float64 {
	bestPct := 0.0
	for _, tier := range cm.DiscountTiers {
		if usage >= tier.MinUsage && tier.DiscountPct > bestPct {
			bestPct = tier.DiscountPct
		}
	}
	return bestPct
}

// CompareProviders computes cost comparison across multiple providers for one window.
func CompareProviders(models []*CostModel, alloc Allocation, window Window) []ComparisonResult {
	var results []ComparisonResult

	// An inverted window would otherwise panic on make([]float64, negative).
	if window.EndMonth < window.StartMonth {
		return results
	}

	for _, model := range models {
		monthlyCosts := make([]float64, window.EndMonth-window.StartMonth+1)
		var totalCost float64
		var breakdown CostBreakdown

		for m := window.StartMonth; m <= window.EndMonth; m++ {
			cost, bd := model.CalculateMonthlyCost(alloc)
			monthlyCosts[m-window.StartMonth] = cost
			totalCost += cost
			breakdown = bd // Last month's breakdown (same each month for steady state)
		}

		avgMonthly := totalCost / float64(len(monthlyCosts))

		results = append(results, ComparisonResult{
			Provider:         model.Provider,
			Service:          model.Service,
			Region:           model.Region,
			MonthlyCosts:     monthlyCosts,
			Total36MonthCost: totalCost,
			AverageMonthly:   avgMonthly,
			Breakdown:        breakdown,
		})
	}

	// Sort by total cost (cheapest first) and mark cheapest
	sort.Slice(results, func(i, j int) bool {
		return results[i].Total36MonthCost < results[j].Total36MonthCost
	})
	if len(results) > 0 {
		results[0].IsCheapest = true
	}

	return results
}

// SavingsAnalysis calculates savings between the cheapest and each other provider.
func SavingsAnalysis(results []ComparisonResult) []SavingsResult {
	if len(results) == 0 {
		return nil
	}

	cheapest := results[0]
	var analysis []SavingsResult

	for _, r := range results {
		savings := r.Total36MonthCost - cheapest.Total36MonthCost
		savingsPct := 0.0
		if r.Total36MonthCost > 0 {
			savingsPct = (savings / r.Total36MonthCost) * 100.0
		}

		analysis = append(analysis, SavingsResult{
			Provider:             r.Provider,
			Region:               r.Region,
			Total36MonthCost:     r.Total36MonthCost,
			SavingsVsCheapest:    savings,
			SavingsPctVsCheapest: savingsPct,
			IsCheapest:           r.Provider == cheapest.Provider && r.Region == cheapest.Region,
		})
	}

	return analysis
}

// SavingsResult holds savings comparison for one provider.
type SavingsResult struct {
	Provider             string
	Region               string
	Total36MonthCost     float64
	SavingsVsCheapest    float64
	SavingsPctVsCheapest float64
	IsCheapest           bool
}

// FormatCurrency formats a float64 as USD currency.
func FormatCurrency(v float64) string {
	return fmt.Sprintf("$%.2f", v)
}

// GenerateReport produces a human-readable comparison report.
func GenerateReport(results []ComparisonResult, analysis []SavingsResult, window Window) string {
	if len(results) == 0 {
		return "No results to report."
	}

	cheapest := results[0]

	var s string
	s += fmt.Sprintf("Cloud Cost Comparison Report\n")
	s += fmt.Sprintf("============================\n\n")
	s += fmt.Sprintf("Window: Months %d-%d (36-month analysis)\n\n", window.StartMonth, window.EndMonth)

	s += fmt.Sprintf("36-Month Total Cost by Provider:\n")
	s += fmt.Sprintf("--------------------------------\n")
	for _, r := range results {
		marker := ""
		if r.IsCheapest {
			marker = "  <-- CHEAPEST"
		}
		s += fmt.Sprintf("  %-20s %-15s %s%s\n", r.Provider, r.Region, FormatCurrency(r.Total36MonthCost), marker)
	}

	s += fmt.Sprintf("\nMonthly Cost Breakdown (First 6 Months):\n")
	s += fmt.Sprintf("----------------------------------------\n")
	s += fmt.Sprintf("  %-20s %-15s %-12s %-12s %-12s %-12s %-12s\n",
		"Provider", "Region", "Month 1", "Month 2", "Month 3", "Month 4", "Month 5")
	for _, r := range results {
		s += fmt.Sprintf("  %-20s %-15s ", r.Provider, r.Region)
		for i := 0; i < 5 && i < len(r.MonthlyCosts); i++ {
			s += fmt.Sprintf("%-12s", FormatCurrency(r.MonthlyCosts[i]))
		}
		s += "\n"
	}

	s += fmt.Sprintf("\nSavings Analysis:\n")
	s += fmt.Sprintf("-----------------\n")
	for _, a := range analysis {
		if a.IsCheapest {
			s += fmt.Sprintf("  %-20s %-15s %s (CHEAPEST)\n", a.Provider, a.Region, FormatCurrency(a.Total36MonthCost))
		} else {
			s += fmt.Sprintf("  %-20s %-15s %s (save %s = %.1f%% vs cheapest)\n",
				a.Provider, a.Region, FormatCurrency(a.Total36MonthCost),
				FormatCurrency(a.SavingsVsCheapest), a.SavingsPctVsCheapest)
		}
	}

	s += fmt.Sprintf("\nCost Breakdown (Cheapest: %s %s):\n", cheapest.Provider, cheapest.Region)
	s += fmt.Sprintf("----------------------------------\n")
	b := cheapest.Breakdown
	s += fmt.Sprintf("  Compute:     %s\n", FormatCurrency(b.ComputeCost))
	s += fmt.Sprintf("  Storage:     %s\n", FormatCurrency(b.StorageCost))
	s += fmt.Sprintf("  Data Transfer: %s\n", FormatCurrency(b.DataTransferCost))
	s += fmt.Sprintf("  Fixed Fee:   %s\n", FormatCurrency(b.FixedFeeCost))
	s += fmt.Sprintf("  Discounts:   -%s\n", FormatCurrency(b.Discounts))

	return s
}
