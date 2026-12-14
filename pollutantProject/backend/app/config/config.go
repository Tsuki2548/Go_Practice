package config

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type AppConfig struct {
	App      App      `mapstructure:"app"`
	External External `mapstructure:"external"`
}

type App struct {
	Name string `mapstructure:"name"`
	Port int    `mapstructure:"port"`
}

type External struct {
	Air4thai Air4thai `mapstructure:"air4thai"`
}

type Air4thai struct {
	URL     string        `mapstructure:"url"`
	Timeout time.Duration `mapstructure:"timeout"`
}

func LoadConfig() (*AppConfig, error) {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./config")

	err := v.ReadInConfig()
	if err != nil {
		return nil, err
	}

	appConfig := AppConfig{}
	err = v.Unmarshal(&appConfig)
	if err != nil {
		return nil, err
	}

	err = appConfig.Validate()
	if err != nil {
		return nil, err
	}

	return &appConfig, nil
}

func (c *AppConfig) Validate() error {
	if strings.TrimSpace(c.App.Name) == "" {
		return errors.New("app name is required")
	}

	if c.App.Port > 65535 || c.App.Port < 1 {
		return errors.New("app port must between 1 and 65535")
	}

	parsedURL, err := url.Parse(c.External.Air4thai.URL)
	if err != nil {
		return errors.New("invalid URL")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return errors.New("invalid URL scheme")
	}

	if parsedURL.Hostname() == "" {
		return errors.New("URL host is required")
	}

	if c.External.Air4thai.Timeout <= 0 {
		return errors.New("air4thai timeout must be greater than zero")
	}

	return nil
}
