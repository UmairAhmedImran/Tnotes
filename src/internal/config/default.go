package config

import (
	"time"
	"tnotes/internal/model"
)

var (
	ConfigFile string = ".notes/config.json"
	NotesDir   string = ".notes"
	DBFile     string = ".notes/my_database.db"
	BucketName string = "tnotes"

	settings model.SettingsStruct = model.SettingsStruct{
		Encryprtion: false,
		AutoSave:    true,
		Maxnotes:    100,
	}

	markdown model.MarkdownStruct = model.MarkdownStruct{
		Editor:          "nano",
		SyntaxhighLight: true,
	}

	BasicConfData model.BasicConfStruct = model.BasicConfStruct{
		Version:       "1.0.0",
		CreatedAt:     time.Now(),
		Scope:         "workspace",
		DbFile:        "my_database.db",
		DefaultBucket: "tnotes",
		Markdown:      markdown,
		Settings:      settings,
	}
)
