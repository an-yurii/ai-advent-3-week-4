package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// TokenManager manages OAuth2 tokens for Gigachat API
type TokenManager interface {
	GetToken() (string, error)
	RefreshToken() error
	IsTokenExpired() bool
}

// OAuth2TokenManager implements TokenManager using OAuth2 client credentials flow
type OAuth2TokenManager struct {
	config     *oauth2.Config
	token      *oauth2.Token
	mu         sync.RWMutex
	tokenURL   string
	cachePath  string
	httpClient *http.Client
}

// TokenCache represents the token cache structure
type TokenCache struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	Expiry      time.Time `json:"expiry"`
}

// NewTokenManager creates a new token manager
func NewTokenManager(clientID, clientSecret, tokenURL, cachePath string) TokenManager {
	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint: oauth2.Endpoint{
			TokenURL: tokenURL,
		},
	}

	return &OAuth2TokenManager{
		config:     config,
		tokenURL:   tokenURL,
		cachePath:  cachePath,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// GetToken returns a valid access token, refreshing if necessary
func (tm *OAuth2TokenManager) GetToken() (string, error) {
	tm.mu.RLock()
	token := tm.token
	tm.mu.RUnlock()

	// If we have a valid token, return it
	if token != nil && !token.Expiry.Before(time.Now().Add(5*time.Minute)) {
		return token.AccessToken, nil
	}

	// Try to load from cache first
	if tm.cachePath != "" {
		cachedToken, err := tm.loadTokenFromCache()
		if err == nil && cachedToken != nil && !cachedToken.Expiry.Before(time.Now().Add(5*time.Minute)) {
			tm.mu.Lock()
			tm.token = cachedToken
			tm.mu.Unlock()
			return cachedToken.AccessToken, nil
		}
	}

	// Acquire new token
	if err := tm.RefreshToken(); err != nil {
		return "", fmt.Errorf("failed to refresh token: %w", err)
	}

	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.token.AccessToken, nil
}

// RefreshToken acquires a new access token
func (tm *OAuth2TokenManager) RefreshToken() error {
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, tm.httpClient)

	// Use client credentials flow
	clientConfig := clientcredentials.Config{
		ClientID:     tm.config.ClientID,
		ClientSecret: tm.config.ClientSecret,
		TokenURL:     tm.tokenURL,
	}

	token, err := clientConfig.Token(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire token: %w", err)
	}

	tm.mu.Lock()
	tm.token = token
	tm.mu.Unlock()

	// Save to cache if cache path is configured
	if tm.cachePath != "" {
		if err := tm.saveTokenToCache(token); err != nil {
			// Log but don't fail if cache save fails
			fmt.Fprintf(os.Stderr, "Warning: failed to cache token: %v\n", err)
		}
	}

	return nil
}

// IsTokenExpired checks if the current token is expired or about to expire
func (tm *OAuth2TokenManager) IsTokenExpired() bool {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	if tm.token == nil {
		return true
	}

	// Consider token expired if it will expire in less than 5 minutes
	return tm.token.Expiry.Before(time.Now().Add(5 * time.Minute))
}

// loadTokenFromCache loads token from cache file
func (tm *OAuth2TokenManager) loadTokenFromCache() (*oauth2.Token, error) {
	expandedPath := expandPath(tm.cachePath)

	file, err := os.Open(expandedPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	var cache TokenCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil, err
	}

	token := &oauth2.Token{
		AccessToken: cache.AccessToken,
		TokenType:   cache.TokenType,
		Expiry:      cache.Expiry,
	}

	return token, nil
}

// saveTokenToCache saves token to cache file
func (tm *OAuth2TokenManager) saveTokenToCache(token *oauth2.Token) error {
	expandedPath := expandPath(tm.cachePath)

	// Create directory if it doesn't exist
	dir := filepath.Dir(expandedPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	cache := TokenCache{
		AccessToken: token.AccessToken,
		TokenType:   token.TokenType,
		Expiry:      token.Expiry,
	}

	data, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(expandedPath, data, 0600)
}

// expandPath expands ~ to home directory
func expandPath(path string) string {
	if len(path) > 0 && path[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[1:])
	}
	return path
}
