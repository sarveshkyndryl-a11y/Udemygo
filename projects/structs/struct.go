package structs


import (
	"fmt"
	"time"
)
type User struct {
	firstName string
	lastName string
	birthdate string
	createdAt time.Time
}
func newStruct(userfirstName,userlastName,userbirthdate string) *User{
	return  &User{
		firstName: userfirstName,
		lastName: userlastName,
		birthdate: userbirthdate,
		createdAt: time.Now(),
	}
}

func Structsproject() {
	userfirstName := getUserData("Please enter your first name: ")
	userlastName := getUserData("Please enter your last name: ")
	userbirthdate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")
	var userInfo *User
	userInfo = newStruct(userfirstName,userlastName,userbirthdate)

	// ... do something awesome with that gathered data!

userInfo.printoutput()
userInfo.clearinfo()
userInfo.printoutput()
	
}
func (u *User) printoutput(){
	fmt.Println(u.firstName,u.lastName, u.birthdate)

}
func (u *User)clearinfo(){
	u.firstName = ""
	u.lastName = ""
	u.birthdate = ""
}


func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scan(&value)
	return value
}
