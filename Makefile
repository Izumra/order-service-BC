artifact:
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o ./build/order_service ./cmd/order/main.go
