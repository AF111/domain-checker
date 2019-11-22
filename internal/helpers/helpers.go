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

func parseTime(date string) string {
	t, err := time.Parse(time.RFC3339, date)

	if err != nil {
		return fmt.Sprintf("%s %d %s, %d %d:%d:%d", t.Weekday(), t.Day(), t.Month(), t.Year(), t.Hour(), t.Minute(), t.Second())
	}

	return date
}

// WhoisToEmbed converts whois to discord rich embed
func WhoisToEmbed(whoisData whoisparser.WhoisInfo, verbose bool) discordgo.MessageEmbed {
	// Embed Author
	embedAuthor := discordgo.MessageEmbedAuthor{IconURL: "https://cdn.discordapp.com/embed/avatars/0.png", Name: "Domain Checker"}

	fmt.Println(parseTime(whoisData.Domain.CreatedDate))
	fmt.Println(parseTime(whoisData.Domain.ExpirationDate))

	// Embed Fields
	domainCreated := discordgo.MessageEmbedField{Name: "Registration Date", Value: parseTime(whoisData.Domain.CreatedDate)}
	domainExpired := discordgo.MessageEmbedField{Name: "Expiration Date", Value: parseTime(whoisData.Domain.ExpirationDate)}
	registrantName := discordgo.MessageEmbedField{Name: "Registrant Name", Value: setFieldVal(whoisData.Registrant.Name)}
	registrantEmail := discordgo.MessageEmbedField{Name: "Registrant Email", Value: setFieldVal(whoisData.Registrant.Email)}
	registrantPhone := discordgo.MessageEmbedField{Name: "Registrant Phone", Value: setFieldVal(whoisData.Registrant.Phone)}

	embedFields := []*discordgo.MessageEmbedField{&registrantName, &domainCreated, &domainExpired, &registrantPhone, &registrantEmail}

	/* whoisData.Technical.Email
	whoisData.Technical.Name
	whoisData.Technical.Organization
	whoisData.Technical.Phone
	whoisData.Technical.PostalCode
	whoisData.Technical.Province
	whoisData.Technical.Street
	whoisData.Technical.City
	whoisData.Technical.Country */

	embedFooter := discordgo.MessageEmbedFooter{Text: "Request took x seconds bitch"}

	embed := discordgo.MessageEmbed{
		Author: &embedAuthor,
		Color:  3054292,
		Fields: embedFields,
		Footer: &embedFooter,
	}

	return embed
}
