package piscine

import "sort"

func SortWordArr(a []string) {
	sort.Slice(a, func(i, j int) bool {
		return a[i] < a[j]
	})
}
