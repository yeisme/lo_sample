package main

import (
	"fmt"

	"github.com/samber/lo"
)

func main() {
	sum := lo.Reduce([]int{1, 2, 3, 4}, func(agg int, item int, _ int) int {
		fmt.Println(agg, item)
		return agg + item
	}, 0)

	fmt.Println("Total sum:", sum)
}
