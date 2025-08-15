import { Connection, SObject } from 'jsforce';
import { 
  SalesforceConfig, 
  CaseRecord, 
  CreateCaseResponse,
  QuerySObjectResponse,
  DescribeSObjectResponse,
  ListSObjectsResponse
} from '../types/salesforce';

export class SalesforceService {
  private connection: Connection | null = null;
  private config: SalesforceConfig;

  constructor(config: SalesforceConfig) {
    this.config = config;
  }

  /**
   * Authenticate with Salesforce using the configured authentication method
   */
  async authenticate(): Promise<void> {
    try {
      this.connection = new Connection({
        instanceUrl: this.config.loginUrl,
        accessToken: this.config.accessToken
      });
      
      // Get user info if available
      try {
        const userInfo = await this.connection.identity();
        console.log('✅ Successfully authenticated with Salesforce');
        console.log(`🔐 Method: ${this.config.authMethod}`);
        console.log(`🏢 Instance: ${this.connection.instanceUrl}`);
        console.log(`👤 User: ${userInfo.username || 'Unknown'}`);
      } catch (e) {
        console.log(`👤 User: ${this.config.username || 'Unknown'}`);
      }
    } catch (error) {
      console.error('❌ Authentication failed:', error);
      throw new Error(`Failed to authenticate with Salesforce: ${error}`);
    }
  }

  /**
   * Create a new Case record in Salesforce
   */
  async createCase(caseData: CaseRecord): Promise<CreateCaseResponse> {
    if (!this.connection) {
      throw new Error('Not authenticated. Call authenticate() first.');
    }

    try {
      const result = await this.connection.sobject('Case').create(caseData);
      
      if (result.success) {
        console.log(`✅ Case created successfully with ID: ${result.id}`);
        return {
          id: result.id,
          success: true,
          errors: []
        };
      } else {
        console.error('❌ Failed to create case:', result.errors);
        return {
          id: '',
          success: false,
          errors: result.errors ? result.errors.map(e => e.message || String(e)) : ['Unknown error occurred']
        };
      }
    } catch (error) {
      console.error('❌ Error creating case:', error);
      throw new Error(`Failed to create case: ${error}`);
    }
  }

  /**
   * Get connection info
   */
  getConnectionInfo() {
    if (!this.connection) {
      return null;
    }

    return {
      instanceUrl: this.connection.instanceUrl,
      accessToken: this.connection.accessToken,
      userInfo: this.connection.userInfo
    };
  }

  /**
   * Query SObject records using SOQL
   */
  async querySObject(soqlQuery: string): Promise<QuerySObjectResponse> {
    if (!this.connection) {
      throw new Error('Not authenticated. Call authenticate() first.');
    }

    try {
      const result = await this.connection.query(soqlQuery);
      
      console.log(`✅ Query executed successfully. Found ${result.totalSize} records.`);
      
      return {
        success: true,
        records: result.records,
        totalSize: result.totalSize,
        done: result.done,
        errors: []
      };
    } catch (error) {
      console.error('❌ Query failed:', error);
      return {
        success: false,
        records: [],
        totalSize: 0,
        done: true,
        errors: [error instanceof Error ? error.message : String(error)]
      };
    }
  }

  /**
   * Describe SObject fields and metadata
   */
  async describeSObject(sobjectType: string): Promise<DescribeSObjectResponse> {
    if (!this.connection) {
      throw new Error('Not authenticated. Call authenticate() first.');
    }

    try {
      const result = await this.connection.sobject(sobjectType).describe();
      
      console.log(`✅ SObject description retrieved for ${sobjectType}`);
      
      return {
        success: true,
        name: result.name || '',
        label: result.label || '',
        keyPrefix: result.keyPrefix || '',
        fields: result.fields.map(field => ({
          name: field.name || '',
          label: field.label || '',
          type: field.type || '',
          nillable: field.nillable || false,
          unique: field.unique || false,
          required: !(field.nillable || false)
        })),
        errors: []
      };
    } catch (error) {
      console.error('❌ Failed to describe SObject:', error);
      return {
        success: false,
        name: '',
        label: '',
        keyPrefix: '',
        fields: [],
        errors: [error instanceof Error ? error.message : String(error)]
      };
    }
  }

  /**
   * List all available SObject types
   */
  async listSObjects(): Promise<ListSObjectsResponse> {
    if (!this.connection) {
      throw new Error('Not authenticated. Call authenticate() first.');
    }

    try {
      const result = await this.connection.describeGlobal();
      
      console.log(`✅ Retrieved ${result.sobjects.length} SObject types`);
      
      return {
        success: true,
        sobjects: result.sobjects.map(sobject => ({
          name: sobject.name,
          label: sobject.label,
          queryable: sobject.queryable,
          createable: sobject.createable,
          updateable: sobject.updateable,
          deletable: sobject.deletable
        })),
        errors: []
      };
    } catch (error) {
      console.error('❌ Failed to list SObjects:', error);
      return {
        success: false,
        sobjects: [],
        errors: [error instanceof Error ? error.message : String(error)]
      };
    }
  }

  /**
   * Logout from Salesforce
   */
  async logout(): Promise<void> {
    if (this.connection) {
      await this.connection.logout();
      this.connection = null;
      console.log('👋 Logged out from Salesforce');
    }
  }
}
