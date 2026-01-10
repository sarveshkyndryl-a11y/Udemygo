package array

import "fmt"

func Main() {

type Product struct{
	title string
	id int
	price float64
}
products  := []Product{
	Product{"comb",
             1,
			 2.33,
			},

	Product{"comb2",
             2,
			 2.323,
			},
}
products =append(products, Product{
	"comb3",
            3,
			 2.323,
})
couregoal := []string{}
couregoal = append(couregoal, "do")
couregoal = append(couregoal, "finish")


Hobbies := [3]string{"reading","techknowledge","coding"}
firstelement := Hobbies[0]
newhobbies := Hobbies[1:]

slice1 := newhobbies[0:]
fmt.Print(Hobbies,firstelement,newhobbies,slice1,couregoal,len(couregoal),cap(couregoal),products)


}

// Time to practice what you learned!

// 1) Create a new array (!) that contains three hobbies you have
// 		Output (print) that array in the command line.
// 2) Also output more data about that array:
//		- The first element (standalone)
//		- The second and third element combined as a new list
// 3) Create a slice based on the first element that contains
//		the first and second elements.
//		Create that slice in two different ways (i.e. create two slices in the end)
// 4) Re-slice the slice from (3) and change it to contain the second
//		and last element of the original array.
// 5) Create a "dynamic array" that contains your course goals (at least 2 goals)
// 6) Set the second goal to a different one AND then add a third goal to that existing dynamic array
// 7) Bonus: Create a "Product" struct with title, id, price and create a
//		dynamic list of products (at least 2 products).
//		Then add a third product to the existing list of products.