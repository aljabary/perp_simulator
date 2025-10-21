package usecase

import (
	"fmt"
	"perp_simulator/internal/domain"
)

type OrderUsecase interface {
	PlaceOrder(o *domain.Order) error
}

type FundingUsecase interface {
	ApplyFundingAll(markPrice, indexPrice float64) error
}

type LiquidationUsecase interface {
	CheckAndLiquidate(markPrice float64) error
}

type SimulationUsecase struct {
	orderUC       OrderUsecase
	fundingUC     FundingUsecase
	liquidationUC LiquidationUsecase
}

func NewSimulationUsecase(
	orderUC OrderUsecase,
	fundingUC FundingUsecase,
	liquidUC LiquidationUsecase,
) *SimulationUsecase {
	return &SimulationUsecase{
		orderUC:       orderUC,
		fundingUC:     fundingUC,
		liquidationUC: liquidUC,
	}
}

// RunSimulation menjalankan simulasi.
// - prices: slice harga mark per "jam" (index = jam ke-i).
// - events: slice event yang berisi waktu (Time) dan aksi.
// Event.Action expected values: "place_order", "apply_funding", "no_op", "close_position" (bisa diperluas).
func (s *SimulationUsecase) RunSimulation(prices []float64, events []domain.Event) error {
	eventsByTime := make(map[int][]domain.Event)
	for _, ev := range events {
		eventsByTime[ev.Time] = append(eventsByTime[ev.Time], ev)
	}

	// Simulation loop: setiap index merepresentasikan satu "jam"
	for t := 0; t < len(prices); t++ {
		markPrice := prices[t]
		fmt.Printf("[time=%d] mark_price=%.2f\n", t, markPrice)

		// Eksekusi event pada waktu t
		if evs, ok := eventsByTime[t]; ok {
			for _, ev := range evs {
				switch ev.Action {
				case "place_order":
					if ev.Quantity <= 0 {
						fmt.Printf("  [event] skip place_order: zero quantity (user=%s)\n", ev.UserID)
						continue
					}
					order := &domain.Order{
						ID:       fmt.Sprintf("evt-%d-%s", t, ev.UserID),
						UserID:   ev.UserID,
						Side:     ev.Side,
						Quantity: ev.Quantity,
						Price:    ev.Price,
						Leverage: ev.Leverage,
					}
					fmt.Printf("  [event] place_order user=%s side=%s qty=%.4f price=%.2f lev=%.2f\n",
						ev.UserID, ev.Side, ev.Quantity, ev.Price, ev.Leverage)

					if err := s.orderUC.PlaceOrder(order); err != nil {
						fmt.Printf("    [error] place order failed: %v\n", err)
					}
				case "apply_funding":
					fmt.Printf("  [event] apply_funding at mark=%.2f\n", markPrice)
					if err := s.fundingUC.ApplyFundingAll(markPrice, markPrice); err != nil {
						fmt.Printf("    [error] apply_funding failed: %v\n", err)
					}
				case "close_position":
					fmt.Printf("  [event] close_position (user=%s) - not implemented, implement via place_order\n", ev.UserID)
				case "no_op":
					fmt.Printf("  [event] no_op\n")
				default:
					fmt.Printf("  [event] unknown action=%s\n", ev.Action)
				}
			}
		}

		// Setelah memproses event pada jam ini, cek likuidasi
		if err := s.liquidationUC.CheckAndLiquidate(markPrice); err != nil {
			fmt.Printf("  [error] liquidation check failed: %v\n", err)
		}
	}

	return nil
}

type NoopOrderUsecase struct{}

func NewNoopOrderUsecase() *NoopOrderUsecase { return &NoopOrderUsecase{} }

func (n *NoopOrderUsecase) PlaceOrder(o *domain.Order) error {
	fmt.Printf("    [noop-order] received order: user=%s side=%s qty=%.4f price=%.2f lev=%.2f\n",
		o.UserID, o.Side, o.Quantity, o.Price, o.Leverage)
	return nil
}

type NoopFundingUsecase struct{}

func NewNoopFundingUsecase() *NoopFundingUsecase { return &NoopFundingUsecase{} }

func (n *NoopFundingUsecase) ApplyFundingAll(markPrice, indexPrice float64) error {
	var fundingRate float64
	if indexPrice != 0 {
		fundingRate = (markPrice - indexPrice) / indexPrice * (1.0 / 8.0)
	}
	fmt.Printf("    [noop-funding] mark=%.2f index=%.2f funding_rate=%.8f\n", markPrice, indexPrice, fundingRate)

	return nil
}

type NoopLiquidationUsecase struct{}

func NewNoopLiquidationUsecase() *NoopLiquidationUsecase { return &NoopLiquidationUsecase{} }

func (n *NoopLiquidationUsecase) CheckAndLiquidate(markPrice float64) error {

	fmt.Printf("    [noop-liquidation] check at mark=%.2f\n", markPrice)
	return nil
}
