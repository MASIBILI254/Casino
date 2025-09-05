package handlers

import (
	"github.com/gofiber/fiber/v2"
	"game-server/config"
	"game-server/models"
	"game-server/storage"
	"math/rand"
	"time"
)

type PlayRequest struct{
	PlayerID string `json:"player_id"`
	GameType string `json:"game_type"`
	BetAmount float64 `json:"bet_amount"`
}

func PlayGame(c *fiber.Ctx) error{
	var req PlayRequest

	if err:= c.BodyParser(&req); err !=nil{
		return c.Status(400).JSON(fiber.Map{"error":"invalid request"})
	}
	//validate game type
	game,exist:= config.Games[req.GameType]
	if !exist{
		return c.Status(400).JSON(fiber.Map{"error":"invalid game type"})
	}
	//validate bet amount
	if req.BetAmount < game.MinBet || req.BetAmount > game.MaxBet{
		return  c.Status(400).JSON(fiber.Map{"error":"inavlid bet amount"})
	}
	//intialize player if not exist
	if _, ok := storage.Players[req.PlayerID]; !ok{
		storage.Players[req.PlayerID]=&models.PlayerStats{}

	}
	stats := storage.Players[req.PlayerID]

	// simulate win/loss
	rand.Seed(time.Now().UnixNano())
	roll := rand.Float64()*100
	won :=roll < game.WinRate
	payout :=0.0

	if won{
		payout =req.BetAmount * game.Multiplier
		stats.Wins++
		stats.Profit +=(payout-req.BetAmount)
	}else{
		stats.Losses++
		stats.Profit -=req.BetAmount
	}
	// save results
	result := models.GameResult{
		GameType: req.GameType,
		Bet: req.BetAmount,
		Won: won,
		Payout: payout,
	}
	stats.History =append(stats.History, result)

	return c.JSON(fiber.Map{
		"results":result,
		"stats":stats,
	})
}
// get player stats

func GetStats(c *fiber.Ctx) error{
	PlayerID := c.Params("id")
	stats,exits := storage.Players[PlayerID]
	if !exits{
		return c.Status(404).JSON(fiber.Map{"Message":"player not found"})
	}
	return c.JSON(stats)
}