package grpc

import (
	"context"
	"log"
	"net"

	pb "order-service/gen/market"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// MarketServer реализует MarketService
type MarketServer struct {
	pb.UnimplementedMarketServiceServer
}

// GetWeaponByName - обработчик для получения оружия
func (s *MarketServer) GetWeaponByName(ctx context.Context, req *pb.GetWeaponByNameRequest) (*pb.GetWeaponByNameResponse, error) {
	log.Printf("GRPC MarketServer: GetWeaponByName called: %s", req.GetName())

	// Заглушка - возвращаем тестовое оружие
	weapon := &pb.Weapon{
		Id:            1,
		Name:          req.GetName(),
		WeaponType:    "Sword",
		DamageMin:     10,
		DamageMax:     20,
		Weight:        5.5,
		Price:         1000,
		Rarity:        "Epic",
		SpecialEffect: "Fire damage",
		CreatedAt:     timestamppb.Now(),
	}

	return &pb.GetWeaponByNameResponse{
		Weapon: weapon,
	}, nil
}

// GetArmorByName - обработчик для получения брони
func (s *MarketServer) GetArmorByName(ctx context.Context, req *pb.GetArmorByNameRequest) (*pb.GetArmorByNameResponse, error) {
	log.Printf("GRPC MarketServer: GetArmorByName called: %s", req.GetName())

	// Заглушка - возвращаем тестовую броню
	armor := &pb.Armor{
		Id:            1,
		Name:          req.GetName(),
		ArmorType:     "Plate",
		Defense:       50,
		Weight:        20.0,
		Price:         2000,
		Rarity:        "Rare",
		SpecialEffect: "Magic resistance",
		CreatedAt:     timestamppb.Now(),
	}

	return &pb.GetArmorByNameResponse{
		Armor: armor,
	}, nil
}

// StartMarketServer запускает GRPC сервер для Market
func StartMarketServer(port string) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	pb.RegisterMarketServiceServer(s, &MarketServer{})

	log.Printf("Market GRPC Server listening on :%s", port)
	return s.Serve(lis)
}
