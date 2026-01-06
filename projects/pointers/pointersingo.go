package pointers

import "fmt"

func Pointers(){
	var age int = 32
	// var agepointer *int = &age
	fmt.Println("Your age you have entered is",age)
	changetoadultage(&age)
		fmt.Println("Your age you have changed is",age)
	fmt.Println("Pointers")
}
func changetoadultage(age *int){
	*age = *age-18

}