package Solution

func gcd(x, y int64) int64 {
	for y != 0 {
		x, y = y, x%y
	}
	return x
}

func lcm(x, y int64) int64 {
	return x / gcd(x, y) * y
}

func Solution(n int, a int, b int, c int) int {
	a64, b64, c64, n64 := int64(a), int64(b), int64(c), int64(n)

	ab := lcm(a64, b64)
	ac := lcm(a64, c64)
	bc := lcm(b64, c64)
	abc := lcm(ab, c64)

	count := func(x int64) int64 {
		return x/a64 + x/b64 + x/c64 -
			x/ab - x/ac - x/bc +
			x/abc
	}

	var left, right int64 = 1, 2_000_000_000
	for left < right {
		mid := left + (right-left)/2
		if count(mid) >= n64 {
			right = mid
		} else {
			left = mid + 1
		}
	}

	return int(left)
}
