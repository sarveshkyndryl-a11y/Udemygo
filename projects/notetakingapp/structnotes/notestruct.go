package structnotes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Notes struct{
	Title string`json:title`

	Notes string`json:notes`
}
func New(t,n string)(Notes,error){
	if t == "" || n==""{
	return Notes{},errors.New("Please enter value  ")
}
	return Notes{
		Title: t,
		Notes: n,
	},nil

}

func Display(title ,notes string){
	fmt.Printf("The title for your note is %v \n\n The contents are \n %v ",title,notes)
}

func (note Notes) Save() error{
	filename  := strings.ReplaceAll(note.Title," ","")
	filename = strings.ToLower(filename)+".json"
	json,err := json.Marshal(note)
	if err != nil{
		return err
	}
	return os.WriteFile(filename,json,0644)
}