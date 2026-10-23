package config

import (
	"fmt"
	"github.com/spf13/viper"
	"os"
)

func InitConfig() {
	viper.SetConfigName("strings")      // name of config file (without extension)
	viper.AddConfigPath("internal/assets")      // look for config in the internal/assets directory
	viper.SetConfigType("yaml")
	err := viper.ReadInConfig()
	if err != nil {
		fmt.Println("Error reading config file:", err)
		os.Exit(1)
	}
}
