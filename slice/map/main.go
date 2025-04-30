package main

import (
	"fmt"
	"strings"

	"github.com/samber/lo"
)

func main() {
	result := lo.Map([]string{"a", "b"}, func(T string, x int) string {
		return strings.ToUpper(T)
	})
	fmt.Println(result)

	result1 := lo.Map([]int8{1, 2}, func(T int8, x int) string {
		return fmt.Sprintf("%d", T*10)
	})
	fmt.Println(result1)
}
