package internal

import (
	"fmt"
	"io/ioutil"
	"log"

	"gopkg.in/yaml.v2"
)

// DiscordConfig struct
type DiscordConfig struct {
	CommandPrefix     string `yaml:"commandPrefix"`
	ClientID          int    `yaml:"clientID"`
	BotToken          string `yaml:"botToken"`
	BotPermissionsInt int    `yaml:"botPermissionsInt"`
}

// DBConfig struct
type DBConfig struct {
	DBName string `yaml:"dbName"`
	Host   string `yaml:"host"`
	User   string `yaml:"user"`
	Pass   string `yaml:"pass"`
}

// AppConifg struct
type AppConifg struct {
	AppName            string        `yaml:"appName"`
	Version            string        `yaml:"version"`
	BaseURL            string        `yaml:"baseURL"`
	ServerPort         int           `yaml:"serverPort"`
	IsProduction       bool          `yaml:"isProduction"`
	Discord            DiscordConfig `yaml:"discord"`
	MongoDB            DBConfig      `yaml:"mongoDB"`
	DefaultWhoisServer string        `yaml:"defaultWhoisServer"`
}

// RedirectURL returns correct redirect url for current environment
func (c AppConifg) RedirectURL() string {
	clientID := c.Discord.ClientID
	redirectPath := "/auth/discord/redirect&response_type=code&scope=identify email"
	baseURL := fmt.Sprintf("http://%s:%d%s", c.BaseURL, c.ServerPort, redirectPath)

	if c.IsProduction {
		baseURL = fmt.Sprintf("https://%s%s", c.BaseURL, redirectPath)
	}

	redirectURL := fmt.Sprintf("%s%d%s%s", "https://discordapp.com/api/oauth2/authorize?client_id=", clientID, "&redirect_uri=", baseURL)

	return redirectURL
}

// GetConfig parses yml config and returns Config struct
func GetConfig() AppConifg {
	configFile, err := ioutil.ReadFile("config.yml")

	if err != nil {
		log.Fatal("Could not read yaml config file!")
	}

	// Config struct
	var config = AppConifg{}
	err = yaml.Unmarshal([]byte(configFile), &config)

	if err != nil {
		log.Fatal("Could not parse yaml config file!\n", err)
	}

	return config
}
