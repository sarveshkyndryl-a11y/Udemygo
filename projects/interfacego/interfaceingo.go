package interfacego

import "fmt"

type User struct{
	name string
}
type Admin struct{
	name string
}
type Loginaction interface{
	Login()
}
type outputtable interface{
	Loginaction
	Display()
}

func (u User) Login(){
	fmt.Printf("Login in as User %v \n",u.name)
}
func (a Admin) Login(){
	fmt.Printf("Login in as Admin %v \n",a.name)
}
func (u User)Display(){
	fmt.Printf("User logged in %v \n",u.name)
}
func (a Admin)Display(){
	fmt.Printf("User logged in %v \n",a.name)
}

func Logit()User{
	return User{
		name:"sarvesh",
	}
}

func Logitadmin()Admin{
	return Admin{
		name:"sarvs admin",
	}
}

func Doaction(l outputtable){
	l.Login()
	l.Display()
	ans := Add(1,2)
	fmt.Println(ans)
}
func Add[T int|float64|string](a,b T)T{
	return  a+b
}