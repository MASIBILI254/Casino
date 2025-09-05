package models

type PlayerStats struct{
	Wins int `json:"wins"`
	Losses int `json:"losses"`
	Profit float64 `json:"profit"`
	History []GameResult `json:"history"`

}

type GameResult struct{
	GameType string `json:"game_type"`
	Bet float64 `json:"bet"`
	Won bool `json:"won"`
	Payout float64 `json:"payout"`
}