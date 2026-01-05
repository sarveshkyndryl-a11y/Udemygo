package bank

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)
const accountfile string = "balance.txt"
func Bank() {
	accountBalance, err := Readingfromfile()
	if err !=nil{
		fmt.Println("Error occured ")
		fmt.Println(err)
		fmt.Println("----------")
		
	}
	BankFunction(accountBalance)
}
func Readingfromfile()(float64,error){
	data , err := os.ReadFile(accountfile)
	if err !=nil {
		return 1000 ,errors.New("Could not read file ")
	}
	balanceText := string(data)
	balance, err := strconv.ParseFloat(balanceText,64)
	if err!= nil{
		return 1000,errors.New("Cant convert it to Float")
	}
	return balance ,err

}
func Writingtoafile(balance float64){
	balanceText := fmt.Sprint(balance)
	os.WriteFile(accountfile,[]byte(balanceText),0644)
}

func BankFunction(accountBalance float64) {
	fmt.Println("Welcome to Bank ABC")

	for {
		choisetemplate()

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			fmt.Printf("Your account balance is ₹%.2f\n", accountBalance)

		case 2:
			fmt.Print("Enter amount to withdraw: ")
			var withdraw float64
			fmt.Scan(&withdraw)

			if withdraw > accountBalance {
				fmt.Println(" Insufficient balance")
				continue
			}

			accountBalance = accountBalance - withdraw
			fmt.Printf(" Remaining balance: ₹%.2f\n", accountBalance)
			Writingtoafile(float64(accountBalance))
		case 3:
			fmt.Print("Enter amount to deposit: ")
			var deposit float64
			fmt.Scan(&deposit)

			accountBalance = accountBalance + deposit
			fmt.Printf(" Updated balance: ₹%.2f\n", accountBalance)
			Writingtoafile(float64(accountBalance))


		case 4:
			fmt.Println("Thank you for choosing our bank")
			fmt.Println("Have a great day ")
			return

		default:
			fmt.Println(" Invalid choice, try again")
		}
	}
}
