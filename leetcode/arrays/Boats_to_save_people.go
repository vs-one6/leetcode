package main

import (
	"fmt"
	"sort"
)

func main() {
	limit := 4
	peopleweight := []int{3, 2, 1, 2}
	sort.Ints(peopleweight)
	l := 0
	n := len(peopleweight)
	r := n - 1
	boats := 0
	for r < l {
		if peopleweight[l]+peopleweight[r] <= limit {
			boats++
			r--
			l++
		} else {
			boats++
			r--
		}

	}
	fmt.Printf("number of min boats required %d", boats)

}
