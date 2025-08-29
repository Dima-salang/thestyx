package main

type PasswordItem struct {
	ID			string
	Title		string
	Password	string
}


func GetPassword(password *PasswordItem) string {
	return password.Password
}

