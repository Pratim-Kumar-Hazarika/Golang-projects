package main

import "fmt"

type User struct {
	Name    string
	Age     int
	IsAlive bool
	Email   string
}

func main() {
	pratim := User{"Pratim", 27, true, "pratim@google.com"}

	fmt.Println(pratim)

	fmt.Printf("%+v\n", pratim)
	pratim.GetStatus()
	pratim.GetEmailNew()

	fmt.Println("-----")
	fmt.Printf("%+v\n", pratim)
}

func (u User) GetStatus() {
	fmt.Println("IS pratim onlike : ", u.IsAlive)
}

func (u *User) GetEmailNew() {
	u.Email = "pratim@apple.com"
	fmt.Println("Pratim new email is : ", u.Email)
}
