package Solution

func Solution(m int, n int, k int) int {
	// 开始的想法: 计算因数，算出贡献值，累加可以知道kth是多少, TLE
	// 猜数字，计算某个x使得小于等于x的数量>=k, 就是目标
	// 有序，mid越大，数字越多，通过lower_bound完成即可
	if m > n {
		m, n = n, m
	}
	countLE := func(mid int) int {
		cnt := 0
		for i := 1; i <= m; i++ {
			// mid/i 就是说[1-i]数字*i 都会小于等于mid, 都是贡献值
			cnt += min(mid/i, n)
		}
		return cnt
	}
	l, r := 1, m*n+1
	for l < r {
		mid := l + (r-l)/2
		if countLE(mid) < k {
			l = mid + 1
		} else {
			r = mid
		}
	}
	return l
}
