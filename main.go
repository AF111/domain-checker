package main

import (
	"domain-checker/internal"
	"domain-checker/internal/discord"
	"domain-checker/internal/helpers"
	"domain-checker/internal/server"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/asaskevich/govalidator"
	"github.com/bwmarrin/discordgo"
)

var config = GetConfig()

// MessageHandler handles messages from guilds
func MessageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	commandPrefix := config.Discord.CommandPrefix
	messageSlice := strings.Fields(m.Content)

	// ignore message if from bot or missing commandPrefix
	if m.Author.Bot || messageSlice[0] != commandPrefix {
		return
	}

	var rawDomain string
	var command string
	var action string
	var opts string

	for i := 0; i < len(messageSlice); i++ {
		message := messageSlice[i]

		switch i {
		case 1:
			rawDomain = message
			break
		case 2:
			command = message
			break
		case 3:
			action = message
			break
		case 4:
			opts = message
			break
		}
	}

	var domain string

	urlData, err := url.Parse(rawDomain)

	if err == nil && urlData.Hostname() != "" {
		domain = urlData.Hostname()
	} else if govalidator.IsHost(rawDomain) {
		domain = rawDomain
	}

	if domain == "" {
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%s %s", m.Author.Mention(), "The provided domain is invalid!"))
		return
	}

	if command == "" || command == "v" || command == "verbose" {
		whoisData, err := internal.GetWhois(domain)

		if err != nil {
			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%s Could not communicate with whois server, please try again later", m.Author.Mention()))
			return
		}

		var isVerbose = false

		if strings.ToLower(command) == "v" || strings.ToLower(command) == "verbose" {
			isVerbose = true
		}

		embed := helpers.WhoisToEmbed(whoisData, isVerbose)

		s.ChannelMessageSendEmbed(m.ChannelID, &embed)

		return
	}

	fmt.Println(action, opts)

	/* switch command {
	case "v":
		break
	case "expiry":
		break
	case "registration":
		break
	} */

	s.ChannelMessageSend(m.ChannelID, "Noice")
}

func main() {
	discordClient := discord.CreateDiscordClient(config.Discord.BotToken)
	discordClient.AddHandler(MessageHandler)

	server := server.CreateServer()

	server.Route("/", "GET", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Yeet werks!"))
	})

	server.Start(strconv.Itoa(config.ServerPort))
}
