package main

import (
	"fmt"

	"github.com/SteakBarbare/GobotLastWeb/bot"
	"github.com/SteakBarbare/GobotLastWeb/config"
	"github.com/SteakBarbare/GobotLastWeb/database"
)

func main() {
	err := config.LoadConfig()

	if err != nil {
		fmt.Println(err.Error())
		return
	}

	database.ConnectDb()
	bot.Start()

	<-make(chan struct{})

}
