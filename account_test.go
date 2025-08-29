package main

import "testing"

func TestRegisterAccount(t *testing.T) {
	account := &Account{
		Username: "test",
		Password: "test",
	}
	RegisterAccount(account)
	

}
