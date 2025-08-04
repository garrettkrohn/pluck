/*
Copyright © 2024 Garrett Krohn <garrettkrohn@gmail.com>
*/
package main

import (
	"log"

	"github.com/garrettkrohn/pluck/cmd"
	"github.com/spf13/viper"
)

var version = "dev"

func initConfig() {
	viper.SetConfigName("pluck")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("$HOME/.config/pluck")

	// Make config file optional - only log if there's an error other than file not found
	err := viper.ReadInConfig()
	if err != nil {
		// Only log non-critical config errors, allow CLI to work without config file
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Printf("Warning: Error reading config file, %s", err)
		}
	}
}

func main() {

	initConfig()

	cmd.Execute(version)
}
