package eon

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	openapiclient "github.com/eon-io/eon-sdk-go"
)

type TestConfig struct {
	BaseURL      string
	ClientID     string
	ClientSecret string
}

func loadTestConfig() (*TestConfig, error) {
	baseURL := os.Getenv("EON_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost"
	}

	clientID := os.Getenv("EON_CLIENT_ID")
	clientSecret := os.Getenv("EON_CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("EON_CLIENT_ID and EON_CLIENT_SECRET environment variables are required for authenticated tests")
	}

	return &TestConfig{
		BaseURL:      baseURL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}, nil
}

func getAccessToken(cfg *openapiclient.Configuration, clientID, clientSecret string) (string, error) {
	apiClient := openapiclient.NewAPIClient(cfg)

	credentials := openapiclient.NewApiCredentials(clientID, clientSecret)

	tokenResp, _, err := apiClient.AuthAPI.GetAccessToken(context.Background()).
		ApiCredentials(*credentials).
		Execute()

	if err != nil {
		return "", fmt.Errorf("failed to get access token: %w", err)
	}

	if tokenResp.AccessToken == nil {
		return "", fmt.Errorf("access token is nil in response")
	}

	return *tokenResp.AccessToken, nil
}

func GetTestConfiguration() (*openapiclient.Configuration, context.Context, error) {
	testConfig, err := loadTestConfig()
	if err != nil {
		return nil, nil, err
	}

	cfg := openapiclient.NewConfiguration()

	parsedURL, err := url.Parse(testConfig.BaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid EON_BASE_URL: %w", err)
	}

	cfg.Scheme = parsedURL.Scheme
	if cfg.Scheme == "" {
		cfg.Scheme = "http"
	}

	cfg.Host = parsedURL.Host
	if cfg.Host == "" {
		cfg.Host = strings.TrimPrefix(testConfig.BaseURL, parsedURL.Scheme+"://")
	}

	accessToken, err := getAccessToken(cfg, testConfig.ClientID, testConfig.ClientSecret)
	if err != nil {
		return nil, nil, err
	}

	ctx := context.WithValue(context.Background(), openapiclient.ContextAccessToken, accessToken)

	return cfg, ctx, nil
}
