package Solution

import (
	"reflect"
	"strconv"
	"testing"
)

func TestSolution(t *testing.T) {
	//	测试用例
	cases := []struct {
		name         string
		n            int
		restrictions [][]int
		requests     [][]int
		expect       []bool
	}{
		{"TestCase1", 3, [][]int{{0, 1}}, [][]int{{0, 2}, {2, 1}}, []bool{true, false}},
		{"TestCase2", 3, [][]int{{0, 1}}, [][]int{{1, 2}, {0, 2}}, []bool{true, false}},
		{"TestCase3", 5, [][]int{{0, 1}, {1, 2}, {2, 3}}, [][]int{{0, 4}, {1, 2}, {3, 1}, {3, 4}}, []bool{true, false, true, false}},
	}

	//	开始测试
	for i, c := range cases {
		t.Run(c.name+" "+strconv.Itoa(i), func(t *testing.T) {
			got := Solution(c.n, c.restrictions, c.requests)
			if !reflect.DeepEqual(got, c.expect) {
				t.Fatalf("expected: %v, but got: %v, with inputs: %v %v %v",
					c.expect, got, c.n, c.restrictions, c.requests)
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
