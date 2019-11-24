package discord

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

// CreateDiscordSession creates discord session
func CreateDiscordSession(botToken string) *discordgo.Session {
	discordSession, err := discordgo.New("Bot " + botToken)

	if err != nil {
		log.Fatal("Error creating discord session\n", err)
	}

	err = discordSession.Open()

	if err != nil {
		log.Fatal("Error opening discord connection\n", err)
	}

	log.Println("Bot is running.")

	return discordSession
}