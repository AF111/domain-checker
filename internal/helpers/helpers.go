package helpers

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	whoisparser "github.com/likexian/whois-parser-go"
)

func setFieldVal(val string) string {
	if val != "" {
		return val
	}

	return "_"
}

// FormatTime Formats Time
func FormatTime(t time.Time) string {
	return t.Format("January 2, 2006 at 15:04:05")
}

// ParseTime parses date and returns it formatted
func parseTime(date string) string {
	t, _ := time.Parse(time.RFC3339, date)
	return FormatTime(t)
}

// WhoisToEmbed converts whois to discord rich embed
func WhoisToEmbed(whoisData whoisparser.WhoisInfo) discordgo.MessageEmbed {
	// Embed Author
	embedAuthor := discordgo.MessageEmbedAuthor{IconURL: "https://cdn.discordapp.com/embed/avatars/0.png", Name: "Domain Checker"}

	fmt.Println(parseTime(whoisData.Domain.CreatedDate))
	fmt.Println(parseTime(whoisData.Domain.ExpirationDate))

	// Embed Fields
	domainStatus := discordgo.MessageEmbedField{Name: "Domain Status", Value: setFieldVal(whoisData.Domain.Status), Inline: true}
	domainCreated := discordgo.MessageEmbedField{Name: "Registration Date", Value: parseTime(whoisData.Domain.CreatedDate), Inline: true}
	domainUpdated := discordgo.MessageEmbedField{Name: "Updated Date", Value: parseTime(whoisData.Domain.UpdatedDate), Inline: true}
	domainExpired := discordgo.MessageEmbedField{Name: "Expiration Date", Value: parseTime(whoisData.Domain.ExpirationDate), Inline: true}
	registrantName := discordgo.MessageEmbedField{Name: "Registrant Name", Value: setFieldVal(whoisData.Registrant.Name), Inline: true}
	registrarName := discordgo.MessageEmbedField{Name: "Registrar Name", Value: setFieldVal(whoisData.Registrar.Name), Inline: true}
	registrarEmail := discordgo.MessageEmbedField{Name: "Registrar Email", Value: setFieldVal(whoisData.Registrar.Email), Inline: true}
	registrantEmail := discordgo.MessageEmbedField{Name: "Registrant Email", Value: setFieldVal(whoisData.Registrant.Email), Inline: true}
	registrantPhone := discordgo.MessageEmbedField{Name: "Registrant Phone", Value: setFieldVal(whoisData.Registrant.Phone), Inline: true}

	embedFields := []*discordgo.MessageEmbedField{
		&domainStatus,
		&domainCreated,
		&domainUpdated,
		&domainExpired,
		&registrantPhone,
		&registrantName,
		&registrantEmail,
		&registrarName,
		&registrarEmail,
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
