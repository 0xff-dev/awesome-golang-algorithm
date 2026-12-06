package Solution

import (
	"reflect"
	"strconv"
	"testing"
)

func TestSolution(t *testing.T) {
	//	测试用例
	cases := []struct {
		name    string
		inputs  [][]int
		actions []action
		expect  []int
	}{
		{"TestCase1", [][]int{{5, 7}, {2, 7}, {9, 4}}, []action{
			{'p', ' ', ' '},
			{'u', 9, 7},
			{'p', ' ', ' '},
			{'p', ' ', ' '},
		}, []int{2, 5, 9}},
		{"TestCase2", [][]int{{4, 1}, {7, 2}}, []action{
			{'p', ' ', ' '},
			{'p', ' ', ' '},
			{'p', ' ', ' '},
		}, []int{7, 4, -1}},
	}

	//	开始测试
	for i, c := range cases {
		t.Run(c.name+" "+strconv.Itoa(i), func(t *testing.T) {
			got := Solution(c.inputs, c.actions)
			if !reflect.DeepEqual(got, c.expect) {
				t.Fatalf("expected: %v, but got: %v, with inputs: %v %v",
					c.expect, got, c.inputs, c.actions)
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
