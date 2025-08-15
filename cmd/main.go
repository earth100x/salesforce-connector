package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"salesforce-connector/services"
	"salesforce-connector/types"
	"salesforce-connector/utils"
)

var (
	// Global flags
	subject     string
	description string
	status      string
	priority    string
	origin      string
	caseType    string
	accountID   string
	contactID   string
	ownerID     string
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "salesforce-connector",
		Short: "Go-based Salesforce connector",
		Long:  `A Go-based Salesforce connector that provides authentication and API operations for Salesforce.`,
		Version: "1.0.0",
	}

	// Create case command
	createCaseCmd := &cobra.Command{
		Use:   "create-case",
		Short: "Create a new Case record in Salesforce",
		Long:  `Create a new Case record in Salesforce with the specified details.`,
		RunE:  runCreateCase,
	}

	// Add required flags
	createCaseCmd.Flags().StringVarP(&subject, "subject", "s", "", "Case subject (required)")
	createCaseCmd.MarkFlagRequired("subject")

	// Add optional flags
	createCaseCmd.Flags().StringVarP(&description, "description", "d", "", "Case description")
	createCaseCmd.Flags().StringVar(&status, "status", "New", "Case status")
	createCaseCmd.Flags().StringVar(&priority, "priority", "Medium", "Case priority")
	createCaseCmd.Flags().StringVar(&origin, "origin", "Web", "Case origin")
	createCaseCmd.Flags().StringVar(&caseType, "type", "", "Case type")
	createCaseCmd.Flags().StringVar(&accountID, "account-id", "", "Related Account ID")
	createCaseCmd.Flags().StringVar(&contactID, "contact-id", "", "Related Contact ID")
	createCaseCmd.Flags().StringVar(&ownerID, "owner-id", "", "Case owner ID")

	// Test connection command
	testConnectionCmd := &cobra.Command{
		Use:   "test-connection",
		Short: "Test Salesforce connection without creating any records",
		Long:  `Test the Salesforce connection to verify authentication and connectivity.`,
		RunE:  runTestConnection,
	}

	// Query command
	queryCmd := &cobra.Command{
		Use:   "query",
		Short: "Execute a SOQL query",
		Long:  `Execute a SOQL query against Salesforce and return the results.`,
		Args:  cobra.ExactArgs(1),
		RunE:  runQuery,
	}

	// Create collection command
	createCollectionCmd := &cobra.Command{
		Use:   "create-collection",
		Short: "Create multiple records using sObject Collections",
		Long:  `Create multiple records in a single API call using Salesforce sObject Collections. Reads from a JSON file.`,
		Args:  cobra.ExactArgs(1),
		RunE:  runCreateCollection,
	}

	// Create tree command
	createTreeCmd := &cobra.Command{
		Use:   "create-tree",
		Short: "Create parent-child records using sObject Tree API",
		Long:  `Create parent and child records in a single API call using Salesforce sObject Tree API. Reads from a JSON file.`,
		Args:  cobra.ExactArgs(1),
		RunE:  runCreateTree,
	}

	// Add commands to root
	rootCmd.AddCommand(createCaseCmd, testConnectionCmd, queryCmd, createCollectionCmd, createTreeCmd)

	// Execute the root command
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// runCreateCase handles the create-case command
func runCreateCase(cmd *cobra.Command, args []string) error {
	fmt.Println("🚀 Starting Salesforce Case creation...")

	// Load and validate configuration
	config, err := utils.LoadSalesforceConfig()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %v", err)
	}

	if err := utils.ValidateConfig(config); err != nil {
		return fmt.Errorf("configuration validation failed: %v", err)
	}

	// Create Salesforce service and authenticate
	salesforceService := services.NewSalesforceService(config)
	if err := salesforceService.Authenticate(); err != nil {
		return fmt.Errorf("authentication failed: %v", err)
	}

	// Prepare case data
	caseData := &types.CaseRecord{
		Subject:   subject,
		Status:    status,
		Priority:  priority,
		Origin:    origin,
		Type:      caseType,
		AccountID: accountID,
		ContactID: contactID,
		OwnerID:   ownerID,
	}

	if description != "" {
		caseData.Description = description
	}

	fmt.Println("📝 Case data to create:")
	fmt.Printf("   Subject: %s\n", caseData.Subject)
	fmt.Printf("   Status: %s\n", caseData.Status)
	fmt.Printf("   Priority: %s\n", caseData.Priority)
	fmt.Printf("   Origin: %s\n", caseData.Origin)
	if caseData.Description != "" {
		fmt.Printf("   Description: %s\n", caseData.Description)
	}
	if caseData.Type != "" {
		fmt.Printf("   Type: %s\n", caseData.Type)
	}
	if caseData.AccountID != "" {
		fmt.Printf("   Account ID: %s\n", caseData.AccountID)
	}
	if caseData.ContactID != "" {
		fmt.Printf("   Contact ID: %s\n", caseData.ContactID)
	}
	if caseData.OwnerID != "" {
		fmt.Printf("   Owner ID: %s\n", caseData.OwnerID)
	}
	fmt.Println()

	// Create the case
	result, err := salesforceService.CreateCase(caseData)
	if err != nil {
		return fmt.Errorf("failed to create case: %v", err)
	}

	if result.Success {
		fmt.Println("🎉 Case created successfully!")
		fmt.Printf("🆔 Case ID: %s\n", result.ID)
	} else {
		fmt.Println("❌ Failed to create case:")
		for _, errMsg := range result.Errors {
			fmt.Printf("   - %s\n", errMsg)
		}
		os.Exit(1)
	}

	return nil
}

