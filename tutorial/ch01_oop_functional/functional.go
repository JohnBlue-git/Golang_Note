package main

func mapValues[T, U any](values []T, transform func(T) U) []U {
	result := make([]U, 0, len(values))
	for _, value := range values {
		result = append(result, transform(value))
	}
	return result
}

func filterValues[T any](values []T, keep func(T) bool) []T {
	result := make([]T, 0, len(values))
	for _, value := range values {
		if keep(value) {
			result = append(result, value)
		}
	}
	return result
}

func makeMultiplier(factor int) func(int) int {
	return func(value int) int {
		return value * factor
	}
}
