package service

import (
	"context"
	"fmt"
	"log"
	"order-service/clients"
)

const (
	usersClient  = "http://user-service:8072"
	armorClient  = "http://market-service:8070"
	weaponClient = "http://market-service:8070"
	reservClient = "http://reserv-service:8074"
)

func CreateOrder(email string, name string) (*clients.UserResponse, *clients.WeaponResponse, *clients.ArmorResponse, []clients.ReservResponse, error) {
	log.Println("Get User")

	if usersClient == "" || weaponClient == "" || armorClient == "" {
		return nil, nil, nil, nil, fmt.Errorf("не заданы URL сервисов")
	}

	clientUser := clients.NewUsersClient(usersClient)
	clientWeapon := clients.NewWeaponClient(weaponClient)
	clientArmor := clients.NewArmorClient(armorClient)
	clientReserv := clients.NewGetReservClient(reservClient)
	ctx := context.Background()

	// Получаем пользователя
	user, err := clientUser.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("ошибка получения пользователя: %w", err)
	}

	// Ищем оружие (может быть nil если не найдено)
	weapon, err1 := clientWeapon.GetWeaponByName(ctx, name)
	if err1 != nil {
		log.Printf("Оружие не найдено: %v", err1)
		weapon = nil // Явно устанавливаем nil
	}

	// Ищем броню (может быть nil если не найдено)
	armor, err2 := clientArmor.GetArmorByName(ctx, name)
	if err2 != nil {
		log.Printf("Броня не найдена: %v", err2)
		armor = nil // Явно устанавливаем nil
	}

	// Если не найдено ни оружия, ни брони
	if weapon == nil && armor == nil {
		return nil, nil, nil, nil, fmt.Errorf("ни оружие, ни броня не найдены")
	}
	var reservs []clients.ReservResponse
	var err3 error
	if weapon == nil {
		reservs, err3 = clientReserv.GetReservationsByUserAndItem(ctx, user.ID, armor.ID)
		if err3 != nil {
			log.Printf("Резервы не найдены не найдена: %v", err3)
			reservs = nil // Явно устанавливаем nil
		}
	}
	if armor == nil {
		reservs, err3 = clientReserv.GetReservationsByUserAndItem(ctx, user.ID, weapon.ID)
		if err3 != nil {
			log.Printf("Резервы не найдены не найдена: %v", err3)
			reservs = nil // Явно устанавливаем nil
		}
	}

	log.Printf("Пользователь: %v", user)
	if weapon != nil {
		log.Printf("Оружие: %v", weapon)
	}
	if armor != nil {
		log.Printf("Броня: %v", armor)
	}
	log.Println("Резервов на этот item ", len(reservs))

	return user, weapon, armor, reservs, nil
}
