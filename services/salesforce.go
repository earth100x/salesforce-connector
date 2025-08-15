package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"salesforce-connector/types"
)

// SalesforceService handles Salesforce API interactions
type SalesforceService struct {
	config     *types.SalesforceConfig
	httpClient *http.Client
	instanceURL string
	accessToken string
}

// NewSalesforceService creates a new Salesforce service instance
func NewSalesforceService(config *types.SalesforceConfig) *SalesforceService {
	return &SalesforceService{
		config:     config,
		httpClient: &http.Client{},
	}
}

// Authenticate authenticates with Salesforce using the configured authentication method
func (s *SalesforceService) Authenticate() error {
	switch s.config.AuthMethod {
	case "oauth":
		return s.authenticateWithOAuth()
	case "session":
		return s.authenticateWithSession()
	case "jwt":
		return s.authenticateWithJWT()
	case "password":
		return s.authenticateWithPassword()
	default:
		return fmt.Errorf("unsupported authentication method: %s", s.config.AuthMethod)
	}
}

// authenticateWithOAuth authenticates using an OAuth access token
func (s *SalesforceService) authenticateWithOAuth() error {
	s.accessToken = s.config.AccessToken
	
	// Use the SALESFORCE_LOGIN_URL directly as the instance URL
	// This should be the actual Salesforce instance URL (e.g., https://na1.salesforce.com)
	s.instanceURL = s.config.LoginURL
	
	fmt.Println("✅ Successfully authenticated with Salesforce")
	fmt.Printf("🔐 Method: %s\n", s.config.AuthMethod)
	fmt.Printf("🏢 Instance: %s\n", s.instanceURL)
	
	return nil
}

// authenticateWithSession authenticates using a session ID
func (s *SalesforceService) authenticateWithSession() error {
	// For session authentication, we need the instance URL
	// This would typically come from the session context
	s.accessToken = s.config.SessionID
	
	if strings.Contains(s.config.LoginURL, "test.salesforce.com") {
		s.instanceURL = "https://test.salesforce.com"
	} else {
		s.instanceURL = "https://login.salesforce.com"
	}
	
	fmt.Println("✅ Successfully authenticated with Salesforce")
	fmt.Printf("🔐 Method: %s\n", s.config.AuthMethod)
	fmt.Printf("🏢 Instance: %s\n", s.instanceURL)
	
	return nil
}

// authenticateWithJWT authenticates using JWT Bearer token
func (s *SalesforceService) authenticateWithJWT() error {
	// JWT authentication requires getting an access token first
	// This is a simplified implementation
	authURL := fmt.Sprintf("%s/services/oauth2/token", s.config.LoginURL)
	
	data := url.Values{}
	data.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	data.Set("assertion", s.config.PrivateKey)
	data.Set("client_id", s.config.ClientID)
	
	resp, err := s.httpClient.PostForm(authURL, data)
	if err != nil {
		return fmt.Errorf("failed to authenticate with JWT: %v", err)
	}
	defer resp.Body.Close()
	
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		InstanceURL string `json:"instance_url"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("failed to decode JWT response: %v", err)
	}
	
	s.accessToken = tokenResp.AccessToken
	s.instanceURL = tokenResp.InstanceURL
	
	fmt.Println("✅ Successfully authenticated with Salesforce")
	fmt.Printf("🔐 Method: %s\n", s.config.AuthMethod)
	fmt.Printf("🏢 Instance: %s\n", s.instanceURL)
	
	return nil
}

// authenticateWithPassword authenticates using username/password
func (s *SalesforceService) authenticateWithPassword() error {
	// Password authentication requires getting an access token first
	authURL := fmt.Sprintf("%s/services/oauth2/token", s.config.LoginURL)
	
	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("username", s.config.Username)
	data.Set("password", s.config.Password+s.config.SecurityToken)
	data.Set("client_id", "3MVG9A2kN3mk17b8Cjqj8h8h")
	data.Set("client_secret", "")
	
	resp, err := s.httpClient.PostForm(authURL, data)
	if err != nil {
		return fmt.Errorf("failed to authenticate with password: %v", err)
	}
	defer resp.Body.Close()
	
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		InstanceURL string `json:"instance_url"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("failed to decode password response: %v", err)
	}
	
	s.accessToken = tokenResp.AccessToken
	s.instanceURL = tokenResp.InstanceURL
	
	fmt.Println("✅ Successfully authenticated with Salesforce")
	fmt.Printf("🔐 Method: %s\n", s.config.AuthMethod)
	fmt.Printf("🏢 Instance: %s\n", s.instanceURL)
	fmt.Printf("👤 User: %s\n", s.config.Username)
	
	return nil
}

