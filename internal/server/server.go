package server

import (
	"fmt"
	"log/slog"
	"net"

	"google.golang.org/grpc"

	ordersServiceRPC "github.com/Izumra/order-service-BC/internal/grpc/orders"
	"github.com/Izumra/order-service-BC/internal/services/orders"
)

type Services struct {
	Order *orders.Service
}

type RPCServer struct {
	logger *slog.Logger
	server *grpc.Server
	port   int
}

func New(
	logger *slog.Logger,
	port int,
	services Services,
) *RPCServer {
	server := grpc.NewServer()

	ordersServiceRPC.RegOrdersAPI(server, services.Order)

	return &RPCServer{
		logger: logger,
		server: server,
		port:   port,
	}
}

func (s *RPCServer) Run(errChan chan<- error) error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return err
	}

	go func(chanErr chan<- error) {
		chanErr <- s.server.Serve(listener)
	}(errChan)

	s.logger.Info(
		"RPC server of the order service was launched",
		slog.String("address", listener.Addr().String()),
	)

	return nil
}

func (s *RPCServer) Stop() {
	s.server.GracefulStop()
	fmt.Println()
	s.logger.Info("server RPC of the order servie successfully stopped", slog.Int("port", s.port))
}
