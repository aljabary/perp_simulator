package domain

type Liquidation struct {
	UserID       string
	PositionID   string
	LiquidatedAt float64 // price
	Fee          float64
}