// CreateCase creates a new Case record in Salesforce
func (s *SalesforceService) CreateCase(caseData *types.CaseRecord) (*types.CreateCaseResponse, error) {
	if s.accessToken == "" {
		return nil, fmt.Errorf("not authenticated. Call Authenticate() first")
	}
	
	// Convert case data to Salesforce format
	salesforceData := map[string]interface{}{
		"Subject":  caseData.Subject,
		"Status":   caseData.Status,
		"Priority": caseData.Priority,
		"Origin":   caseData.Origin,
	}
	
	if caseData.Description != "" {
		salesforceData["Description"] = caseData.Description
	}
	if caseData.Type != "" {
		salesforceData["Type"] = caseData.Type
	}
	if caseData.AccountID != "" {
		salesforceData["AccountId"] = caseData.AccountID
	}
	if caseData.ContactID != "" {
		salesforceData["ContactId"] = caseData.ContactID
	}
	if caseData.OwnerID != "" {
		salesforceData["OwnerId"] = caseData.OwnerID
	}
	
	// Make API call to create case
	apiURL := fmt.Sprintf("%s/services/data/v58.0/sobjects/Case", s.instanceURL)
	
	jsonData, err := json.Marshal(salesforceData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal case data: %v", err)
	}
	
	req, err := http.NewRequest("POST", apiURL, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	
	req.Header.Set("Authorization", "Bearer "+s.accessToken)
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create case: %v", err)
	}
	defer resp.Body.Close()
	
	// Check response status
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Salesforce API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	// Read the response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}
	
	// Salesforce can return either an array or a single object for create operations
	// Try to parse as an array first, then as a single object if that fails
	var results []struct {
		ID      string   `json:"id"`
		Success bool     `json:"success"`
		Errors  []string `json:"errors"`
	}
	
	var singleResult struct {
		ID      string   `json:"id"`
		Success bool     `json:"success"`
		Errors  []string `json:"errors"`
	}
	
	// Try to parse as an array first
	if err := json.Unmarshal(bodyBytes, &results); err == nil && len(results) > 0 {
		// Successfully parsed as array
		result := results[0]
		
		if result.Success {
			fmt.Printf("✅ Case created successfully with ID: %s\n", result.ID)
			return &types.CreateCaseResponse{
				ID:      result.ID,
				Success: true,
				Errors:  []string{},
			}, nil
		} else {
			fmt.Printf("❌ Failed to create case: %v\n", result.Errors)
			return &types.CreateCaseResponse{
				ID:      "",
				Success: false,
				Errors:  result.Errors,
			}, nil
		}
	}
	
	// If array parsing failed, try to parse as a single object
	if err := json.Unmarshal(bodyBytes, &singleResult); err != nil {
		return nil, fmt.Errorf("failed to decode response (neither array nor object): %v", err)
	}
	
	// Use the single result
	if singleResult.Success {
		fmt.Printf("✅ Case created successfully with ID: %s\n", singleResult.ID)
		return &types.CreateCaseResponse{
			ID:      singleResult.ID,
			Success: true,
			Errors:  []string{},
		}, nil
	} else {
		fmt.Printf("❌ Failed to create case: %v\n", singleResult.Errors)
		return &types.CreateCaseResponse{
			ID:      "",
			Success: false,
			Errors:  singleResult.Errors,
		}, nil
	}
}

