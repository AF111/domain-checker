package internal

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

func setFieldVal(val string) string {
	if val != "" {
		return val
	}

	return "_"
}

// FormatTime Formats Time
func FormatTime(t time.Time) string {
	return t.Format("2 January, 2006 at 15:04:05 MST")
}

// ParseTime parses date and returns it formatted
func parseTime(date string) string {
	t, _ := time.Parse(time.RFC3339, date)
	return FormatTime(t)
}

// WhoisToEmbed converts whois to discord rich embed
func WhoisToEmbed(whoisData Whois) discordgo.MessageEmbed {
	// Embed Author
	embedAuthor := discordgo.MessageEmbedAuthor{IconURL: "https://i.imgur.com/OzSdQ1s.png", Name: setFieldVal(whoisData.Domain.Domain)}

	// Embed Fields
	domainCreated := discordgo.MessageEmbedField{Name: "Registration Date", Value: parseTime(whoisData.Domain.CreatedDate), Inline: true}
	domainUpdated := discordgo.MessageEmbedField{Name: "Updated Date", Value: parseTime(whoisData.Domain.UpdatedDate), Inline: true}
	domainExpired := discordgo.MessageEmbedField{Name: "Expiration Date", Value: parseTime(whoisData.Domain.ExpirationDate), Inline: true}
	domainStatus := discordgo.MessageEmbedField{Name: "Domain Status", Value: setFieldVal(whoisData.Domain.Status), Inline: true}
	registrantName := discordgo.MessageEmbedField{Name: "Registrant Name", Value: setFieldVal(whoisData.Registrant.Name), Inline: true}
	registrantEmail := discordgo.MessageEmbedField{Name: "Registrant Email", Value: setFieldVal(whoisData.Registrant.Email), Inline: true}
	registrantPhone := discordgo.MessageEmbedField{Name: "Registrant Phone", Value: setFieldVal(whoisData.Registrant.Phone), Inline: true}
	registrarName := discordgo.MessageEmbedField{Name: "Registrar Name", Value: setFieldVal(whoisData.Registrar.Name), Inline: true}
	registrarEmail := discordgo.MessageEmbedField{Name: "Registrar Email", Value: setFieldVal(whoisData.Registrar.Email), Inline: true}

	embedFields := []*discordgo.MessageEmbedField{
		&domainCreated,
		&domainUpdated,
		&domainExpired,
		&domainStatus,
		&registrarName,
		&registrarEmail,
		&registrantPhone,
		&registrantName,
		&registrantEmail,
	}

	embedFooter := discordgo.MessageEmbedFooter{Text: ""}

	embed := discordgo.MessageEmbed{
		Author: &embedAuthor,
		Color:  3054292,
		Fields: embedFields,
		Footer: &embedFooter,
	}

	return embed
}

// TimerFactory struct
type TimerFactory struct {
	Start    func()
	Duration func() int64
	Stop     func() int64
}

// Timer measure time
func Timer() TimerFactory {
	var timer int64

	return TimerFactory{
		// Starts/Restarts timer
		Start: func() {
			timer = time.Now().Unix()
		},
		// Gets elapsed time
		Duration: func() int64 {
			currentTime := time.Now().Unix()
			duration := currentTime - timer

			return duration
		},
		// Stops timer and resets timer then returns elapsed time
		Stop: func() int64 {
			currentTime := time.Now().Unix()
			duration := currentTime - timer
			timer = 0

			return duration
		},
	}
}
