package grpc

import (
	"context"
	"log"
	"net"

	pb "order-service/gen/reservations"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ReservationsServer реализует ReservationsService
type ReservationsServer struct {
	pb.UnimplementedReservationsServiceServer
}

// GetReservationsByUserAndItem - обработчик для получения резерваций
func (s *ReservationsServer) GetReservationsByUserAndItem(ctx context.Context, req *pb.GetReservationsRequest) (*pb.GetReservationsResponse, error) {
	log.Printf("GRPC ReservationsServer: GetReservationsByUserAndItem called: user_id=%d, item_id=%d", req.GetUserId(), req.GetItemId())

	// Заглушка - возвращаем тестовые резервации
	reservation := &pb.Reservation{
		Id:        1,
		ItemId:    req.GetItemId(),
		UserId:    req.GetUserId(),
		ItemType:  "weapon",
		Status:    1, // pending
		ExpiresAt: timestamppb.Now(),
		CreatedAt: timestamppb.Now(),
	}

	return &pb.GetReservationsResponse{
		Reservations: []*pb.Reservation{reservation},
	}, nil
}

// StartReservationsServer запускает GRPC сервер для Reservations
func StartReservationsServer(port string) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	pb.RegisterReservationsServiceServer(s, &ReservationsServer{})

	log.Printf("Reservations GRPC Server listening on :%s", port)
	return s.Serve(lis)
}
