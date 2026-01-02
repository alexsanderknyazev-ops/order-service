package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type WeaponResponse struct {
	ID            uint64  `json:"id"`
	Name          string  `json:"name"`
	WeaponType    string  `json:"weapon_type"`
	DamageMin     uint64  `json:"damage_min"`
	DamageMax     uint64  `json:"damage_max"`
	Weight        float64 `json:"weight"`
	Price         uint64  `json:"price"`
	Rarity        string  `json:"rarity"`
	SpecialEffect string  `json:"special_effect"`
	CreatedAt     string  `json:"created_at"`
}

type ArmorResponse struct {
	ID            uint64  `json:"id"`
	Name          string  `json:"name"`
	ArmorType     string  `json:"armor_type"`
	Defense       uint64  `json:"defense"`
	Weight        float64 `json:"weight"`
	Price         uint64  `json:"price"`
	Rarity        string  `json:"rarity"`
	SpecialEffect string  `json:"special_effect"`
	CreatedAt     string  `json:"created_at"`
}

type WeaponClient struct {
	baseURL    string
	httpClient *http.Client
}

type ArmorClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewWeaponClient(baseURL string) *WeaponClient {
	return &WeaponClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func NewArmorClient(baseURL string) *ArmorClient {
	return &ArmorClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *WeaponClient) GetWeaponByName(ctx context.Context, name string) (*WeaponResponse, error) {

	url := fmt.Sprintf("%s/inventory/weapons/name/%s", c.baseURL, name)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call name service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("weapon with name %s not found", name)
		}
		return nil, fmt.Errorf("users service returned error: %d", resp.StatusCode)
	}

	var weapon WeaponResponse
	if err := json.NewDecoder(resp.Body).Decode(&weapon); err != nil {
		return nil, fmt.Errorf("failed to decode weapon response: %w", err)
	}

	return &weapon, nil
}

func (c *ArmorClient) GetArmorByName(ctx context.Context, name string) (*ArmorResponse, error) {

	url := fmt.Sprintf("%s/inventory/armors/name/%s", c.baseURL, name)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call name service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("armor with name %s not found", name)
		}
		return nil, fmt.Errorf("users service returned error: %d", resp.StatusCode)
	}

	var armor ArmorResponse
	if err := json.NewDecoder(resp.Body).Decode(&armor); err != nil {
		return nil, fmt.Errorf("failed to decode armor response: %w", err)
	}

	return &armor, nil
}
