package main

import (
	"reflect"
	"testing"
)

func TestCollectionTransformations(t *testing.T) {
	input := []int{5, 2, 4, 3}
	if got := evenValues(input); !reflect.DeepEqual(got, []int{2, 4}) {
		t.Fatalf("evenValues() = %v, want [2 4]", got)
	}
	if got := appendCopy(input, 8); !reflect.DeepEqual(got, []int{5, 2, 4, 3, 8}) {
		t.Fatalf("appendCopy() = %v", got)
	}
	if !reflect.DeepEqual(input, []int{5, 2, 4, 3}) {
		t.Fatalf("appendCopy changed input: %v", input)
	}
}

func TestMapHelpers(t *testing.T) {
	counts := wordCounts([]string{"go", "rust", "go"})
	if counts["go"] != 2 || counts["rust"] != 1 {
		t.Fatalf("wordCounts() = %v", counts)
	}
	if got := sortedStringKeys(counts); !reflect.DeepEqual(got, []string{"go", "rust"}) {
		t.Fatalf("sortedStringKeys() = %v", got)
	}
}
