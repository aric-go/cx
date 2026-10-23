package config

import (
	"bytes"
	"fmt"
	"os"

	"cx/internal/assets"

	"github.com/spf13/viper"
)

// InitConfig loads the bundled application strings. The YAML is embedded in
// the binary so commands work from any working directory (the CLI is called
// through a shell function from arbitrary paths).
func InitConfig() {
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(bytes.NewReader(assets.StringsYAML)); err != nil {
		fmt.Println("Error reading config file:", err)
		os.Exit(1)
	}
}
