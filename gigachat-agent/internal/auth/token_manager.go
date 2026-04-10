package auth

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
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
	// Generate RqUID (UUIDv4) - using simple random generation for now
	rqUID := generateRqUID()

	// Create Basic Auth header - client secret is already base64 encoded
	authHeader := tm.config.ClientSecret

	// Prepare form data
	data := url.Values{}
	data.Set("scope", "GIGACHAT_API_PERS") // Default scope, could be configurable

	// Create request
	req, err := http.NewRequest("POST", tm.tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Basic "+authHeader)
	req.Header.Set("RqUID", rqUID)
	req.Header.Set("Accept", "application/json")

	// Send request
	resp, err := tm.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("authentication failed: %s: %s", resp.Status, string(body))
	}

	// Parse response
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresAt   int64  `json:"expires_at"`
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert expires_at (milliseconds) to time.Time
	expiry := time.UnixMilli(tokenResp.ExpiresAt)

	token := &oauth2.Token{
		AccessToken: tokenResp.AccessToken,
		TokenType:   "Bearer",
		Expiry:      expiry,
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

// generateRqUID generates a UUIDv4 string
func generateRqUID() string {
	// UUIDv4: 16 random bytes
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		// Fallback to timestamp-based pseudo-random if crypto/rand fails
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}

	// Set version bits (version 4)
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	// Set variant bits (RFC 4122)
	bytes[8] = (bytes[8] & 0x3f) | 0x80

	// Format as UUID
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		bytes[0:4],
		bytes[4:6],
		bytes[6:8],
		bytes[8:10],
		bytes[10:16])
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
