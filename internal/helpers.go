package internal

import (
	"context"
	"domain-checker/internal/enums"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/asaskevich/govalidator"
	"github.com/bwmarrin/discordgo"
)

// ValidateTLD validates TLD
func ValidateTLD(validDomain *bool, domain *string, rawDomain string) {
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
		return fmt.Sprintf("``%s %s``", commandPrefix, msg)
	}

	tag := func(msg string) string {
		return fmt.Sprintf("``%s``", msg)
	}

	return fmt.Sprintf(`

	%s

	%s

	============================================
	h 		alias for help
	help	Prints this help message
	
	Time Units: year(y), month(m), hour(h), day(d), min (minute)
	============================================

	expiry 	
		Description: Set notification for when a domain expires.
		Usage: %s 
		Example: %s 
	
	registration
		Description: Sets notification for when a domain is registered.
		Usage: %s
		Example: %s
	
	update
		Description: Sets notification for when domain gets updated (renewed)
		Usage: %s
		Example: %s
	`,
		"Version: "+tag(Config.Version),
		"Usage: "+msgTag("help"),
		msgTag("<domain> <time><time_unit>"),
		msgTag("example.com expiry 1min"),
		msgTag("<domain> <time><time_unit>"),
		msgTag("example.com registration 1min"),
		msgTag("<domain> <time><time_unit>"),
		msgTag("example.com update 1min"))
}

var numberRegex = regexp.MustCompile(`(\d+)`)
var unitRegex = regexp.MustCompile(`(y|min|d|h|m|s)`)

// TimeUnit app time unit, amount is in seconds
type TimeUnit struct {
	Amount  int64
	TLDTime int64
	Unit    string
}

// GetTimeValue extracts time value
func GetTimeValue(tValue string) (int, error) {
	amountStr := numberRegex.FindString(tValue)
	amount, err := strconv.Atoi(amountStr)

	if err != nil {
		return 0, errors.New("Could NOT parse time")
	}

	return amount, nil
}

// GetTimeUnit extracts time Unit
func GetTimeUnit(tUnit string) (string, error) {
	unit := unitRegex.FindString(tUnit)

	if unit == "" {
		return "", errors.New("Invalid unit")
	}

	return unit, nil
}

// TaskTime parses app time units and returns time to or after a given date in seconds
func TaskTime(tldTime string, taskTime string, _occasion string) (TimeUnit, error) {
	occasion := strings.ToLower(_occasion)

	if occasion != "before" && occasion != "after" {
		errMsg := fmt.Sprintf("Invalid occasion, expected \"before\" or \"after\" got \"%s\"", occasion)
		return TimeUnit{}, errors.New(errMsg)
	}

	parsedTLDTime, timeParseErr := time.Parse(time.RFC3339, tldTime)

	if timeParseErr != nil {
		return TimeUnit{}, timeParseErr
	}

	tUnit, tUnitErr := GetTimeUnit(taskTime)

	if tUnitErr != nil {
		return TimeUnit{}, errors.New("Invalid unit")
	}

	amount, intConvErr := GetTimeValue(taskTime)
	var tValue time.Time

	if intConvErr != nil {
		return TimeUnit{}, errors.New("Could NOT parse time")
	}

	if amount == 0 {
		return TimeUnit{}, errors.New("Please enter a valid time amount, must be greater than or equal to 1")
	}

	if occasion == "before" {
		// negate time addition
		amount = -amount
	}

	switch tUnit {
	case "y":
		tValue = parsedTLDTime.AddDate(int(amount), 0, 0)
		break

	case "m":
		tValue = parsedTLDTime.AddDate(0, int(amount), 0)
		break

	case "d":
		tValue = parsedTLDTime.AddDate(0, 0, int(amount))
		break

	case "h":
		tValue = parsedTLDTime.Add(time.Duration(int64(time.Hour) * int64(amount)))
		break

	case "min":
		if occasion == "after" {
			tValue = parsedTLDTime.Add(time.Duration(int64(time.Minute) * int64(amount)))
		} else {
			duration := time.Duration(int64(time.Minute) * -int64(amount))
			tValue = parsedTLDTime.Add(-time.Duration(duration))
		}
		break

	default:
		return TimeUnit{}, errors.New("Unknown Time Unit")
	}

	tldTimeUnix := parsedTLDTime.Unix()
	tValueUnix := tValue.Unix()
	timeNow := time.Now()

	if tValue.Before(timeNow) {
		return TimeUnit{}, errors.New("Task time is in the past")
	}

	fmt.Println("TLD       TIME: ", tldTimeUnix)
	fmt.Println("Task Time Unix: ", tValueUnix)

	return TimeUnit{
		Amount:  tValueUnix,
		Unit:    tUnit,
		TLDTime: tldTimeUnix,
	}, nil
}

// CreateCTX ctx
func CreateCTX(timeOutSeconds int) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeOutSeconds*int(time.Second)))
	return ctx, cancel
}
