package utils

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"salesforce-connector/types"
)

// LoadSalesforceConfig loads and returns Salesforce configuration from environment variables
func LoadSalesforceConfig() (*types.SalesforceConfig, error) {
	// Load .env file if it exists
	godotenv.Load()

	loginURL := os.Getenv("SALESFORCE_LOGIN_URL")
	if loginURL == "" {
		return nil, fmt.Errorf("SALESFORCE_LOGIN_URL is required")
	}

	config := &types.SalesforceConfig{
		LoginURL: loginURL,
	}

	// Determine authentication method based on available environment variables
	if accessToken := os.Getenv("SALESFORCE_ACCESS_TOKEN"); accessToken != "" {
		config.AuthMethod = "oauth"
		config.AccessToken = accessToken
	} else if sessionID := os.Getenv("SALESFORCE_SESSION_ID"); sessionID != "" {
		config.AuthMethod = "session"
		config.SessionID = sessionID
	} else if clientID := os.Getenv("SALESFORCE_CLIENT_ID"); clientID != "" {
		if privateKey := os.Getenv("SALESFORCE_PRIVATE_KEY"); privateKey != "" {
			config.AuthMethod = "jwt"
			config.ClientID = clientID
			config.ClientSecret = os.Getenv("SALESFORCE_CLIENT_SECRET")
			config.PrivateKey = privateKey
			config.Username = os.Getenv("SALESFORCE_USERNAME")
		}
	} else if username := os.Getenv("SALESFORCE_USERNAME"); username != "" {
		if password := os.Getenv("SALESFORCE_PASSWORD"); password != "" {
			config.AuthMethod = "password"
			config.Username = username
			config.Password = password
			config.SecurityToken = os.Getenv("SALESFORCE_SECURITY_TOKEN")
		}
	}

	if config.AuthMethod == "" {
		return nil, fmt.Errorf(
			"Missing required authentication credentials. Please provide one of:\n" +
				"- SALESFORCE_ACCESS_TOKEN (for OAuth)\n" +
				"- SALESFORCE_SESSION_ID (for session)\n" +
				"- SALESFORCE_CLIENT_ID + SALESFORCE_PRIVATE_KEY (for JWT)\n" +
				"- SALESFORCE_USERNAME + SALESFORCE_PASSWORD (for password)")
	}

	return config, nil
}

// ValidateConfig validates that the configuration is properly formatted
func ValidateConfig(config *types.SalesforceConfig) error {
	if !strings.HasPrefix(config.LoginURL, "https://") {
		return fmt.Errorf("SALESFORCE_LOGIN_URL must be a valid HTTPS URL")
	}

	// Validate password authentication
	if config.AuthMethod == "password" {
		if !strings.Contains(config.Username, "@") {
			return fmt.Errorf("SALESFORCE_USERNAME must be a valid email address for password authentication")
		}

		if config.Password == "" {
			return fmt.Errorf("SALESFORCE_PASSWORD cannot be empty for password authentication")
		}

		if config.SecurityToken == "" {
			return fmt.Errorf("SALESFORCE_SECURITY_TOKEN cannot be empty for password authentication")
		}
	}

	// Validate OAuth authentication
	if config.AuthMethod == "oauth" {
		if config.AccessToken == "" {
			return fmt.Errorf("SALESFORCE_ACCESS_TOKEN cannot be empty for OAuth authentication")
		}
	}

	// Validate session authentication
	if config.AuthMethod == "session" {
		if config.SessionID == "" {
			return fmt.Errorf("SALESFORCE_SESSION_ID cannot be empty for session authentication")
		}
	}

	// Validate JWT authentication
	if config.AuthMethod == "jwt" {
		if config.ClientID == "" {
			return fmt.Errorf("SALESFORCE_CLIENT_ID cannot be empty for JWT authentication")
		}
		if config.PrivateKey == "" {
			return fmt.Errorf("SALESFORCE_PRIVATE_KEY cannot be empty for JWT authentication")
		}
		if config.Username == "" {
			return fmt.Errorf("SALESFORCE_USERNAME cannot be empty for JWT authentication")
		}
	}

	return nil
}
