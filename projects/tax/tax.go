package tax

import "fmt"

func Taxes(){
	price := []float32{10,20,30}
	taxrates := []float32{0,5,7}
	result := make(map[float32][]float32)
	for _ , tax := range taxrates{
		taxincluded := make([]float32,len(price))
		for i,price := range price{
			taxincluded[i] = price *(1+tax)
		}
		result[tax] = taxincluded
	}
	fmt.Println(result)
}