package service

import (
	"context"
	"fmt"
	"log"
	"order-service/clients"
	pb_market "order-service/gen/market"
	pb_reservations "order-service/gen/reservations"
	pb_users "order-service/gen/users"
	"order-service/grpc"
	"time"
)

// CreateOrderGRPC создает заказ через GRPC вызовы
func CreateOrderGRPC(email, nameItem string) (*clients.UserResponse, *clients.WeaponResponse, *clients.ArmorResponse, []clients.ReservResponse, error) {
	log.Println("CreateOrderGRPC: Getting user and item via GRPC")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Получаем менеджер клиентов
	clientManager := grpc.GetClientManager()
	if clientManager == nil {
		return nil, nil, nil, nil, fmt.Errorf("GRPC clients not initialized")
	}

	// 1. Получаем пользователя через GRPC
	userResp, err := clientManager.GetUsersClient().GetUserByEmail(ctx, &pb_users.GetUserByEmailRequest{
		Email: email,
	})
	if err != nil {
		log.Printf("GRPC Error getting user: %v", err)
		return nil, nil, nil, nil, fmt.Errorf("user not found via GRPC: %w", err)
	}

	userProto := userResp.GetUser()
	user := &clients.UserResponse{
		ID:        userProto.GetId(),
		Email:     userProto.GetEmail(),
		NickName:  userProto.GetNickName(),
		Phone:     userProto.GetPhone(),
		Rate:      userProto.GetRate(),
		CreatedAt: userProto.GetCreatedAt().AsTime().Format(time.RFC3339),
	}

	if userProto.GetDeletedAt() != nil {
		deletedAt := userProto.GetDeletedAt().AsTime().Format(time.RFC3339)
		user.DeletedAt = &deletedAt
	}

	log.Printf("GRPC: Found user: %s (ID: %d)", user.Email, user.ID)

	// 2. Пробуем получить оружие через GRPC
	var weapon *clients.WeaponResponse
	var armor *clients.ArmorResponse

	weaponResp, weaponErr := clientManager.GetMarketClient().GetWeaponByName(ctx, &pb_market.GetWeaponByNameRequest{
		Name: nameItem,
	})

	if weaponErr == nil && weaponResp.GetWeapon() != nil {
		weaponProto := weaponResp.GetWeapon()
		weapon = &clients.WeaponResponse{
			ID:            weaponProto.GetId(),
			Name:          weaponProto.GetName(),
			WeaponType:    weaponProto.GetWeaponType(),
			DamageMin:     weaponProto.GetDamageMin(),
			DamageMax:     weaponProto.GetDamageMax(),
			Weight:        weaponProto.GetWeight(),
			Price:         weaponProto.GetPrice(),
			Rarity:        weaponProto.GetRarity(),
			SpecialEffect: weaponProto.GetSpecialEffect(),
			CreatedAt:     weaponProto.GetCreatedAt().AsTime().Format(time.RFC3339),
		}
		log.Printf("GRPC: Found weapon: %s (ID: %d)", weapon.Name, weapon.ID)
	} else {
		// Пробуем получить броню через GRPC
		armorResp, armorErr := clientManager.GetMarketClient().GetArmorByName(ctx, &pb_market.GetArmorByNameRequest{
			Name: nameItem,
		})
		if armorErr == nil && armorResp.GetArmor() != nil {
			armorProto := armorResp.GetArmor()
			armor = &clients.ArmorResponse{
				ID:            armorProto.GetId(),
				Name:          armorProto.GetName(),
				ArmorType:     armorProto.GetArmorType(),
				Defense:       armorProto.GetDefense(),
				Weight:        armorProto.GetWeight(),
				Price:         armorProto.GetPrice(),
				Rarity:        armorProto.GetRarity(),
				SpecialEffect: armorProto.GetSpecialEffect(),
				CreatedAt:     armorProto.GetCreatedAt().AsTime().Format(time.RFC3339),
			}
			log.Printf("GRPC: Found armor: %s (ID: %d)", armor.Name, armor.ID)
		} else {
			log.Printf("GRPC: Neither weapon nor armor found: %s (weapon error: %v, armor error: %v)",
				nameItem, weaponErr, armorErr)
			return nil, nil, nil, nil, fmt.Errorf("item not found via GRPC")
		}
	}

	// 3. Получаем резервации через GRPC
	var itemID uint64
	if weapon != nil {
		itemID = weapon.ID
	} else {
		itemID = armor.ID
	}

	var reservs []clients.ReservResponse
	reservationsResp, err := clientManager.GetReservationsClient().GetReservationsByUserAndItem(ctx, &pb_reservations.GetReservationsRequest{
		UserId: user.ID,
		ItemId: itemID,
	})
	if err != nil {
		log.Printf("GRPC Error getting reservations: %v", err)
		reservs = nil
	} else {
		for _, r := range reservationsResp.GetReservations() {
			reserv := clients.ReservResponse{
				ID:        r.GetId(),
				IdItem:    r.GetItemId(),
				IdUser:    r.GetUserId(),
				ItemType:  r.GetItemType(),
				Status:    r.GetStatus(),
				ExpiresAt: r.GetExpiresAt().AsTime().Format(time.RFC3339),
			}
			if r.GetCreatedAt() != nil {
				createdAt := r.GetCreatedAt().AsTime().Format(time.RFC3339)
				reserv.CreatedAt = &createdAt
			}
			reservs = append(reservs, reserv)
		}
	}

	log.Printf("GRPC: User: %v", user)
	if weapon != nil {
		log.Printf("GRPC: Weapon: %v", weapon)
	}
	if armor != nil {
		log.Printf("GRPC: Armor: %v", armor)
	}
	log.Printf("GRPC: Reservations for this item: %d", len(reservs))

	return user, weapon, armor, reservs, nil
}
