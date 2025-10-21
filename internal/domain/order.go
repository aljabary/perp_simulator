package domain

type Order struct {
	ID       string
	UserID   string
	Side     string // "buy" atau "sell"
	Quantity float64
	Price    float64
	Leverage float64
	Filled   float64
}
