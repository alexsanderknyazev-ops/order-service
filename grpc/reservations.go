package grpc

import (
	"context"

	pb "order-service/gen/reservations"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ReservationsClient struct {
	conn   *grpc.ClientConn
	client pb.ReservationsServiceClient
}

func NewReservationsClient(addr string) (*ReservationsClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &ReservationsClient{
		conn:   conn,
		client: pb.NewReservationsServiceClient(conn),
	}, nil
}

func (c *ReservationsClient) Close() error {
	return c.conn.Close()
}

func (c *ReservationsClient) GetReservationsByUserAndItem(ctx context.Context, userID, itemID uint64) ([]*pb.Reservation, error) {
	resp, err := c.client.GetReservationsByUserAndItem(ctx, &pb.GetReservationsRequest{
		UserId: userID,
		ItemId: itemID,
	})
	if err != nil {
		return nil, err
	}
	return resp.GetReservations(), nil
}
