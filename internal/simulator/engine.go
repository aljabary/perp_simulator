package simulator

import (
	"fmt"
	"perp_simulator/internal/domain"
	"perp_simulator/internal/usecase"
)

type Engine struct {
	simUsecase *usecase.SimulationUsecase
	prices     []float64
	events     []domain.Event
}

func NewEngine(simUsecase *usecase.SimulationUsecase, prices []float64, events []domain.Event) *Engine {
	return &Engine{
		simUsecase: simUsecase,
		prices:     prices,
		events:     events,
	}
}

// Run menjalankan simulasi
func (e *Engine) Run() error {
	fmt.Println("Starting simulation...")
	return e.simUsecase.RunSimulation(e.prices, e.events)
}
