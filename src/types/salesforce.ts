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

export interface QuerySObjectResponse {
  success: boolean;
  records: any[];
  totalSize: number;
  done: boolean;
  errors: string[];
}

export interface DescribeSObjectResponse {
  success: boolean;
  name: string;
  label: string;
  keyPrefix: string;
  fields: SObjectField[];
  errors: string[];
}

export interface SObjectField {
  name: string;
  label: string;
  type: string;
  nillable: boolean;
  unique: boolean;
  required: boolean;
}

export interface ListSObjectsResponse {
  success: boolean;
  sobjects: SObjectType[];
  errors: string[];
}

export interface SObjectType {
  name: string;
  label: string;
  queryable: boolean;
  createable: boolean;
  updateable: boolean;
  deletable: boolean;
}
