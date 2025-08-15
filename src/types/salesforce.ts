export interface SalesforceConfig {
  loginUrl: string;
  // Username/password authentication
  username?: string;
  password?: string;
  securityToken?: string;
  
  // OAuth 2.0 authentication
  accessToken?: string;
  
  // JWT Bearer authentication
  clientId?: string;
  clientSecret?: string;
  privateKey?: string;
  
  // Session ID authentication
  sessionId?: string;
  
  // Authentication method to use
  authMethod: 'password' | 'oauth' | 'jwt' | 'session';
}

export interface CaseRecord {
  Subject: string;
  Description?: string;
  Status: string;
  Priority: string;
  Origin: string;
  Type?: string;
  AccountId?: string;
  ContactId?: string;
  OwnerId?: string;
}

export interface CreateCaseRequest {
  case: CaseRecord;
}

export interface CreateCaseResponse {
  id: string;
  success: boolean;
  errors: string[];
}

export interface SalesforceError {
  message: string;
  errorCode: string;
  fields?: string[];
}
