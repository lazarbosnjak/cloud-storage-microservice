package model

type User struct {
	ID   string
	Name string
}

type Group struct {
	ID      string
	Name    string
	Owner   *User
	Members []*User
}
