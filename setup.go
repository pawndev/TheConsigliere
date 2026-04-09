package main

import (
	"os"

	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
)

func setup() {
	gaba.Init(gaba.Options{
		WindowTitle:          "TheConsigliere",
		PrimaryThemeColorHex: 0xC41E3A,
		ShowBackground:       true,
		LogPath:              logPath(),
	})
}

func logPath() string {
	if dir := os.Getenv("LOG_DIR"); dir != "" {
		return dir + "/theconsigliere.log"
	}
	return "logs/theconsigliere.log"
}