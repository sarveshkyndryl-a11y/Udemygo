package investment
import (
	"fmt"
	"math"
)
const inflationRate = 7.0
func Investment(){
	investmentValue := getUserInput("Enter how much you are going to invest : ")
	expectedReturn := getUserInput("Enter the expected return per year : ")
	years := getUserInput("Enter the number of years you are going to invest : ")


	futureRealValue,futureValue := FutureInvestment(investmentValue,expectedReturn,years)
	fmt.Printf("Future Value: %.2f \n", futureValue)
	fmt.Printf("Real Value (after inflation): %.2f \n", futureRealValue)

}

func getUserInput(inputinfo string)(float64){
	var values float64
	fmt.Print(inputinfo)
	fmt.Scan(&values)
	return values
	
}
func FutureInvestment(investmentValue,expectedReturn,years float64)(float64,float64){
	futureValue := investmentValue *
		math.Pow(1+(expectedReturn/100), years)

	futureRealValue := futureValue /
		math.Pow(1+(inflationRate/100), years)
	return futureRealValue,futureValue

}