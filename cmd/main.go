package main

import (
	"fmt"

	"github.com/abode1234/learn-how-thing/internal/ch1"
)

func main() {
	// Simple Search && Binary Search
	fmt.Println(ch1.SimpleSearch([]int{1, 2, 3, 4, 5}, 3))
	fmt.Println(ch1.BinarySearch([]int{1, 2, 3, 4, 5}, 8))

	// (Running time & Big O notation)
	for _, n := range []int{100,1000, 1_000_000_000} {
		fmt.Println(n, ch1.SimpleSteps(n))
		fmt.Println(n, ch1.BinarySteps(n))
	}
	for _, n := range []int{100, 1_000, 1_000_000} {
		list := make([]int, n)
		for i := range list {
			list[i] = i + 1 
		}

		simple, binary := ch1.Compare(list, n)
		fmt.Println(n, simple, binary)
	}


	fmt.Println(ch1.FoldSteps(16))

	// test the WorstByTrying(list []int) for list of list size 128 و256 و512
		for _, size := range []int{128, 256, 512} {
		list := make([]int, size)
		for i := range list {
			list[i] = i + 1
		}
		fmt.Println("WorstByTrying for size", size, ":", ch1.WorstByTrying(list))
	}

	fmt.Println(ch1.Digits(10))
	fmt.Println(ch1.Factorial(4))

	fmt.Println(ch1.BinarySearch1([]int{1, 3,2}, 2))

}


