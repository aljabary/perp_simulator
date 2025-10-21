package main

import (
	"fmt"
	"perp_simulator/internal/config"
	"perp_simulator/internal/simulator"
	"perp_simulator/internal/usecase"
)

func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)
	//db := config.NewDatabase(viperConfig, log)
	//validate := config.NewValidator(viperConfig)
	//app := config.NewFiber(viperConfig)
	//producer := config.NewKafkaProducer(viperConfig, log)

	fmt.Println("=== Perpetual Futures Trading Simulator ===")

	input, err := simulator.LoadInput("data/sample_input.json")
	if err != nil {
		log.Fatalf("gagal baca input: %v", err)
	}

	orderUC := usecase.NewNoopOrderUsecase()
	fundingUC := usecase.NewNoopFundingUsecase()
	liquidUC := usecase.NewNoopLiquidationUsecase()

	simUsecase := usecase.NewSimulationUsecase(orderUC, fundingUC, liquidUC)

	engine := simulator.NewEngine(simUsecase, input.Prices, input.Events)
	// Run simulasi
	if err := engine.Run(); err != nil {
		log.Fatalf("simulasi gagal: %v", err)
	}

	fmt.Println("=== Simulasi selesai ===")

	//config.Bootstrap(&config.BootstrapConfig{
	//	//DB:       db,
	//	App:      app,
	//	Log:      log,
	//	Validate: validate,
	//	Config:   viperConfig,
	//	//Producer: producer,
	//})

	//webPort := viperConfig.GetInt("web.port")
	//app.Listen(fmt.Sprintf(":%d", webPort))
}
