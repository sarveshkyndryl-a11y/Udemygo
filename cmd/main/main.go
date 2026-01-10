package main

import (
	"fmt"
	// "math"
	"learngo/projects/bank"
	"learngo/projects/investment"
	// "learngo/projects/pointers"
	// "learngo/projects/structs"
	// "learngo/projects/notetakingapp"
	// "learngo/projects/interfacego"
	// "learngo/projects/array"
	// "learngo/projects/functions"
	// "learngo/projects/tax"
	"learngo/projects/concurrency"
)

func main() {
	
	// investmentdetails()
	// bankdetails()
	// pointers.Pointers()
	// structs.Structsproject()
	// notetakingapp.Notes()
	
	// user:= interfacego.Logit()
	// admins  := interfacego.Logitadmin()
	// interfacego.Doaction(user)
	// interfacego.Doaction(admins)
	// array.Main()
	// functions.Dofunction()
	// tax.Taxes()
	concurrency.Main()


}



func bankdetails(){
      fmt.Println("Hello User")
	  bank.Bank()
}
func investmentdetails(){
	fmt.Println("This shows the Ivestment Project")
	investment.Investment()

}