package main

import (
	"fmt"
	"math"

	"github.com/samber/lo"
)

func main() {

	over1_int := func(T, x int) bool { return T > 1 }

	over10_int := func(T, x int) bool { return T > 10 }

	result_int := lo.Filter([]int{1, 2, 3}, over1_int)
	fmt.Println(result_int)

	result_int2 := lo.Filter([]int{1, 20, 30, 100}, over10_int)
	fmt.Println(result_int2)

	num_f64 := []float64{1.4, 2.0, 3.23}
	func_ := func(T float64, x int) bool {
		return T > 1 && math.Mod(T, 2.0) != 0
	}
	result_any := lo.Filter(num_f64, func_)
	fmt.Println(result_any)

}
