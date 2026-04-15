package config

import (
	"errors"
	"os"
	"strings"

	"github.com/betterde/executor/internal/journal"
	"github.com/spf13/viper"
)

var Conf *Config

type Config struct {
	Code    Code    `yaml:"code" mapstructure:"CODE"`
	HTTP    HTTP    `yaml:"http" mapstructure:"HTTP"`
	Logging Logging `yaml:"logging" mapstructure:"LOGGING"`
}

type Logging struct {
	Level string `yaml:"level" mapstructure:"LEVEL"`
}

type Code struct {
	Path string `yaml:"path" mapstructure:"PATH"`
}

type HTTP struct {
	Listen string `yaml:"listen" mapstructure:"LISTEN"`
}

func Parse(file string) {
	if file != "" {
		viper.SetConfigFile(file)
	} else {
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".executor")
		viper.AddConfigPath("/etc/executor")
	}

	// read in environment variables that match
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.SetEnvPrefix("EXECUTOR")

	var notFoundError viper.ConfigFileNotFoundError

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err != nil && errors.As(err, &notFoundError) {
		viper.SetDefault("CODE.PATH", "/var/www/html")
		viper.SetDefault("HTTP.LISTEN", "0.0.0.0:443")
		viper.SetDefault("LOGGING.LEVEL", "DEBUG")

		err = viper.BindEnv("CODE.PATH", "EXECUTOR_CODE_PATH")
		if err != nil {
			journal.Logger.Sugar().Error(err)
		}

		err = viper.BindEnv("HTTP.LISTEN", "EXECUTOR_HTTP_LISTEN")
		if err != nil {
			journal.Logger.Sugar().Error(err)
		}

		err = viper.BindEnv("LOGGING.LEVEL", "EXECUTOR_LOGGING_LEVEL")
		if err != nil {
			journal.Logger.Sugar().Error(err)
		}
	}

	// read in environment variables that match
	viper.AutomaticEnv()

	err := viper.Unmarshal(&Conf)
	if err != nil {
		journal.Logger.Sugar().Errorf("Unable to decode into config struct, %v", err)
		os.Exit(1)
	}
}
