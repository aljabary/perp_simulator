package domain

type Event struct {
	Time     int     `json:"time"`     // jam simulasi (misalnya 0, 8, 16, dst)
	Action   string  `json:"action"`   // "place_order", "apply_funding", "close_position", dll
	UserID   string  `json:"user"`     // id user yang melakukan aksi
	Side     string  `json:"side"`     // "buy" atau "sell" (jika aksi = place_order)
	Quantity float64 `json:"quantity"` // jumlah BTC
	Price    float64 `json:"price"`    // harga limit order
	Leverage float64 `json:"leverage"` // leverage untuk order
}
