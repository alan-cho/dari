package solution

import (
	"fmt"
	"testing"
)

func TestIntersperse(t *testing.T) {
	candidate := intersperse
	type test struct {
		actual   interface{}
		expected interface{}
	}
	tests := []test{
		{actual: candidate([]int{}, 7), expected: []int{}},
		{actual: candidate([]int{5, 6, 3, 2}, 8), expected: []int{5, 8, 6, 8, 3, 8, 2}},
		{actual: candidate([]int{2, 2, 2}, 2), expected: []int{2, 2, 2, 2, 2}},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("test num % d", i), func(t *testing.T) {
			if fmt.Sprintf("%v", tc.actual) != fmt.Sprintf("%v", tc.expected) {
				t.Errorf("expected '%s', got '%s'", tc.expected, tc.actual)
			}
		})
	}
}
