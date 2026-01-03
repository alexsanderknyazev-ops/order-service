package grpc

import (
	"context"

	pb "order-service/gen/market"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MarketClient struct {
	conn   *grpc.ClientConn
	client pb.MarketServiceClient
}

func NewMarketClient(addr string) (*MarketClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &MarketClient{
		conn:   conn,
		client: pb.NewMarketServiceClient(conn),
	}, nil
}

func (c *MarketClient) Close() error {
	return c.conn.Close()
}

func (c *MarketClient) GetWeaponByName(ctx context.Context, name string) (*pb.Weapon, error) {
	resp, err := c.client.GetWeaponByName(ctx, &pb.GetWeaponByNameRequest{
		Name: name,
	})
	if err != nil {
		return nil, err
	}
	return resp.GetWeapon(), nil
}

func (c *MarketClient) GetArmorByName(ctx context.Context, name string) (*pb.Armor, error) {
	resp, err := c.client.GetArmorByName(ctx, &pb.GetArmorByNameRequest{
		Name: name,
	})
	if err != nil {
		return nil, err
	}
	return resp.GetArmor(), nil
}
