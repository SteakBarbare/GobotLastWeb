package bot

import (
	"fmt"

	"github.com/SteakBarbare/GobotLastWeb/config"
	"github.com/SteakBarbare/GobotLastWeb/handlers"
	"github.com/bwmarrin/discordgo"
)

var BotId string
var goBot *discordgo.Session

func Start() {
	fmt.Println(config.Token)
	goBot, err := discordgo.New("Bot " + config.Token)

	if err != nil {
		fmt.Println(err.Error())
		return
	}

	u, err := goBot.User("@me")

	if err != nil {
		fmt.Println(err.Error())
		return
	}

	goBot.AddHandler(messageHandler)

	BotId = u.ID

	err = goBot.Open()

	if err != nil {
		fmt.Println(err.Error())
		return
	}
}

func messageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == BotId {
		return
	}

	if m.Author.ID == "166941806708260864" {
		_, _ = s.ChannelMessageSend(m.ChannelID, "T'es un mec en or")
	}
	if m.Author.ID == "157170887282393088" {
		_, _ = s.ChannelMessageSend(m.ChannelID, "T ki ?")
	}
	if m.Content == config.BotPrefix+"cc" {
		_, _ = s.ChannelMessageSend(m.ChannelID, "sv ?")
	}

	if m.Content == "Nique" {
		handlers.SaveMessage(m)
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nique enregistré")

	}
}
