package Solution

const inf3500 int64 = 1 << 60

func Solution(nums []int, cost []int, k int) int64 {
	n := len(nums)
	if n == 0 {
		return 0
	}

	p1 := make([]int64, n+1)
	p2 := make([]int64, n+1)
	for i := 0; i < n; i++ {
		p1[i+1] = p1[i] + int64(nums[i])
		p2[i+1] = p2[i] + int64(cost[i])
	}

	// dp[i] 表示将 nums[i..n-1] 划分为若干子数组的最小总代价
	dp := make([]int64, n+1)
	for i := 0; i < n; i++ {
		dp[i] = inf3500
	}
	dp[n] = 0

	k64 := int64(k)

	for i := n - 1; i >= 0; i-- {
		kSuffixCost := k64 * (p2[n] - p2[i])
		best := inf3500
		for j := i; j < n; j++ {
			curSegCost := p1[j+1] * (p2[j+1] - p2[i])
			total := curSegCost + kSuffixCost + dp[j+1]
			if total < best {
				best = total
			}
		}
		dp[i] = best
	}

	return dp[0]
}
