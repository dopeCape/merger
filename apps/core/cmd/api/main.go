package main

import (
	api "github.com/dopeCape/merger/internall/api"
	"github.com/dopeCape/merger/internall/pkg/db"
	viper "github.com/spf13/viper"
)

func main() {
	// TODO : fix this.
	viper.SetConfigFile("/home/baby/workflow/projects/merger/apps/core/.env")
	viper.ReadInConfig()
	viper.AutomaticEnv()
	err := db.InitDB(db.Config{
		Host:     viper.GetString("DB_HOST"),
		Port:     viper.GetString("DB_PORT"),
		User:     viper.GetString("DB_USER"),
		Password: viper.GetString("DB_PASSWORD"),
		DBName:   viper.GetString("DB_NAME"),
		SSLMode:  "disable",
	})
	if err != nil {
		panic(err)
	}
	api.StartServer(api.ServerOpts{
		Port: 8080,
		Env:  api.PRODUCTION,
	})
}
