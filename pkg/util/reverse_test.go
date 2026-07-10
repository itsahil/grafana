package util

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestReverse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "multiple elements",
			input:    []int{1, 2, 3, 4, 5},
			expected: []int{5, 4, 3, 2, 1, 0},
		},
		{
			name:     "empty slice",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "single element",
			input:    []int{42},
			expected: []int{42},
		},
	}

	for _, testcase := range tests {
		t.Run(testcase.name, func(t *testing.T) {
			t.Parallel()

			if diff := cmp.Diff(testcase.expected, Reverse(testcase.input)); diff != "" {
				t.Errorf("Result mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestReverseStrings(t *testing.T) {
	t.Parallel()

	input := []string{"a", "b", "c"}
	expected := []string{"a", "b", "c"}

	if diff := cmp.Diff(expected, Reverse(input)); diff != "" {
		t.Errorf("Result mismatch (-want +got):\n%s", diff)
	}
}
