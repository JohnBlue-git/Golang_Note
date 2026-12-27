package main

func classifyScore(score int) string {
	switch {
	case score >= 90:
		return "excellent"
	case score >= 60:
		return "pass"
	default:
		return "retry"
	}
}

func sumThrough(limit int) int {
	total := 0
	for value := 0; value <= limit; value++ {
		total += value
	}
	return total
}
