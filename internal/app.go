package internal

import (
	"domain-checker/internal/discord"
	"domain-checker/internal/server"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/asaskevich/govalidator"
	"github.com/bwmarrin/discordgo"
)

// Config App Config
var Config = GetConfig()

// DB database
var DB, _ = DBConnect()

func notificationHandler(nType string, opts string) (bool, error) {
	if nType != "registration" || nType != "expiry" || nType != "update" {
		return false, errors.New("Unknown Notification type")
	}

	fmt.Println(nType)

	return true, nil
}

// MessageHandler handles messages from guilds
func MessageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	timer := Timer()
	timer.Start()

	commandPrefix := Config.Discord.CommandPrefix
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

	if command == "" {
		whoisData, _, err := GetWhois(domain)

		if err != nil {
			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%s Could not communicate with whois server, please try again later", m.Author.Mention()))
			return
		}

		endTimeUnix := timer.Duration()

		embed := WhoisToEmbed(whoisData)
		embed.Description = fmt.Sprintf("``Server: %s``", whoisData.Server)
		embed.Footer.Text = fmt.Sprintf("Request took %d seconds", endTimeUnix)
		s.ChannelMessageSend(m.ChannelID, m.Author.Mention())
		s.ChannelMessageSendEmbed(m.ChannelID, &embed)
		return
	}

	fmt.Println(action, opts)

	switch command {
	case "expiry":
		notificationHandler(command, opts)
		break
	case "registration":
		notificationHandler(command, opts)
		break
	default:
		s.ChannelMessageSend(m.ChannelID, m.Author.Mention())
		break
	}

	s.ChannelMessageSend(m.ChannelID, "Noice")
}

// InitApp initializes app
func InitApp() {
	discordSession := discord.CreateDiscordSession(Config.Discord.BotToken)
	discordSession.AddHandler(MessageHandler)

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
