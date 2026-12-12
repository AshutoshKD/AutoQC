package pager

import (
	"errors"
	"reflect"
	"testing"
)

func TestPage(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	tests := []struct {
		name          string
		page, perPage int
		want          []int
		wantErr       error
	}{
		{"first", 1, 3, []int{1, 2, 3}, nil},
		{"last partial", 4, 3, []int{10}, nil},
		{"past end (bug report)", 5, 3, []int{}, nil},
		{"far past end", 100, 3, []int{}, nil},
		{"exact end", 2, 5, []int{6, 7, 8, 9, 10}, nil},
		{"page zero", 0, 3, nil, ErrInvalidPage},
		{"negative perPage", 1, -1, nil, ErrInvalidPage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Page(items, tc.page, tc.perPage)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPageEmptyItems(t *testing.T) {
	got, err := Page([]string(nil), 1, 10)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}
