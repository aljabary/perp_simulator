package domain

type Position struct {
	Side          string
	Quantity      float64
	EntryPrice    float64
	Leverage      float64
	Collateral    float64
	UnrealizedPNL float64
}
