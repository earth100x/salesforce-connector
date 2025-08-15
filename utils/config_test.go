package utils

import (
	"os"
	"testing"
	
	"salesforce-connector/types"
)

func TestLoadSalesforceConfig(t *testing.T) {
	// Test with missing SALESFORCE_LOGIN_URL
	_, err := LoadSalesforceConfig()
	if err == nil {
		t.Error("Expected error when SALESFORCE_LOGIN_URL is missing")
	}

	// Test with valid OAuth configuration
	os.Setenv("SALESFORCE_LOGIN_URL", "https://login.salesforce.com")
	os.Setenv("SALESFORCE_ACCESS_TOKEN", "test_token")
	
	config, err := LoadSalesforceConfig()
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	
	if config.LoginURL != "https://login.salesforce.com" {
		t.Errorf("Expected LoginURL to be 'https://login.salesforce.com', got '%s'", config.LoginURL)
	}
	
	if config.AuthMethod != "oauth" {
		t.Errorf("Expected AuthMethod to be 'oauth', got '%s'", config.AuthMethod)
	}
	
	if config.AccessToken != "test_token" {
		t.Errorf("Expected AccessToken to be 'test_token', got '%s'", config.AccessToken)
	}

	// Clean up
	os.Unsetenv("SALESFORCE_LOGIN_URL")
	os.Unsetenv("SALESFORCE_ACCESS_TOKEN")
}

func TestValidateConfig(t *testing.T) {
	// Test valid HTTPS URL
	config := &types.SalesforceConfig{
		LoginURL:   "https://login.salesforce.com",
		AuthMethod: "oauth",
		AccessToken: "test_token",
	}
	
	err := ValidateConfig(config)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// Test invalid HTTP URL
	config.LoginURL = "http://login.salesforce.com"
	err = ValidateConfig(config)
	if err == nil {
		t.Error("Expected error for HTTP URL")
	}

	// Test OAuth validation
	config.LoginURL = "https://login.salesforce.com"
	config.AccessToken = ""
	err = ValidateConfig(config)
	if err == nil {
		t.Error("Expected error for empty access token")
	}
}
