package internal

import (
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"

	whoisparser "github.com/likexian/whois-parser-go"
)

// TLDRegex top level domain pattern
var TLDRegex = regexp.MustCompile(`(\w+\.\w+)$`)

func queryWhoisServer(hostName string, whoisServer string) (string, error) {
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:43", whoisServer))

	if err != nil {
		return "", errors.New("No WHOIS data found")
	}

	defer conn.Close()

	conn.Write([]byte(fmt.Sprintf("%s\r\n", hostName)))

	// status, err := bufio.NewReader(conn).ReadString('/')

	buf := make([]byte, 1024)

	resultRaw := []byte{}

	for {
		numBytes, err := conn.Read(buf)
		sbuf := buf[0:numBytes]
		resultRaw = append(resultRaw, sbuf...)
		if err != nil {
			break
		}
	}

	return string(resultRaw), nil
}

// Whois struct
type Whois struct {
	*whoisparser.WhoisInfo
	Server string
}

// GetWhois Gets whois info on domain or returns err
func GetWhois(domain string) (Whois, string, error) {
	hostName := TLDRegex.FindString(domain)
	var callNextWhoisServer = true
	var nextWhoisServer = Config.DefaultWhoisServer
	var hopsCount = 0

	for callNextWhoisServer {
		hopsCount++
		resultRaw, err := queryWhoisServer(hostName, nextWhoisServer)

		if hopsCount > 3 {
			callNextWhoisServer = false
			return Whois{}, "", errors.New("Could Not communicate with any WHOIS server")
		}

		if err != nil {
			callNextWhoisServer = false
			return Whois{}, "", err
		}

		if strings.Contains(resultRaw, "refer:") {
			refServer := strings.Split(resultRaw[strings.Index(resultRaw, "refer:"):], "\n")[0]
			nextWhoisServer = strings.Fields(refServer)[1]
		} else {
			callNextWhoisServer = false

			_result, err := whoisparser.Parse(resultRaw)

			if err != nil {
				return Whois{}, "", err
			}

			var result = Whois{WhoisInfo: &_result, Server: nextWhoisServer}

			return result, resultRaw, nil
		}
	}

	return Whois{}, "", nil
}
