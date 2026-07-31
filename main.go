package main

import (
	"log"
	"time"

	"github.com/gofor-little/env"
	tele "gopkg.in/telebot.v3"
)

func main() {
	// Loading .env File
	if err := env.Load(".env"); err != nil {
		log.Println("Warning: File .env not found, using system environment")
	}
	pref := tele.Settings{

		Token:  env.Get("TOKEN", ""),
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		log.Fatal(err)
		return
	}

	// Command
	b.Handle("/hello", func(c tele.Context) error {
		return c.Send("Hello!")
	})

	b.Start()
}
