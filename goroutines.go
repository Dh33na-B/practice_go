package main

import (
	"fmt"
	"time"
)

func sayHello() {
	for i := 1; i <= 5; i++ {
		fmt.Println("Hello", i)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	go sayHello() // run concurrently
	fmt.Println("Main function running")
    fmt.Println(time.Second)
    time.Sleep(5 * time.Second) // wait so goroutine can finish
}

