package main

import (
	"fmt"
	"mall/utils/set"
)

func main() {
	s1 := []int{1, 2, 3, 4, 5}
	s2 := []int{1, 4, 5, 6, 7, 8, 9}
	fmt.Println(set.DiffArray(s1, s2))
}
