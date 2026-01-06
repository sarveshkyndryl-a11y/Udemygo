package main

import (
	"fmt"
	// "math"
	"learngo/projects/bank"
	"learngo/projects/investment"
	// "learngo/projects/pointers"
	"learngo/projects/structs"
)

func main() {
	
	// investmentdetails()
	// bankdetails()
	// pointers.Pointers()
	structs.Structsproject()
	
}



func bankdetails(){
      fmt.Println("Hello User")
	  bank.Bank()
}
func investmentdetails(){
	fmt.Println("This shows the Ivestment Project")
	investment.Investment()

}