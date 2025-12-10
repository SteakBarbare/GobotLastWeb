package handlers

import (
	"github.com/SteakBarbare/GobotLastWeb/database"
	"github.com/SteakBarbare/GobotLastWeb/models"
	"github.com/bwmarrin/discordgo"
)

func SaveMessage(m *discordgo.MessageCreate){
	newMessage := models.Message{
		Content: m.Content, Author: m.Author.ID}

	result := database.DB.DB.Create(&newMessage)
	if result.Error != nil {
		println("Failed to save the message")
	}

	println(result.RowsAffected)
}