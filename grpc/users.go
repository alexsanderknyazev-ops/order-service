package grpc

import (
	"context"

	pb "order-service/gen/users"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UsersClient struct {
	conn   *grpc.ClientConn
	client pb.UsersServiceClient
}

func NewUsersClient(addr string) (*UsersClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &UsersClient{
		conn:   conn,
		client: pb.NewUsersServiceClient(conn),
	}, nil
}

func (c *UsersClient) Close() error {
	return c.conn.Close()
}

func (c *UsersClient) GetUserByEmail(ctx context.Context, email string) (*pb.User, error) {
	resp, err := c.client.GetUserByEmail(ctx, &pb.GetUserByEmailRequest{
		Email: email,
	})
	if err != nil {
		return nil, err
	}
	return resp.GetUser(), nil
}

func (c *UsersClient) ValidateUser(ctx context.Context, email string) (bool, error) {
	resp, err := c.client.ValidateUser(ctx, &pb.ValidateUserRequest{
		Email: email,
	})
	if err != nil {
		return false, err
	}
	return resp.GetValid(), nil
}
