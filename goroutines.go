package main

import (
	"fmt"
	"time"
    "sort"
)

func sayHello() {
	for i := 1; i <= 5; i++ {
		fmt.Println("Hello", i)
		time.Sleep(100 * time.Millisecond)
	}
}

func srt(arr [7]int) [7]int{
    
    sort.Ints(arr[:])
    return arr
}

func main() {
    
    arr :=[7]int{9,2,0,1,-1,5,7}

	go sayHello() // run concurrently
	fmt.Println("Main function running")
    fmt.Println(time.Second)

    go func(){
        arr=srt(arr)
    }() 
    fmt.Println(arr)
    fmt.Println("Sortered array: ")
    time.Sleep(5 * time.Second) 
    fmt.Println(arr)
}

