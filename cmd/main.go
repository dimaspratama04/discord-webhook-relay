package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
	relay "yourdomain.com/discord-webhook-relay/WebhookRelay"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("WARNING: failed to load .env file:", err)
	}

	http.HandleFunc("/", relay.WebhookRelay)

	log.Println("server running on :8080")
	http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
