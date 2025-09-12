package main

import "fmt"


type Animal interface{
    Speak() string 
}

type Dog struct{
    Name string 
}

type Cat struct{
    Name string 
}

func (d Dog) Speak() string{
    return "bow bow"
}

func (c Cat) Speak() string{
    return "mewo mewo"
}

func main(){
    var a Animal

    a=Dog{Name:"Buddy"}
    fmt.Println(a.Speak())
    
    a=Cat{Name:"Buddi"}
    fmt.Println(a.Speak())

}
