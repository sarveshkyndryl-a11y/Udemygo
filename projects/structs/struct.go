package structs


import (

	"fmt"
	"learngo/projects/userstruct"

)


func Structsproject() {
	userfirstName := getUserData("Please enter your first name: ")
	userlastName := getUserData("Please enter your last name: ")
	userbirthdate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")
	var userInfo *userstruct.User
	var admin userstruct.Admin
	admin = userstruct.NewAdmin("admin@gmail.com","123")
	userInfo,err := userstruct.NewStruct(userfirstName,userlastName,userbirthdate)
	if err !=nil{
		fmt.Println(err)
		return
	}
	// ... do something awesome with that gathered data!

userInfo.Printoutput()
userInfo.Clearinfo()

userInfo.Printoutput()
admin.User.Printoutput()	
admin.Printoutput()
}



func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scanln(&value)
	return value
}
