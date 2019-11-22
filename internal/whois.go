package internal

import (
	"errors"
	"fmt"
	"net"
	"strings"

	whoisparser "github.com/likexian/whois-parser-go"
)

func queryWhoisServer(domain string, whoisServer string) (string, error) {
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:43", whoisServer))

	if err != nil {
		return "", errors.New("an error occured while connecting to whois server, please try again later")
	}

	defer conn.Close()

	conn.Write([]byte(fmt.Sprintf("%s\n", domain)))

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

// GetWhois Gets whois info on domain or returns err
func GetWhois(domain string) (whoisparser.WhoisInfo, string, error) {
	var callNextWhoisServer = true
	var nextWhoisServer = "whois.iana.org"
	var maxHops = 0

	for callNextWhoisServer {
		maxHops++
		resultRaw, err := queryWhoisServer(domain, nextWhoisServer)

		if maxHops >= 5 {
			callNextWhoisServer = false
			return whoisparser.WhoisInfo{}, "", errors.New("could not find whois server for the provided domain")
		}

		if err != nil {
			callNextWhoisServer = false
			return whoisparser.WhoisInfo{}, "", err
		}

		if strings.Contains(resultRaw, "refer:") {
			refServer := strings.Split(resultRaw[strings.Index(resultRaw, "refer:"):], "\n")[0]
			nextWhoisServer = strings.Fields(refServer)[1]

		} else {
			callNextWhoisServer = false

			result, err := whoisparser.Parse(resultRaw)

			if err != nil {
				return whoisparser.WhoisInfo{}, resultRaw, err
			}

			return result, "", nil
		}
	}

	return whoisparser.WhoisInfo{}, "", nil
}
