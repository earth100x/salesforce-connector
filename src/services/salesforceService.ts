import { Connection, SObject } from 'jsforce';
import { SalesforceConfig, CaseRecord, CreateCaseResponse } from '../types/salesforce';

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
        loginUrl: this.config.loginUrl
      });

      switch (this.config.authMethod) {
        case 'password':
          if (!this.config.username || !this.config.password) {
            throw new Error('Username and password are required for password authentication');
          }
          await this.connection.login(
            this.config.username,
            this.config.password + (this.config.securityToken || '')
          );
          break;

        case 'oauth':
          if (!this.config.accessToken) {
            throw new Error('Access token is required for OAuth authentication');
          }
          this.connection.accessToken = this.config.accessToken;
          // Test the connection by getting user info
          await this.connection.identity();
          break;

        case 'jwt':
          if (!this.config.clientId || !this.config.privateKey) {
            throw new Error('Client ID and private key are required for JWT authentication');
          }
          // For JWT, we'll use the OAuth2 flow with private key
          // Note: This requires a connected app with JWT enabled
          // Since loginJwt doesn't exist in JSForce v3, we'll use OAuth2 flow
          throw new Error('JWT authentication is not yet implemented in this version. Please use OAuth or password authentication.');
          break;

        case 'session':
          if (!this.config.sessionId) {
            throw new Error('Session ID is required for session authentication');
          }
          this.connection.accessToken = this.config.sessionId;
          // Test the connection by getting user info
          await this.connection.identity();
          break;

        default:
          throw new Error(`Unsupported authentication method: ${this.config.authMethod}`);
      }

      console.log('✅ Successfully authenticated with Salesforce');
      console.log(`🔐 Method: ${this.config.authMethod}`);
      console.log(`🏢 Instance: ${this.connection.instanceUrl}`);
      
      // Get user info if available
      try {
        const userInfo = await this.connection.identity();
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
