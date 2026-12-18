package Solution

import (
	"reflect"
	"strconv"
	"testing"
)

func TestSolution(t *testing.T) {
	//	测试用例
	cases := []struct {
		name       string
		nums, cost []int
		k          int
		expect     int64
	}{
		{"TestCase1", []int{3, 1, 4}, []int{4, 6, 6}, 1, 110},
		{"TestCase2", []int{4, 8, 5, 1, 14, 2, 2, 12, 1}, []int{7, 2, 8, 4, 2, 2, 1, 1, 2}, 7, 985},
	}

	//	开始测试
	for i, c := range cases {
		t.Run(c.name+" "+strconv.Itoa(i), func(t *testing.T) {
			got := Solution(c.nums, c.cost, c.k)
			if !reflect.DeepEqual(got, c.expect) {
				t.Fatalf("expected: %v, but got: %v, with inputs: %v %v %v",
					c.expect, got, c.nums, c.cost, c.k)
			}
		})
	}
}

// 压力测试
func BenchmarkSolution(b *testing.B) {
}

// 使用案列
func ExampleSolution() {
}
