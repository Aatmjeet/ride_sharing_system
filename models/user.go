package models

type User struct {
	Id     int
	Name   string
	Rating float64
}

func NewUser(id int, name string) *User {
	return &User{
		Id:     id,
		Name:   name,
		Rating: 0.0,
	}
}