// CreateSObjectCollection creates multiple records using Salesforce sObject Collections API
func (s *SalesforceService) CreateSObjectCollection(request *types.SObjectCollectionRequest) (*types.SObjectCollectionResponse, error) {
	if s.accessToken == "" {
		return nil, fmt.Errorf("not authenticated. Call Authenticate() first")
	}
	
	// Convert the request to the format expected by Salesforce
	// Salesforce expects the records to have both attributes and the actual fields
	var salesforceRecords []map[string]interface{}
	
	for _, record := range request.Records {
		salesforceRecord := make(map[string]interface{})
		
		// Add attributes
		salesforceRecord["attributes"] = record.Attributes
		
		// Add all other fields from the record
		for fieldName, fieldValue := range record.Fields {
			salesforceRecord[fieldName] = fieldValue
		}
		
		salesforceRecords = append(salesforceRecords, salesforceRecord)
	}
	
	// Prepare the request payload
	payload := map[string]interface{}{
		"allOrNone": request.AllOrNone,
		"records":   salesforceRecords,
	}
	
	// Make API call to create multiple records
	apiURL := fmt.Sprintf("%s/services/data/v58.0/composite/sobjects", s.instanceURL)
	
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal collection data: %v", err)
	}
	
	req, err := http.NewRequest("POST", apiURL, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	
	req.Header.Set("Authorization", "Bearer "+s.accessToken)
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create records: %v", err)
	}
	defer resp.Body.Close()
	
	// Check response status
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Salesforce API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	// Read the response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}
	
	// Parse the response - Salesforce returns an array directly
	var response []struct {
		ID      string   `json:"id"`
		Success bool     `json:"success"`
		Errors  []string `json:"errors"`
	}
	
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}
	
	// Convert to our response type
	var results []types.SObjectCollectionResult
	var allErrors []string
	
	for _, result := range response {
		results = append(results, types.SObjectCollectionResult{
			ID:      result.ID,
			Success: result.Success,
			Errors:  result.Errors,
		})
		
		if !result.Success && len(result.Errors) > 0 {
			allErrors = append(allErrors, result.Errors...)
		}
	}
	
	// Determine overall success
	overallSuccess := true
	for _, result := range results {
		if !result.Success {
			overallSuccess = false
			break
		}
	}
	
	// Count successful and failed records
	successCount := 0
	failureCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
		} else {
			failureCount++
		}
	}
	
	fmt.Printf("📊 Collection creation completed:\n")
	fmt.Printf("   ✅ Successful: %d records\n", successCount)
	fmt.Printf("   ❌ Failed: %d records\n", failureCount)
	
	return &types.SObjectCollectionResponse{
		Success: overallSuccess,
		Results: results,
		Errors:  allErrors,
	}, nil
}

