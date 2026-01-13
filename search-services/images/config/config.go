package config

import (
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Downloader struct {
	Timeout time.Duration `yaml:"timeout" env:"DOWNLOADER_TIMEOUT" env-default:"10s"`
}

type DB struct {
	Address        string        `yaml:"address" env:"DB_ADDRESS"`
	DatabaseName   string        `yaml:"database_name" env:"DB_NAME"`
	CollectionName string        `yaml:"collection_name" env:"COLLECTION_NAME"`
	Timeout        time.Duration `yaml:"timeout" env:"DB_TIMEOUT"`
}

type Config struct {
	LogLevel      string     `yaml:"log_level" env:"LOG_LEVEL" env-default:"DEBUG"`
	Address       string     `yaml:"images_address" env:"IMAGES_ADDRESS" env-default:"localhost:80"`
	DB            DB         `yaml:"db"`
	BrokerAddress string     `yaml:"broker_address" env:"BROKER_ADDRESSS" env-default:"localhost:83"`
	Downloader    Downloader `yaml:"downloader"`
}

func MustLoad(configPath string) Config {
	var cfg Config
	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("cannot read config %q: %s", configPath, err)
	}
	return cfg
}
