/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"github.com/Dima-salang/thestyx/cmd"
)

func main() {
	account := &Account{
		Username: "test",
		Password: "test",
	}
	RegisterAccount(account)


	cmd.Execute()
}
