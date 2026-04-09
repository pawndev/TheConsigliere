package main

import (
	"TheConsigliere/screen"
	"log/slog"

	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
)

func main() {
	defer gaba.Close()

	setup()

	gaba.SetLogLevel(slog.LevelDebug)
	logger := gaba.GetLogger()
	logger.Info("TheConsigliere started")

	s, err := screen.NewInputLogger()
	if err != nil {
		logger.Error("Failed to create input logger screen", "error", err)
		return
	}

	if err := s.Run(); err != nil {
		logger.Error("Input logger error", "error", err)
	}
}
