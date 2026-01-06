package fileops
import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func Readingfromfile(fileName string)(float64,error){
	data , err := os.ReadFile(fileName)
	if err !=nil {
		return 1000 ,errors.New("Could not read file ")
	}
	value := string(data)
	floatvalue, err := strconv.ParseFloat(value,64)
	if err!= nil{
		return 1000,errors.New("Cant convert it to Float")
	}
	return floatvalue ,err

}
func Writingtoafile(balance float64,fileName string){
	value := fmt.Sprint(balance)
	os.WriteFile(fileName,[]byte(value),0644)
}