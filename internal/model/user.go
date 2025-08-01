package model

type User struct {
	ID    int64  `xml:"id"`
	Name  string `xml:"name"`
	Email string `xml:"email"`
}
