package types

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

// ConnectionInfo holds information about the Salesforce connection
type ConnectionInfo struct {
	InstanceURL string      `json:"instanceUrl"`
	AccessToken string      `json:"accessToken"`
	UserInfo    interface{} `json:"userInfo"`
}
