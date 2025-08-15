package types

import "encoding/json"

// SalesforceConfig holds the configuration for Salesforce connection
type SalesforceConfig struct {
	LoginURL string `json:"loginUrl"`
	
	// Username/password authentication
	Username      string `json:"username,omitempty"`
	Password      string `json:"password,omitempty"`
	SecurityToken string `json:"securityToken,omitempty"`
	
	// OAuth 2.0 authentication
	AccessToken string `json:"accessToken,omitempty"`
	
	// JWT Bearer authentication
	ClientID     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	PrivateKey   string `json:"privateKey,omitempty"`
	
	// Session ID authentication
	SessionID string `json:"sessionId,omitempty"`
	
	// Authentication method to use
	AuthMethod string `json:"authMethod"`
}

// CaseRecord represents a Salesforce Case record
type CaseRecord struct {
	Subject     string `json:"Subject"`
	Description string `json:"Description,omitempty"`
	Status      string `json:"Status"`
	Priority    string `json:"Priority"`
	Origin      string `json:"Origin"`
	Type        string `json:"Type,omitempty"`
	AccountID   string `json:"AccountId,omitempty"`
	ContactID   string `json:"ContactId,omitempty"`
	OwnerID     string `json:"OwnerId,omitempty"`
}

// CreateCaseRequest represents a request to create a case
type CreateCaseRequest struct {
	Case CaseRecord `json:"case"`
}

// CreateCaseResponse represents the response from creating a case
type CreateCaseResponse struct {
	ID      string   `json:"id"`
	Success bool     `json:"success"`
	Errors  []string `json:"errors"`
}

// SalesforceError represents a Salesforce API error
type SalesforceError struct {
	Message   string   `json:"message"`
	ErrorCode string   `json:"errorCode"`
	Fields    []string `json:"fields,omitempty"`
}

// QuerySObjectResponse represents the response from a SOQL query
type QuerySObjectResponse struct {
	Success   bool        `json:"success"`
	Records   []any       `json:"records"`
	TotalSize int         `json:"totalSize"`
	Done      bool        `json:"done"`
	Errors    []string    `json:"errors"`
}

// DescribeSObjectResponse represents the response from describing an SObject
type DescribeSObjectResponse struct {
	Success    string        `json:"success"`
	Name       string        `json:"name"`
	Label      string        `json:"label"`
	KeyPrefix  string        `json:"keyPrefix"`
	Fields     []SObjectField `json:"fields"`
	Errors     []string      `json:"errors"`
}

// SObjectField represents a field in an SObject
type SObjectField struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Nillable bool   `json:"nillable"`
	Unique   bool   `json:"unique"`
	Required bool   `json:"required"`
}

// ListSObjectsResponse represents the response from listing SObject types
type ListSObjectsResponse struct {
	Success  bool           `json:"success"`
	SObjects []SObjectType  `json:"sobjects"`
	Errors   []string       `json:"errors"`
}

// SObjectType represents an SObject type
type SObjectType struct {
	Name       string `json:"name"`
	Label      string `json:"label"`
	Queryable  bool   `json:"queryable"`
	Createable bool   `json:"createable"`
	Updateable bool   `json:"updateable"`
	Deletable  bool   `json:"deletable"`
}

// ConnectionInfo holds information about the current connection
type ConnectionInfo struct {
	InstanceURL string      `json:"instanceUrl"`
	AccessToken string      `json:"accessToken"`
	UserInfo    interface{} `json:"userInfo"`
}

// SObjectCollectionRequest represents a request to create multiple records using sObject Collections
type SObjectCollectionRequest struct {
	AllOrNone bool                    `json:"allOrNone"`
	Records   []SObjectCollectionRecord `json:"records"`
}

// SObjectCollectionRecord represents a single record in the collection
type SObjectCollectionRecord struct {
	Attributes map[string]string                 `json:"attributes"`
	Fields     map[string]interface{}           `json:"-"`
	// Use a custom unmarshaler to handle mixed JSON structure
	RawData    map[string]interface{}           `json:"-"`
}

// UnmarshalJSON custom unmarshaler to handle mixed JSON structure
func (r *SObjectCollectionRecord) UnmarshalJSON(data []byte) error {
	// First, unmarshal into a generic map
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	
	r.RawData = raw
	
	// Extract attributes
	if attrs, ok := raw["attributes"].(map[string]interface{}); ok {
		r.Attributes = make(map[string]string)
		for k, v := range attrs {
			if str, ok := v.(string); ok {
				r.Attributes[k] = str
			}
		}
	}
	
	// Extract all other fields (excluding attributes)
	r.Fields = make(map[string]interface{})
	for k, v := range raw {
		if k != "attributes" {
			r.Fields[k] = v
		}
	}
	
	return nil
}

// UnmarshalJSON custom unmarshaler for SObjectTreeRecord to handle nested relationships
func (r *SObjectTreeRecord) UnmarshalJSON(data []byte) error {
	// First, unmarshal into a generic map
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	
	r.RawData = raw
	
	// Extract attributes
	if attrs, ok := raw["attributes"].(map[string]interface{}); ok {
		r.Attributes = make(map[string]string)
		for k, v := range attrs {
			if str, ok := v.(string); ok {
				r.Attributes[k] = str
			}
		}
	}
	
	// Extract all other fields (excluding attributes and child relationships)
	r.Fields = make(map[string]interface{})
	for k, v := range raw {
		if k != "attributes" {
			// Check if this is a child relationship (ends with "s" and contains "records")
			if isChildRelationship(v) {
				// This is a child relationship, keep it in RawData for processing
				continue
			}
			r.Fields[k] = v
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

// SObjectCollectionResponse represents the response from creating multiple records
type SObjectCollectionResponse struct {
	Success bool                           `json:"success"`
	Results []SObjectCollectionResult     `json:"results"`
	Errors  []string                      `json:"errors"`
}

// SObjectCollectionResult represents the result for a single record creation
type SObjectCollectionResult struct {
	ID      string   `json:"id"`
	Success bool     `json:"success"`
	Errors  []string `json:"errors"`
}

// SObjectTreeRequest represents a request to create parent-child records using sObject Tree API
type SObjectTreeRequest struct {
	Records []SObjectTreeRecord `json:"records"`
}

// SObjectTreeRecord represents a record in the tree with potential child relationships
type SObjectTreeRecord struct {
	Attributes map[string]string                 `json:"attributes"`
	Fields     map[string]interface{}           `json:"-"`
	RawData    map[string]interface{}           `json:"-"`
	// Child relationships are stored in the raw data and processed during unmarshaling
}

// SObjectTreeResponse represents the response from creating the tree of records
type SObjectTreeResponse struct {
	Success bool                    `json:"success"`
	Results []SObjectTreeResult    `json:"results"`
	Errors  []string               `json:"errors"`
}

// SObjectTreeResult represents the result for a single record in the tree
type SObjectTreeResult struct {
	ReferenceID string   `json:"referenceId"`
	ID          string   `json:"id"`
	Errors      []string `json:"errors"`
}
