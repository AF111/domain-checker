package internal

import (
	"domain-checker/internal/enums"
	"errors"
	"fmt"
	"regexp"
	"strconv"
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
	registrarName := discordgo.MessageEmbedField{Name: "Registrar Name", Value: setFieldVal(whoisData.Registrar.Name), Inline: true}
	registrarEmail := discordgo.MessageEmbedField{Name: "Registrar Email", Value: setFieldVal(whoisData.Registrar.Email), Inline: true}
	registrantPhone := discordgo.MessageEmbedField{Name: "Registrant Phone", Value: setFieldVal(whoisData.Registrant.Phone), Inline: true}

	embedFields := []*discordgo.MessageEmbedField{
		&domainCreated,
		&domainUpdated,
		&domainExpired,
		&domainStatus,
		&registrarName,
		&registrarEmail,
		&registrantName,
		&registrantEmail,
		&registrantPhone,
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

// IsValidCommand checks if command name is valid
func IsValidCommand(command string) bool {
	switch command {
	case enums.CommandNames[enums.DcH]:
		return true
	case enums.CommandNames[enums.DcHelp]:
		return true
	case enums.CommandNames[enums.DcRegistration]:
		return true
	case enums.CommandNames[enums.DcExpiry]:
		return true
	case enums.CommandNames[enums.DcUpdate]:
		return true
	default:
		return false
	}
}

// HelpCommand returns available commands
func HelpCommand() string {
	commandPrefix := Config.Discord.CommandPrefix
	msgTag := func(msg string) string {
		return fmt.Sprintf("``%s %s``", msg, commandPrefix)
	}

	return fmt.Sprintf(`

	Version: %s

	Usage: %s help

	=========================================================
	h 		alias for help
	help	Prints this help message
	
	Time Units: year (y), month (m), hour (h), min (minute)
	=========================================================

	expiry 	
		Description: Set notification for domain expiry, sends 
		before expiration

		Usage: %s 
		Example: %s 
	
	registration
		Description: Sets notification for domain registration,
		sends after it registration

		Usage: %s
		Example: %s
	
		expiry: Set notification for domain expiry, sends happens 
		before it expires

		Usage: %s
		Example: %s

	`,
		Config.Version,
		commandPrefix,
		msgTag("<domain> <time><time_unit>"),
		msgTag("example.com expiry 1min"),
		msgTag("<domain> <time><time_unit>"),
		msgTag("example.com expiry 1min"),
		msgTag("<domain> <time><time_unit>"),
		msgTag("example.com expiry 1min"))
}

var numberRegex = regexp.MustCompile(`(\d+)`)
var unitRegex = regexp.MustCompile(`(y|min|d|h|m|s)`)

// TimeUnit app time unit
type TimeUnit struct {
	Amount time.Duration
	Unit   string
}

// TimeUnitParser parses app time units
func TimeUnitParser(t string) (TimeUnit, error) {
	amountStr := numberRegex.FindString(t)
	unit := unitRegex.FindString(t)

	if unit != "" {
		return TimeUnit{}, errors.New("Invalid unit")
	}

	amount, _ := strconv.Atoi(amountStr)

	return TimeUnit{
		Amount: time.Duration(amount),
		Unit:   unit,
	}, nil
}

// TODO: clean up

// TaskTime returns unix timestamp
func TaskTime(tldTime string, taskTime string, when string) (int64, error) {
	parsedTLDTime, err := time.Parse("", taskTime)

	if err != nil {
		return 0, err
	}

	parsedTUnit, _ := TimeUnitParser(taskTime)
	var tValue time.Duration

	switch parsedTUnit.Unit {
	case "y":
		tValue = (time.Hour * 24) * 30 * 12
		break

	case "m":
		tValue = (time.Hour * 24) * 30
		break

	case "h":
		tValue = (time.Hour * 24)
		break

	case "min":
		tValue = time.Minute
		break
	}

	tUnix := tValue * parsedTUnit.Amount
	tldTimeUnix := parsedTLDTime.Unix()

	var result int64

	if when == "after" {
		result = tldTimeUnix + int64(tUnix)

	} else if when == "before" {
		result = tldTimeUnix - int64(tUnix)
	}

	return result, nil
}