// runTestConnection handles the test-connection command
func runTestConnection(cmd *cobra.Command, args []string) error {
	fmt.Println("🔍 Testing Salesforce connection...")

	// Load and validate configuration
	config, err := utils.LoadSalesforceConfig()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %v", err)
	}

	if err := utils.ValidateConfig(config); err != nil {
		return fmt.Errorf("configuration validation failed: %v", err)
	}

	// Create Salesforce service and authenticate
	salesforceService := services.NewSalesforceService(config)
	if err := salesforceService.Authenticate(); err != nil {
		return fmt.Errorf("connection test failed: %v", err)
	}

	// Get connection info
	connectionInfo := salesforceService.GetConnectionInfo()
	if connectionInfo != nil {
		fmt.Println("✅ Connection successful!")
		fmt.Printf("🏢 Instance URL: %s\n", connectionInfo.InstanceURL)
		fmt.Printf("🔐 Access Token: %s...\n", connectionInfo.AccessToken[:10])
	} else {
		return fmt.Errorf("failed to get connection info")
	}

	return nil
}

// runQuery handles the query command
func runQuery(cmd *cobra.Command, args []string) error {
	soqlQuery := args[0]
	fmt.Printf("🔍 Executing SOQL query: %s\n", soqlQuery)

	// Load and validate configuration
	config, err := utils.LoadSalesforceConfig()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %v", err)
	}

	if err := utils.ValidateConfig(config); err != nil {
		return fmt.Errorf("configuration validation failed: %v", err)
	}

	// Create Salesforce service and authenticate
	salesforceService := services.NewSalesforceService(config)
	if err := salesforceService.Authenticate(); err != nil {
		return fmt.Errorf("authentication failed: %v", err)
	}

	// Execute the query
	result, err := salesforceService.QuerySObject(soqlQuery)
	if err != nil {
		return fmt.Errorf("query failed: %v", err)
	}

	if result.Success {
		fmt.Printf("📊 Query Results:\n")
		fmt.Printf("   Total Records: %d\n", result.TotalSize)
		fmt.Printf("   Done: %t\n", result.Done)
		
		if len(result.Records) > 0 {
			fmt.Printf("   Sample Records:\n")
			for i, record := range result.Records {
				if i >= 3 { // Show only first 3 records
					fmt.Printf("   ... and %d more records\n", len(result.Records)-3)
					break
				}
				fmt.Printf("   Record %d: %v\n", i+1, record)
			}
		}
	} else {
		fmt.Println("❌ Query failed:")
		for _, errMsg := range result.Errors {
			fmt.Printf("   - %s\n", errMsg)
		}
	}

	return nil
}

// runCreateCollection handles the create-collection command
func runCreateCollection(cmd *cobra.Command, args []string) error {
	jsonFilePath := args[0]
	fmt.Printf("🚀 Starting Salesforce sObject Collection creation from file: %s\n", jsonFilePath)

	// Load and validate configuration
	config, err := utils.LoadSalesforceConfig()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %v", err)
	}

	if err := utils.ValidateConfig(config); err != nil {
		return fmt.Errorf("configuration validation failed: %v", err)
	}

	// Create Salesforce service and authenticate
	salesforceService := services.NewSalesforceService(config)
	if err := salesforceService.Authenticate(); err != nil {
		return fmt.Errorf("authentication failed: %v", err)
	}

	// Read and parse the JSON file
	jsonData, err := os.ReadFile(jsonFilePath)
	if err != nil {
		return fmt.Errorf("failed to read JSON file: %v", err)
	}

	var collectionRequest types.SObjectCollectionRequest
	if err := json.Unmarshal(jsonData, &collectionRequest); err != nil {
		return fmt.Errorf("failed to parse JSON file: %v", err)
	}

	// Validate the request
	if len(collectionRequest.Records) == 0 {
		return fmt.Errorf("no records found in JSON file")
	}

	fmt.Printf("📝 Collection data to create:\n")
	fmt.Printf("   All or None: %t\n", collectionRequest.AllOrNone)
	fmt.Printf("   Total Records: %d\n", len(collectionRequest.Records))
	
	// Show details of each record
	for i, record := range collectionRequest.Records {
		fmt.Printf("   Record %d:\n", i+1)
		if recordType, ok := record.Attributes["type"]; ok {
			fmt.Printf("     Type: %s\n", recordType)
		}
		for fieldName, fieldValue := range record.Fields {
			fmt.Printf("     %s: %v\n", fieldName, fieldValue)
		}
	}
	fmt.Println()

	// Create the records using sObject Collections
	result, err := salesforceService.CreateSObjectCollection(&collectionRequest)
	if err != nil {
		return fmt.Errorf("failed to create collection: %v", err)
	}

	if result.Success {
		fmt.Println("🎉 All records created successfully!")
	} else {
		fmt.Println("⚠️  Some records failed to create:")
		for i, recordResult := range result.Results {
			if !recordResult.Success {
				fmt.Printf("   Record %d: ❌ Failed - %v\n", i+1, recordResult.Errors)
			} else {
				fmt.Printf("   Record %d: ✅ Success - ID: %s\n", i+1, recordResult.ID)
			}
		}
	}

	return nil
}

