package memory

import "perp_simulator/internal/domain"

type OrderRepo struct {
	orders []*domain.Order
}

func NewOrderRepo() *OrderRepo {
	return &OrderRepo{orders: []*domain.Order{}}
}

func (r *OrderRepo) Save(order *domain.Order) error {
	r.orders = append(r.orders, order)
	return nil
}

func (r *OrderRepo) GetOpenOrders(side string) ([]*domain.Order, error) {
	// filter r.orders
	return nil, nil
}

func (r *OrderRepo) Update(order *domain.Order) error {

	return nil
}
