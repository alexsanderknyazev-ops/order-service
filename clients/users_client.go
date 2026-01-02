package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type UserResponse struct {
	ID        uint64  `json:"id"`
	Email     string  `json:"email"`
	NickName  string  `json:"nick_name"`
	Phone     string  `json:"phone"`
	Rate      uint64  `json:"rate"`
	CreatedAt string  `json:"created_at"`
	DeletedAt *string `json:"deleted_at"`
}

type UsersClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewUsersClient(baseURL string) *UsersClient {
	return &UsersClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *UsersClient) GetUserByEmail(ctx context.Context, email string) (*UserResponse, error) {

	url := fmt.Sprintf("%s/users/email/%s", c.baseURL, email)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call users service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("user with email %s not found", email)
		}
		return nil, fmt.Errorf("users service returned error: %d", resp.StatusCode)
	}

	var user UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user response: %w", err)
	}

	return &user, nil
}

func (c *UsersClient) ValidateUser(ctx context.Context, email string) (bool, error) {
	_, err := c.GetUserByEmail(ctx, email)
	if err != nil {
		return false, nil
	}
	return true, nil
}
