package config

type GameConfig struct{
	MinBet float64
	MaxBet float64
	WinRate float64
	Multiplier float64
}

var Games = map[string]GameConfig{
	"slots":     {MinBet: 1, MaxBet: 100, WinRate: 45, Multiplier: 2.0},
	"blackjack": {MinBet: 5, MaxBet: 500, WinRate: 48, Multiplier: 1.8},
	"roulette":  {MinBet: 2, MaxBet: 200, WinRate: 47, Multiplier: 2.2},
	"dice":      {MinBet: 1, MaxBet: 50, WinRate: 50, Multiplier: 1.9},
}