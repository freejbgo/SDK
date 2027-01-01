package httpapi

import (
	"reflect"
	"testing"
)

func TestDedupeInts(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"empty", nil, nil},
		{"single", []int{80}, []int{80}},
		{"sorted_unique", []int{1, 2, 3}, []int{1, 2, 3}},
		{"adjacent_dupes", []int{8080, 8080, 9090}, []int{8080, 9090}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := dedupeInts(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("dedupeInts(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}