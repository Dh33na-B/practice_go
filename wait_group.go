package main

import (
    "fmt"
    "time"
    "sync"
)

func worker(id int,wg *sync.WaitGroup){
    defer wg.Done()
    fmt.Println("Worker",id,"starting")
    time.Sleep(time.Second)
    fmt.Println("Worker",id,"done")
}

func main(){
    
    wg sync.WaitGroup

    for i:=0;i<=3;i++{
        wg.add(1)
        go worker(i,&wg)
    }

    wg.Wait()
    fmt.Println("All workers done")

}
