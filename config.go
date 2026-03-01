package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DefaultFile  string `json:"default_file"`
	BaseDir      string `json:"base_dir"`
	OutDir       string `json:"out_dir"`
	DefaultExt   string `json:"default_ext"`
	WikiLang     string `json:"wiki_lang"`
	ProcessTopN  int    `json:"process_top_n"`
}

func loadConfig(path string) Config {
	config := Config{
		DefaultFile: "data/input.txt",
		BaseDir:     "data",
		OutDir:      "out",
		DefaultExt:  ".txt",
		WikiLang:    "fr",
		ProcessTopN: 10,
	}

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("config.json introuvable, valeurs par défaut utilisées.")
		return config
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&config)
	if err != nil {
		fmt.Println("Erreur lecture config.json, valeurs par défaut utilisées.")
		return config
	}

	return config
}