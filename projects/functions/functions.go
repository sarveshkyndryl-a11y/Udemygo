package functions

import "fmt"
type fntype func(int)int

func Dofunction(){
	numbers := []int{1,2,3,4}
	// find1 := depends(&numbers)
	d := createfns(2)
	final := d(5)
	ogdnum := doublenumbers(&numbers,d)
	tripleval := doublenumbers(&numbers,triple)
	fmt.Println(ogdnum,tripleval)

	
	fmt.Println(final)
	fmt.Print(verdiac(numbers...))
}

func verdiac(numbers ...int)int{
	sum :=0
	for _ ,num :=range numbers{
		sum += num
	}
	return sum

}
func doublenumbers(nums *[]int, transform fntype)[]int{
	dnums := []int{}
	for _, num := range *nums{
		dnums = append(dnums, transform(num))

	}
	return dnums
}

func double(val int)int{
	return val *2
}


func triple(val int)int{
	return val *3
} 

func depends(numbs *[]int)fntype{
	if (*numbs)[0] == 1 {
		return double
	}
	return triple


}
func createfns(factors int)func(int)int{
	return func(number int) int {
		return number * factors
	}
}