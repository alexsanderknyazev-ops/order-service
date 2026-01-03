package grpc

import (
	"log"

	pb_market "order-service/gen/market"
	pb_reservations "order-service/gen/reservations"
	pb_users "order-service/gen/users"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ClientManager управляет всеми GRPC клиентами
type ClientManager struct {
	marketClient       pb_market.MarketServiceClient
	reservationsClient pb_reservations.ReservationsServiceClient
	usersClient        pb_users.UsersServiceClient
	connections        []*grpc.ClientConn
}

// NewClientManager создает менеджер клиентов
func NewClientManager() (*ClientManager, error) {
	manager := &ClientManager{}
	var err error

	// Подключаемся к Market сервису
	marketConn, err := grpc.NewClient("market-service:50061",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}
	manager.marketClient = pb_market.NewMarketServiceClient(marketConn)
	manager.connections = append(manager.connections, marketConn)

	// Подключаемся к Reservations сервису
	reservationsConn, err := grpc.NewClient("reserv-service:50062",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		manager.Close()
		return nil, err
	}
	manager.reservationsClient = pb_reservations.NewReservationsServiceClient(reservationsConn)
	manager.connections = append(manager.connections, reservationsConn)

	// Подключаемся к Users сервису
	usersConn, err := grpc.NewClient("user-service:50063",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		manager.Close()
		return nil, err
	}
	manager.usersClient = pb_users.NewUsersServiceClient(usersConn)
	manager.connections = append(manager.connections, usersConn)

	log.Println("All GRPC clients connected")
	return manager, nil
}

// Close закрывает все соединения
func (cm *ClientManager) Close() {
	for _, conn := range cm.connections {
		if conn != nil {
			conn.Close()
		}
	}
}

// GetMarketClient возвращает клиент Market
func (cm *ClientManager) GetMarketClient() pb_market.MarketServiceClient {
	return cm.marketClient
}

// GetReservationsClient возвращает клиент Reservations
func (cm *ClientManager) GetReservationsClient() pb_reservations.ReservationsServiceClient {
	return cm.reservationsClient
}

// GetUsersClient возвращает клиент Users
func (cm *ClientManager) GetUsersClient() pb_users.UsersServiceClient {
	return cm.usersClient
}

// Глобальный экземпляр (для простоты)
var globalClientManager *ClientManager

// InitClients инициализирует глобальных клиентов
func InitClients() error {
	var err error
	globalClientManager, err = NewClientManager()
	return err
}

// GetClientManager возвращает глобальный менеджер клиентов
func GetClientManager() *ClientManager {
	return globalClientManager
}
