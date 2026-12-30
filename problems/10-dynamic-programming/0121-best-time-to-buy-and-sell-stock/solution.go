package lc0121

// maxProfit 只扫描一次：用历史最低价当作买入价，当前价卖出得到候选利润。
func maxProfit(prices []int) int {
	if len(prices) < 2 {
		return 0
	}
	minPrice := prices[0]
	best := 0
	for _, p := range prices[1:] {
		if p-minPrice > best {
			best = p - minPrice
		}
		if p < minPrice {
			minPrice = p
		}
	}
	return best
}

// maxProfitDP 用两个状态表示第 i 天结束后的最优收益：
// hold 表示手里还持有股票时的最大收益（买入记为负收益），cash 表示空仓时的最大收益。
func maxProfitDP(prices []int) int {
	if len(prices) == 0 {
		return 0
	}
	hold, cash := -prices[0], 0
	for _, p := range prices[1:] {
		// 先更新 cash，确保用的是前一天持有的状态，避免同一天既买又卖。
		cash = max(cash, hold+p)
		hold = max(hold, -p)
	}
	return cash
}
