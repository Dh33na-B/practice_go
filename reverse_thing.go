package main

import (
	"errors"
	"fmt"
)

func reverse_slice(arr []int) {
	n := len(arr)
	for i := 0; i < n/2; i++ {
		arr[i], arr[n-i-1] = arr[n-i-1], arr[i]
	}
}

func insert_ele(arr []int, ele int, pos int) ([]int, error) {

	if pos < 0 || pos > len(arr) {
		return arr, errors.New("Index out of Bound")
	}

	arr = append(arr[:pos], append([]int{ele}, arr[pos:]...)...)

	return arr, nil
}

func del_ele(arr []int, pos int) ([]int, error) {

	if pos < 0 || pos > len(arr) {
		return arr, errors.New("Index out of Bound")
	}
	arr = append(arr[:pos], arr[pos+1:]...)

	return arr, nil
}

func main() {
	/*
		// Arrays and Slices
		var n int
		fmt.Print("Enter a number: ")
		fmt.Scan(&n)

		arr := make([]int, n)

		for i := 0; i < n; i++ {
			fmt.Scan(&arr[i])
		}

		fmt.Println("Array: ", arr)

		reverse_slice(arr)
		fmt.Println("Reversed: ", arr)

		var temp int
		fmt.Print("Enter num to insert: ")
		fmt.Scan(&temp)

		var pos int
		fmt.Print("Enter the pos: ")

		fmt.Scan(&pos)

		arr, err := insert_ele(arr, temp, pos)

		if err != nil {
			fmt.Println("Error : ", err)
		}

		fmt.Println(arr)

		arr, err = del_ele(arr, pos)

		if err != nil {
			fmt.Println("Error : ", err)
		}
		for _, val := range arr {
			fmt.Print(val)
			fmt.Print(" ")
		}*/
	//	fmt.Println()

	// Maps

	nums := [10]int{1, 1, 2, 3, 4, 4, 5, 5, 0, -1}
	freq := make(map[int]int)
	for _, v := range nums {
		freq[v]++
	}
	fmt.Println(freq)

}