// CreateSObjectTree creates parent-child records using Salesforce sObject Tree API
func (s *SalesforceService) CreateSObjectTree(request *types.SObjectTreeRequest) (*types.SObjectTreeResponse, error) {
	if s.accessToken == "" {
		return nil, fmt.Errorf("not authenticated. Call Authenticate() first")
	}
	
	// Convert the request to the format expected by Salesforce
	// Salesforce expects the records to maintain their nested structure
	var salesforceRecords []map[string]interface{}
	
	for _, record := range request.Records {
		// Start with the raw data to preserve the exact structure
		salesforceRecord := make(map[string]interface{})
		
		// Copy all data from RawData to preserve the exact structure
		for k, v := range record.RawData {
			salesforceRecord[k] = v
		}
		
		salesforceRecords = append(salesforceRecords, salesforceRecord)
	}
	
	// Prepare the request payload
	payload := map[string]interface{}{
		"records": salesforceRecords,
	}
	
	// Make API call to create the tree of records
	// The correct endpoint is /composite/tree/sObjectName where sObjectName is the parent object type
	// We'll use the first record's type as the parent object type
	parentObjectType := "Account" // Default fallback
	if len(request.Records) > 0 {
		if recordType, ok := request.Records[0].Attributes["type"]; ok {
			parentObjectType = recordType
		}
	}
	apiURL := fmt.Sprintf("%s/services/data/v58.0/composite/tree/%s", s.instanceURL, parentObjectType)
	
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal tree data: %v", err)
	}
	
	req, err := http.NewRequest("POST", apiURL, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	
	req.Header.Set("Authorization", "Bearer "+s.accessToken)
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create tree: %v", err)
	}
	defer resp.Body.Close()
	
	// Check response status
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Salesforce API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	// Read the response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}
	
	// Parse the response - Salesforce can return either an array or an object with results
	var responseArray []struct {
		ReferenceID string   `json:"referenceId"`
		ID          string   `json:"id"`
		Errors      []string `json:"errors"`
	}
	
	var responseObject struct {
		Results []struct {
			ReferenceID string   `json:"referenceId"`
			ID          string   `json:"id"`
			Errors      []string `json:"errors"`
		} `json:"results"`
	}
	
	// Try to parse as an array first
	var response []struct {
		ReferenceID string   `json:"referenceId"`
		ID          string   `json:"id"`
		Errors      []string `json:"errors"`
	}
	
	if err := json.Unmarshal(bodyBytes, &responseArray); err == nil && len(responseArray) > 0 {
		// Successfully parsed as array
		response = responseArray
	} else if err := json.Unmarshal(bodyBytes, &responseObject); err == nil && len(responseObject.Results) > 0 {
		// Successfully parsed as object with results
		response = responseObject.Results
	} else {
		return nil, fmt.Errorf("failed to decode response (neither array nor object with results): %v", err)
	}
	
	// Convert to our response type
	var results []types.SObjectTreeResult
	var allErrors []string
	
	for _, result := range response {
		results = append(results, types.SObjectTreeResult{
			ReferenceID: result.ReferenceID,
			ID:          result.ID,
			Errors:      result.Errors,
		})
		
		if len(result.Errors) > 0 {
			allErrors = append(allErrors, result.Errors...)
		}
	}
	
	// Determine overall success
	overallSuccess := true
	for _, result := range results {
		if len(result.Errors) > 0 {
			overallSuccess = false
			break
		}
	}
	
	// Count successful and failed records
	successCount := 0
	failureCount := 0
	for _, result := range results {
		if len(result.Errors) == 0 {
			successCount++
		} else {
			failureCount++
		}
	}
	
	fmt.Printf("🌳 Tree creation completed:\n")
	fmt.Printf("   ✅ Successful: %d records\n", successCount)
	fmt.Printf("   ❌ Failed: %d records\n", failureCount)
	
	return &types.SObjectTreeResponse{
		Success: overallSuccess,
		Results: results,
		Errors:  allErrors,
	}, nil
}

// GetConnectionInfo returns information about the current connection
func (s *SalesforceService) GetConnectionInfo() *types.ConnectionInfo {
	if s.accessToken == "" {
		return nil
	}
	
	return &types.ConnectionInfo{
		InstanceURL: s.instanceURL,
		AccessToken: s.accessToken,
		UserInfo:    nil, // Could be populated with user info from identity endpoint
	}
}

// QuerySObject executes a SOQL query
func (s *SalesforceService) QuerySObject(soqlQuery string) (*types.QuerySObjectResponse, error) {
	if s.accessToken == "" {
		return nil, fmt.Errorf("not authenticated. Call Authenticate() first")
	}
	
	apiURL := fmt.Sprintf("%s/services/data/v58.0/query?q=%s", s.instanceURL, url.QueryEscape(soqlQuery))
	
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	
	req.Header.Set("Authorization", "Bearer "+s.accessToken)
	
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query failed: %v", err)
	}
	defer resp.Body.Close()
	
	var result struct {
		TotalSize int         `json:"totalSize"`
		Done      bool        `json:"done"`
		Records   []any       `json:"records"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode query response: %v", err)
	}
	
	fmt.Printf("✅ Query executed successfully. Found %d records.\n", result.TotalSize)
	
	return &types.QuerySObjectResponse{
		Success:   true,
		Records:   result.Records,
		TotalSize: result.TotalSize,
		Done:      result.Done,
		Errors:    []string{},
	}, nil
}

// Logout logs out from Salesforce
func (s *SalesforceService) Logout() error {
	if s.accessToken == "" {
		return nil
	}
	
	// Revoke the access token
	revokeURL := fmt.Sprintf("%s/services/oauth2/revoke", s.config.LoginURL)
	
	data := url.Values{}
	data.Set("token", s.accessToken)
	
	resp, err := s.httpClient.PostForm(revokeURL, data)
	if err != nil {
		return fmt.Errorf("failed to logout: %v", err)
	}
	defer resp.Body.Close()
	
	s.accessToken = ""
	s.instanceURL = ""
	
	fmt.Println("👋 Logged out from Salesforce")
	return nil
}
