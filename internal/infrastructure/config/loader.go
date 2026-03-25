package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Redis RedisConfig `yaml:"redis"`
	MySQL struct {
		Host     string
		Port     string
		Username string
		Password string
		Database string
	}
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

func Load(path string) (*Config, error) {
	viper.AddConfigPath(path)

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Erro ao ler config: %v", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("Erro ao ler config: %v", err)
		return nil, err
	}

	return &config, nil
}
