package utils

import (
	"log/slog"
	"os"
	"tnotes/internal/config"
	"tnotes/internal/setup"
)

func CheckInit() error {
	if _, err := os.Stat(config.NotesDir); os.IsNotExist(err) {
		slog.Info("[CHECK INIT] Tnotes not Initialized. Please run `tnotes init` first.")
		os.Exit(1)
	}

	if _, err := os.Stat(config.ConfigFile); os.IsNotExist(err) {
		slog.Info("[CHECK INIT] Config file does not exists creating default config file")
		// going to add two options here to re init or to create a new config?
		setup.CreateConfigFile()
	}

	if _, err := os.Stat(config.DBFile); os.IsNotExist(err) {
		slog.Info("[CHECK INIT] DB file does not exists creating new DB file")
		// going to add two options here to re init or to create a new db?
		setup.SetupDBLayer()
	}

	return nil
}
