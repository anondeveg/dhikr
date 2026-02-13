package main

import (
	"fmt"
	"github.com/anondev/dhikr/internals"
)

func main() {
	bot, err := internals.NewTelegram("8405661895:AAEJMmPMWn4jdpmPRF-m9PXZpyqaeRlW-5Y")
	if err == nil {
		fmt.Println("could not initialize token")
	}
	bot.Run()
}
