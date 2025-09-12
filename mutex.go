package main

import (
	"fmt"
	"sync"
)

var counter1 int
var counter2 int 

func main() {
	var wg sync.WaitGroup
    var mu sync.Mutex
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			for j := 0; j < 1000; j++ {
				counter1++
			}
			wg.Done()
		}()
	}

    for i:=0;i<5;i++{
        wg.Add(1)
        go func(){
            for j :=0;j<1000;j++{
                mu.Lock()
                counter2++
                mu.Unlock()
            }
            wg.Done()
        }()
    }

	wg.Wait()
	fmt.Println("Final counter1:", counter1)
    fmt.Println("Final counter2:",counter2)
}

