package main

import (
	"fmt"
	// "math"
	"learngo/projects/bank"
	"learngo/projects/investment"
)

func main() {
	
	// investmentdetails()
	bankdetails()
	
	
}



func bankdetails(){
      fmt.Println("Hello User")
	  bank.Bank()
}
func investmentdetails(){
	fmt.Println("This shows the Ivestment Project")
	investment.Investment()

}