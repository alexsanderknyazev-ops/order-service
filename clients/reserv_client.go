package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ReservResponse struct {
	ID        uint64  `json:"id"`
	IdItem    uint64  `json:"id_item"`
	IdUser    uint64  `json:"id_user"`
	ItemType  string  `json:"item_type"`
	Status    uint64  `json:"status"`
	ExpiresAt string  `json:"expires_at"`
	CreatedAt *string `json:"created_at"`
}

type ReservClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewGetReservClient(baseURL string) *ReservClient {
	return &ReservClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *ReservClient) GetReservationsByUserAndItem(ctx context.Context, userID uint64, itemID uint64) ([]ReservResponse, error) {
	url := fmt.Sprintf("%s/api/v1/reserves/user/%s/item/%s", c.baseURL, userID, itemID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call reserv service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("reservations for user %s and item %s not found", userID, itemID)
		}
		return nil, fmt.Errorf("reserv service returned error: %d", resp.StatusCode)
	}

	var reservations []ReservResponse // Слайс для массива
	if err := json.NewDecoder(resp.Body).Decode(&reservations); err != nil {
		return nil, fmt.Errorf("failed to decode reservations response: %w", err)
	}

	return reservations, nil // Возвращаем слайс
}
