package internal

import (
	"domain-checker/internal/enums"
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/asaskevich/govalidator"
	"github.com/bwmarrin/discordgo"
)

// TODO:

type commandConfirm func(commandType string)

func expiryHandler(command string, opts string, userID string, sendConfirmation commandConfirm) {
}

func registrationHandler(command string, opts string, userID string, sendConfirmation commandConfirm) {

}

func updateHandler(command string, opts string, userID string, sendConfirmation commandConfirm) {

}

func validateDomain(validDomain *bool, domain *string, rawDomain string) {
	if !strings.Contains(rawDomain, "https://") && !strings.Contains(rawDomain, "http://") {
		rawDomain = "http://" + rawDomain
	}

	urlData, err := url.Parse(rawDomain)

	if err == nil && urlData.Hostname() != "" {
		if govalidator.IsDNSName(urlData.Hostname()) {
			*domain = urlData.Hostname()
			*validDomain = TLDRegex.MatchString(*domain)
			return
		}
	}

	*domain = ""
	*validDomain = false
}

// DiscordMessageHandler handles messages from guilds
func DiscordMessageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	timer := Timer()
	timer.Start()

	commandPrefix := Config.Discord.CommandPrefix
	messageSlice := strings.Fields(m.Content)
	// passed args length
	argsLen := len(messageSlice)

	// ignore message if from bot or missing commandPrefix
	if m.Author.Bot || messageSlice[0] != commandPrefix {
		return
	}

	var domain string
	var command string
	var opts string

	var validDomain = false

	var askHelp = func(hType string) {
		msg := fmt.Sprintf("%s\nFor help:\t``%s help``", m.Author.Mention(), Config.Discord.CommandPrefix)

		if hType == "not_found" {
			msg = fmt.Sprintf("%s\nCommand Not found\nFor help:\t``%s help``", m.Author.Mention(), Config.Discord.CommandPrefix)
		}

		s.ChannelMessageSend(m.ChannelID, msg)
	}

	var printHelp = func() {
		privateChan, _ := s.UserChannelCreate(m.Author.ID)

		_, err := s.ChannelMessageSend(privateChan.ID, fmt.Sprintf("%s", HelpCommand()))

		if err != nil {
			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%s\nI could NOT send you the instructions as you don't allow server members direct messaging", m.Author.Mention()))
		} else if m.ChannelID != privateChan.ID {
			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%s\nA Direct Message with usage instructions has been sent to you", m.Author.Mention()))
		}
	}

	var sendWhois = func() {
		if !validDomain {
			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%s\n``Invalid Domain!``\nFor help: ``%s help``", m.Author.Mention(), Config.Discord.CommandPrefix))
			return
		}

		whoisData, _, err := GetWhois(domain)

		if err != nil {
			embedAuthor := discordgo.MessageEmbedAuthor{IconURL: "https://i.imgur.com/OzSdQ1s.png", Name: strings.ToUpper(domain)}
			embed := discordgo.MessageEmbed{
				Author:      &embedAuthor,
				Color:       13882323,
				Description: fmt.Sprintf("%s\n\n``Server: %s``", m.Author.Mention(), err),
			}
			s.ChannelMessageSendEmbed(m.ChannelID, &embed)
			return
		}

		endTimeUnix := timer.Duration()

		embed := WhoisToEmbed(whoisData)
		embed.Description = fmt.Sprintf("%s\n\n``Server: %s``\n\n", m.Author.Mention(), whoisData.Server)
		embed.Footer.Text = fmt.Sprintf("Request took %d seconds", endTimeUnix)
		s.ChannelMessageSendEmbed(m.ChannelID, &embed)
		return
	}

	var setArg = func(idx int) string {
		if idx <= argsLen-1 {
			return strings.ToLower(messageSlice[idx])
		}

		return ""
	}

	// set cli args
	var handleArgs = func() {
		// check if first index is a command and send usage help message
		if argsLen < 2 {
			askHelp("")
			return
		}

		firstArg := strings.ToLower(messageSlice[1])

		// validate domain
		validateDomain(&validDomain, &domain, firstArg)

		if argsLen == 2 {
			if firstArg == enums.CommandNames[enums.DcH] || firstArg == enums.CommandNames[enums.DcHelp] {
				printHelp()
				return
			}

			// sends whois or invalid domain error back to discord user
			sendWhois()
			return
		}

		command = setArg(2)
		opts = setArg(3)

		// validate command
		if !IsValidCommand(command) {
			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%s\nUnknown command: ``%s``\nFor help: ``%s help``", m.Author.Mention(), command, commandPrefix))
			return
		}
	}

	handleArgs()

	// fmt.Printf("Domain:\t%s\nCommand:\t%s\nOpts:\t%s\n", domain, command, opts)

	// Discord Embed confirmation
	sendConfirmation := func(commandType string) {

	}

	switch command {
	case "expiry":
		expiryHandler(command, opts, m.Author.ID, sendConfirmation)
		break
	case "registration":
		registrationHandler(command, opts, m.Author.ID, sendConfirmation)
		break
	case "update":
		updateHandler(command, opts, m.Author.ID, sendConfirmation)
		break
	default:
		askHelp("not_found")
		break
	}
}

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
