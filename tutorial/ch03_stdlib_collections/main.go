package main

import (
	"fmt"
	"slices"
)

func main() {
	fixed := [3]string{"Ada", "Grace", "Linus"}
	names := append([]string(nil), fixed[:]...)
	names = append(names, "Ken")

	scores := []int{7, 2, 9, 4, 6}
	evenScores := evenValues(scores)
	slices.Sort(evenScores)

	visits := map[string]int{"home": 12, "docs": 7}
	docsVisits, found := visits["docs"]
	missingVisits, missing := visits["missing"]

	fmt.Println("fixed array:", fixed)
	fmt.Println("resizable slice:", names)
	fmt.Println("sorted even scores:", evenScores)
	fmt.Printf("docs visits: %d (found=%t)\n", docsVisits, found)
	fmt.Printf("missing visits: %d (found=%t)\n", missingVisits, missing)
	fmt.Println("sorted map keys:", sortedStringKeys(visits))
}
