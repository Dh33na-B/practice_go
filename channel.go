package main

import (
    "fmt"
    "sync"
)

func worker(id int, ch chan int, wg *sync.WaitGroup) {
    defer wg.Done()
    ch <- id * 2 // send result to channel
}

func main() {
    ch := make(chan int, 3) // buffered channel
    var wg sync.WaitGroup

    for i := 1; i <= 3; i++ {
        wg.Add(1)
        go worker(i, ch, &wg)
    }

    wg.Wait()
    close(ch) // close channel after all workers done

    for val := range ch { // read results
        fmt.Println("Result:", val)
    }
}

