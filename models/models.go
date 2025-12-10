package models

import (
	"gorm.io/gorm"
)

type Message struct {
	gorm.Model
	Content string `json:"content" gorm:"text"; not null; default:null`
	Author  string `json:"content" gorm:"text"; not null; default:null`
}