// runCreateTree handles the create-tree command
func runCreateTree(cmd *cobra.Command, args []string) error {
	jsonFilePath := args[0]
	fmt.Printf("🌳 Starting Salesforce sObject Tree creation from file: %s\n", jsonFilePath)

	// Load and validate configuration
	config, err := utils.LoadSalesforceConfig()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %v", err)
	}

	if err := utils.ValidateConfig(config); err != nil {
		return fmt.Errorf("configuration validation failed: %v", err)
	}

	// Create Salesforce service and authenticate
	salesforceService := services.NewSalesforceService(config)
	if err := salesforceService.Authenticate(); err != nil {
		return fmt.Errorf("authentication failed: %v", err)
	}

	// Read and parse the JSON file
	jsonData, err := os.ReadFile(jsonFilePath)
	if err != nil {
		return fmt.Errorf("failed to read JSON file: %v", err)
	}

	var treeRequest types.SObjectTreeRequest
	if err := json.Unmarshal(jsonData, &treeRequest); err != nil {
		return fmt.Errorf("failed to parse JSON file: %v", err)
	}

	// Validate the request
	if len(treeRequest.Records) == 0 {
		return fmt.Errorf("no records found in JSON file")
	}

	fmt.Printf("📝 Tree data to create:\n")
	fmt.Printf("   Total Parent Records: %d\n", len(treeRequest.Records))
	
	// Show details of each record and its children
	for i, record := range treeRequest.Records {
		fmt.Printf("   Record %d:\n", i+1)
		if recordType, ok := record.Attributes["type"]; ok {
			fmt.Printf("     Type: %s\n", recordType)
		}
		if refID, ok := record.Attributes["referenceId"]; ok {
			fmt.Printf("     Reference ID: %s\n", refID)
		}
		
		// Show fields
		for fieldName, fieldValue := range record.Fields {
			fmt.Printf("     %s: %v\n", fieldName, fieldValue)
		}
		
		// Show child relationships
		for relName, relValue := range record.RawData {
			if relName != "attributes" && isChildRelationship(relValue) {
				if childMap, ok := relValue.(map[string]interface{}); ok {
					if childRecords, ok := childMap["records"].([]interface{}); ok {
						fmt.Printf("     %s: %d child records\n", relName, len(childRecords))
					}
				}
			}
		}
	}
	fmt.Println()

	// Create the tree using sObject Tree API
	result, err := salesforceService.CreateSObjectTree(&treeRequest)
	if err != nil {
		return fmt.Errorf("failed to create tree: %v", err)
	}

	if result.Success {
		fmt.Println("🎉 All records in the tree created successfully!")
		fmt.Println("📋 Created Records:")
		for _, recordResult := range result.Results {
			fmt.Printf("   Reference ID: %s → Salesforce ID: %s\n", recordResult.ReferenceID, recordResult.ID)
		}
	} else {
		fmt.Println("⚠️  Some records failed to create:")
		for _, recordResult := range result.Results {
			if len(recordResult.Errors) > 0 {
				fmt.Printf("   Reference ID %s: ❌ Failed - %v\n", recordResult.ReferenceID, recordResult.Errors)
			} else {
				fmt.Printf("   Reference ID %s: ✅ Success - ID: %s\n", recordResult.ReferenceID, recordResult.ID)
			}
		}
	}

	return nil
}

// isChildRelationship checks if a value represents a child relationship
func isChildRelationship(v interface{}) bool {
	if childMap, ok := v.(map[string]interface{}); ok {
		if _, hasRecords := childMap["records"]; hasRecords {
			return true
		}
	}
	return false
}
