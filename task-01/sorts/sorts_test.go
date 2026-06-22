package sorts

import (
	"reflect"
	"testing"
)

type sortFunc func([]int)

func TestSortFunctions(t *testing.T) {
	sortFuncs := map[string]sortFunc{
		"BubbleSort":    BubbleSort,
		"InsertionSort": InsertionSort,
		"MergeSort":     MergeSort,
	}

	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "empty slice",
			input: []int{},
			want:  []int{},
		},
		{
			name:  "one element",
			input: []int{1},
			want:  []int{1},
		},
		{
			name:  "already sorted",
			input: []int{1, 2, 3, 4, 5},
			want:  []int{1, 2, 3, 4, 5},
		},
		{
			name:  "reverse order",
			input: []int{5, 4, 3, 2, 1},
			want:  []int{1, 2, 3, 4, 5},
		},
		{
			name:  "duplicates",
			input: []int{4, 2, 4, 1, 2},
			want:  []int{1, 2, 2, 4, 4},
		},
		{
			name:  "negative numbers",
			input: []int{-3, 5, -1, 0, 2},
			want:  []int{-3, -1, 0, 2, 5},
		},
		{
			name:  "same elements",
			input: []int{7, 7, 7, 7},
			want:  []int{7, 7, 7, 7},
		},
		{
			name:  "from example",
			input: []int{542, -565, 531, -294, -56, 14, 270, -51, -914, 605, -117, -768, 331, 708, -603, 84, -548, 579, 434, 751, 592, -349, 408, -602, 721, 909, 170, -432, -970, -171, -972, 316, 405, -676, -929, -795, -682, -646, 46, -609, -84, 180, -158, -662, -384, 854, -721, 39, 180, -197, -818, -946, -529, -555, -36, -853, -322, 540, -936, -919, 473, 978, 782, 586, 869, 333, -977, -548, -789, 988, -393, 807, -609, 997, 824, -480, -205, -576, 856, 494, 131, 40, -601, 467, 221, -640, 34, -220, 482, 948, 523, -27, -771, -914, 438, 957, 205, -411, -749, -723},
			want:  []int{-977, -972, -970, -946, -936, -929, -919, -914, -914, -853, -818, -795, -789, -771, -768, -749, -723, -721, -682, -676, -662, -646, -640, -609, -609, -603, -602, -601, -576, -565, -555, -548, -548, -529, -480, -432, -411, -393, -384, -349, -322, -294, -220, -205, -197, -171, -158, -117, -84, -56, -51, -36, -27, 14, 34, 39, 40, 46, 84, 131, 170, 180, 180, 205, 221, 270, 316, 331, 333, 405, 408, 434, 438, 467, 473, 482, 494, 523, 531, 540, 542, 579, 586, 592, 605, 708, 721, 751, 782, 807, 824, 854, 856, 869, 909, 948, 957, 978, 988, 997},
		},
	}

	for sortName, sortFunction := range sortFuncs {
		t.Run(sortName, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					got := make([]int, len(tt.input))
					copy(got, tt.input)

					sortFunction(got)

					if !reflect.DeepEqual(got, tt.want) {
						t.Errorf(
							"%s(%v) = %v, want %v",
							sortName,
							tt.input,
							got,
							tt.want,
						)
					}
				})
			}
		})
	}
}
