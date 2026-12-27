package main

import "slices"

func evenValues(values []int) []int {
	result := make([]int, 0, len(values))
	for _, value := range values {
		if value%2 == 0 {
			result = append(result, value)
		}
	}
	return result
}

func appendCopy(values []int, value int) []int {
	result := slices.Clone(values)
	return append(result, value)
}

func sortedStringKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func wordCounts(words []string) map[string]int {
	counts := make(map[string]int, len(words))
	for _, word := range words {
		counts[word]++
	}
	return counts
}
