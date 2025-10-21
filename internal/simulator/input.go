package simulator

import (
	"encoding/json"
	"os"

	"perp_simulator/internal/domain"
)

type InputData struct {
	Users []struct {
		ID         string  `json:"id"`
		Collateral float64 `json:"collateral"`
	} `json:"users"`
	Prices []float64      `json:"prices"`
	Events []domain.Event `json:"events"`
}

func LoadInput(path string) (*InputData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var input InputData
	if err := json.Unmarshal(data, &input); err != nil {
		return nil, err
	}

	return &input, nil
}
