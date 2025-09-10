package main

import "fmt"

type Details struct {
	Name  string
	Marks []int
}

// Method attached to Details struct
func (d *Details) add_mark(val int) {
	d.Marks = append(d.Marks, val)
}
func (d* Details) average() float64{
    sum:=0
    for _,val:= range d.Marks{
        sum+=val
    }
    return float64(sum)/float64(len(d.Marks))
}
func main() {
	var me Details
	me.Name = "Dheena"

	me.add_mark(100) // now works
	me.add_mark(99)

	fmt.Println("Name:", me.Name)
	fmt.Println("Marks:", me.Marks)

    avg:=me.average()
    fmt.Println("Average : ",avg)
    
}
