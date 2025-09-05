package storage

import (
	"game-server/models"
)
var Players = make(map[string] *models.PlayerStats)