
### Framework
- Fiber
- https://github.com/khannedy/golang-clean-architecture/

### Run simulation

```shell
go run cmd/web/main.go
```

### Data Simulation

```shell
- data/sample_input.json
```


### Data format

```shell
{
  "users": [
    {"id": "user1", "collateral": 10000},
    {"id": "user2", "collateral": 5000}
  ],
  "prices": [60000, 60500, 59500, 61000, 58000],
  "events": [
    {"time": 0, "action": "place_order", "user": "user1", "side": "buy", "quantity": 0.5, "price": 59500, "leverage": 5},
    {"time": 2, "action": "place_order", "user": "user2", "side": "sell", "quantity": 0.5, "price": 59500, "leverage": 3},
    {"time": 4, "action": "apply_funding"}
  ]
}

```