package main

import (
	"fmt"
	"log"
	"os"

	"salesforce-connector/services"
	"salesforce-connector/types"
	"salesforce-connector/utils"
)

func main() {
	fmt.Println("🚀 Salesforce Connector - Basic Usage Example")

	// Load configuration from environment variables
	config, err := utils.LoadSalesforceConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Validate configuration
	if err := utils.ValidateConfig(config); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	fmt.Printf("✅ Configuration loaded successfully\n")
	fmt.Printf("   Login URL: %s\n", config.LoginURL)
	fmt.Printf("   Auth Method: %s\n", config.AuthMethod)
	fmt.Println()

	// Create Salesforce service
	salesforceService := services.NewSalesforceService(config)

	// Authenticate with Salesforce
	fmt.Println("🔐 Authenticating with Salesforce...")
	if err := salesforceService.Authenticate(); err != nil {
		log.Fatalf("Authentication failed: %v", err)
	}

	// Get connection info
	connectionInfo := salesforceService.GetConnectionInfo()
	if connectionInfo != nil {
		fmt.Printf("✅ Connected to: %s\n", connectionInfo.InstanceURL)
		fmt.Println()
	}

	// Example 1: Create a Case
	fmt.Println("📝 Example 1: Creating a Case")
	caseData := &types.CaseRecord{
		Subject:     "API Test Case from Go",
		Description: "This case was created using the Go Salesforce connector",
		Status:      "New",
		Priority:    "Medium",
		Origin:      "Web",
		Type:        "Technical",
	}

	result, err := salesforceService.CreateCase(caseData)
	if err != nil {
		log.Printf("Failed to create case: %v", err)
	} else if result.Success {
		fmt.Printf("✅ Case created successfully with ID: %s\n", result.ID)
	} else {
		fmt.Printf("❌ Failed to create case: %v\n", result.Errors)
	}
	fmt.Println()

	// Example 2: Execute a SOQL Query
	fmt.Println("🔍 Example 2: Executing SOQL Query")
	soqlQuery := "SELECT Id, Subject, Status, Priority FROM Case ORDER BY CreatedDate DESC LIMIT 5"
	
	queryResult, err := salesforceService.QuerySObject(soqlQuery)
	if err != nil {
		log.Printf("Query failed: %v", err)
	} else if queryResult.Success {
		fmt.Printf("✅ Query executed successfully. Found %d records.\n", queryResult.TotalSize)
		
		if len(queryResult.Records) > 0 {
			fmt.Println("   Recent Cases:")
			for i, record := range queryResult.Records {
				if i >= 3 { // Show only first 3
					fmt.Printf("   ... and %d more cases\n", len(queryResult.Records)-3)
					break
				}
				fmt.Printf("   %d. %v\n", i+1, record)
			}
		}
	} else {
		fmt.Printf("❌ Query failed: %v\n", queryResult.Errors)
	}
	fmt.Println()

	// Example 3: Test Connection
	fmt.Println("🔍 Example 3: Testing Connection")
	connectionInfo = salesforceService.GetConnectionInfo()
	if connectionInfo != nil {
		fmt.Println("✅ Connection is active")
		fmt.Printf("   Instance URL: %s\n", connectionInfo.InstanceURL)
		fmt.Printf("   Access Token: %s...\n", connectionInfo.AccessToken[:10])
	} else {
		fmt.Println("❌ No active connection")
	}
	fmt.Println()

	// Logout
	fmt.Println("👋 Logging out from Salesforce...")
	if err := salesforceService.Logout(); err != nil {
		log.Printf("Logout failed: %v", err)
	} else {
		fmt.Println("✅ Successfully logged out")
	}

	fmt.Println("\n🎉 Basic usage example completed!")
}

// Helper function to check if running in example mode
func isExampleMode() bool {
	return os.Getenv("SALESFORCE_EXAMPLE_MODE") == "true"
}
