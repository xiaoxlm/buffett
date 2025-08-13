package dcf

import "math"

// DCF 计算未来 years 年后现金流的折现市值
func DCF(nowProfit, profitGrowthRate, years, discountRate, safeDiscount float64) float64 {
	// 累加每年折现后的利润
	valuation := 0.0
	profit := nowProfit
	for i := 1; i <= int(years); i++ {
		// 计算第i年的利润
		profit = profit * (1 + profitGrowthRate)
		// 计算第i年的折现值
		discountedProfit := profit
		if discountRate > 0 {
			discountedProfit = profit / math.Pow(1+discountRate, float64(i))
		}

		valuation += discountedProfit
	}
	return valuation * safeDiscount
}
