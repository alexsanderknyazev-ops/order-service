package grpc

import (
	"context"
	"log"
	"net"

	pb "order-service/gen/users"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// UsersServer реализует UsersService
type UsersServer struct {
	pb.UnimplementedUsersServiceServer
}

// GetUserByEmail - обработчик для получения пользователя
func (s *UsersServer) GetUserByEmail(ctx context.Context, req *pb.GetUserByEmailRequest) (*pb.GetUserByEmailResponse, error) {
	log.Printf("GRPC UsersServer: GetUserByEmail called: %s", req.GetEmail())

	// Заглушка - возвращаем тестового пользователя
	user := &pb.User{
		Id:        1,
		Email:     req.GetEmail(),
		NickName:  "TestUser",
		Phone:     "+1234567890",
		Rate:      100,
		CreatedAt: timestamppb.Now(),
	}

	return &pb.GetUserByEmailResponse{
		User: user,
	}, nil
}

// ValidateUser - обработчик для валидации пользователя
func (s *UsersServer) ValidateUser(ctx context.Context, req *pb.ValidateUserRequest) (*pb.ValidateUserResponse, error) {
	log.Printf("GRPC UsersServer: ValidateUser called: %s", req.GetEmail())

	// Всегда возвращаем true для теста
	return &pb.ValidateUserResponse{
		Valid: true,
	}, nil
}

// StartUsersServer запускает GRPC сервер для Users
func StartUsersServer(port string) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	pb.RegisterUsersServiceServer(s, &UsersServer{})

	log.Printf("Users GRPC Server listening on :%s", port)
	return s.Serve(lis)
}
