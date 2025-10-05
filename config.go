package main

import (
	"log"
	"os"

	"github.com/goccy/go-yaml"
)

type Config struct {
	RssSourceUrls    []string `yaml:"rss-source-urls"`
	WebhookUrls      []string `yaml:"webhook-urls"`
	FetchIntervalMin int      `yaml:"fetch-interval-min"`
}

func ParseConfig() Config {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		log.Fatal("Error: Failed to read config.yaml\n", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		log.Fatal("Error: Failed to unmarshal config.yaml\n", err)
	}

	return config

}
