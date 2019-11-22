package discord

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

// CreateDiscordClient creates discord client
func CreateDiscordClient(botToken string) *discordgo.Session {
	discordClient, err := discordgo.New("Bot " + botToken)

	if err != nil {
		log.Fatal("Error creating discord session\n", err)
	}

	err = discordClient.Open()

	if err != nil {
		log.Fatal("Error opening discord connection\n", err)
	}

	fmt.Println("Bot is running.")

	return discordClient
}
