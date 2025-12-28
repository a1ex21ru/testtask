package configs

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string

	AppPort string
}

func ReadConfig(path, name, extension string) (*Config, error) {

	viper.SetConfigName(name)
	viper.SetConfigType(extension)
	viper.AddConfigPath(path)

	err := viper.ReadInConfig()
	if err != nil {
		return nil, fmt.Errorf("error reading configs file, %v", err)
	}

	return &Config{
		Host:     viper.GetString("POSTGRES_HOST"),
		Port:     viper.GetString("POSTGRES_PORT"),
		User:     viper.GetString("POSTGRES_USER"),
		Password: viper.GetString("POSTGRES_PASSWORD"),
		Database: viper.GetString("POSTGRES_DB"),
		AppPort:  viper.GetString("PORT"),
	}, nil
}
