package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"word/internal/app/domain/config"

	"github.com/ilyakaznacheev/cleanenv"
)

func New() (config config.Config) {
	wd, _ := os.Getwd()
	fmt.Println("Working dir:", wd)

	err := cleanenv.ReadConfig("./config.yml", &config)
	if err != nil {
		err = errors.New(strings.ReplaceAll(err.Error(), ", ", ",\n"))
		log.Fatal(err)
	}

	return config
}
