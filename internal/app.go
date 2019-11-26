package internal

import (
	"domain-checker/internal/server"
	"log"
	"net/http"
	"strconv"

	"go.mongodb.org/mongo-driver/mongo"
)

// Config App Config
var Config = GetConfig()

// DB database
var DB *mongo.Database

// InitApp initializes app
func InitApp() {
	log.Println("Starting App...")

	DB, _ = DBConnect()

	discordSession := CreateDiscordSession(Config.Discord.BotToken)
	discordSession.AddHandler(DiscordMessageHandler)

	var t TaskModel

	t.Save()

	defer discordSession.Close()

	// Todo: Add web api for whois
	server := server.CreateServer()

	server.Route("/", "GET", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("It works!"))
	})

	server.Start(strconv.Itoa(Config.ServerPort))
}
