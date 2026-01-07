package userstruct

import ("time"
"errors"
"fmt")
type User struct {
	firstName string
	lastName string
	birthdate string
	createdAt time.Time
}
type Admin struct{
	email string
	password string
	User
}

func NewStruct(userfirstName,userlastName,userbirthdate string) (*User,error){
	if userfirstName == "" || userlastName == ""{
		return nil,errors.New("User first and last name not found")


	}
	return  &User{
		firstName: userfirstName,
		lastName: userlastName,
		birthdate: userbirthdate,
		createdAt: time.Now(),
	},nil
}

func NewAdmin(email,password string)Admin{
	return Admin{
		email: email,
		password: password,
		User: User{
			firstName: "admin",
			lastName: ".",
			birthdate: "",
		},
	}
}
func (u *User) Printoutput(){
	fmt.Println(u.firstName,u.lastName, u.birthdate)

}
func (u *User)Clearinfo(){
	u.firstName = ""
	u.lastName = ""
	u.birthdate = ""
}