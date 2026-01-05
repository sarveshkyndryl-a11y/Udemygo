package bank

import "fmt"

func choisetemplate(){
	fmt.Println("\nWhat action do you want to perform")
		fmt.Println("1. Check Balance")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Deposit")
		fmt.Println("4. Exit")
		fmt.Print("Enter choice (1-4): ")
}