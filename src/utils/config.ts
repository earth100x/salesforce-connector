import * as dotenv from 'dotenv';
import { SalesforceConfig } from '../types/salesforce';

// Load environment variables
dotenv.config();

/**
 * Load and validate Salesforce configuration from environment variables
 */
export function loadSalesforceConfig(): SalesforceConfig {
  const loginUrl = process.env.SALESFORCE_LOGIN_URL;
  if (!loginUrl) {
    throw new Error('SALESFORCE_LOGIN_URL is required');
  }

  // Determine authentication method based on available environment variables
  let authMethod: 'password' | 'oauth' | 'jwt' | 'session';
  let config: Partial<SalesforceConfig> = { loginUrl };

  if (process.env.SALESFORCE_ACCESS_TOKEN) {
    authMethod = 'oauth';
    config.accessToken = process.env.SALESFORCE_ACCESS_TOKEN;
  } else if (process.env.SALESFORCE_SESSION_ID) {
    authMethod = 'session';
    config.sessionId = process.env.SALESFORCE_SESSION_ID;
  } else if (process.env.SALESFORCE_CLIENT_ID && process.env.SALESFORCE_PRIVATE_KEY) {
    authMethod = 'jwt';
    config.clientId = process.env.SALESFORCE_CLIENT_ID;
    config.clientSecret = process.env.SALESFORCE_CLIENT_SECRET;
    config.privateKey = process.env.SALESFORCE_PRIVATE_KEY;
    config.username = process.env.SALESFORCE_USERNAME;
  } else if (process.env.SALESFORCE_USERNAME && process.env.SALESFORCE_PASSWORD) {
    authMethod = 'password';
    config.username = process.env.SALESFORCE_USERNAME;
    config.password = process.env.SALESFORCE_PASSWORD;
    config.securityToken = process.env.SALESFORCE_SECURITY_TOKEN;
  } else {
    throw new Error(
      'Missing required authentication credentials. Please provide one of:\n' +
      '- SALESFORCE_ACCESS_TOKEN (for OAuth)\n' +
      '- SALESFORCE_SESSION_ID (for session)\n' +
      '- SALESFORCE_CLIENT_ID + SALESFORCE_PRIVATE_KEY (for JWT)\n' +
      '- SALESFORCE_USERNAME + SALESFORCE_PASSWORD (for password)'
    );
  }

  return { ...config, authMethod } as SalesforceConfig;
}

/**
 * Validate that the configuration is properly formatted
 */
export function validateConfig(config: SalesforceConfig): void {
  if (!config.loginUrl.startsWith('https://')) {
    throw new Error('SALESFORCE_LOGIN_URL must be a valid HTTPS URL');
  }

  // Only validate username/password for password authentication
  if (config.authMethod === 'password') {
    if (!config.username?.includes('@')) {
      throw new Error('SALESFORCE_USERNAME must be a valid email address for password authentication');
    }

    if (!config.password || config.password.length < 1) {
      throw new Error('SALESFORCE_PASSWORD cannot be empty for password authentication');
    }

    if (!config.securityToken || config.securityToken.length < 1) {
      throw new Error('SALESFORCE_SECURITY_TOKEN cannot be empty for password authentication');
    }
  }

  // Validate OAuth authentication
  if (config.authMethod === 'oauth') {
    if (!config.accessToken || config.accessToken.length < 1) {
      throw new Error('SALESFORCE_ACCESS_TOKEN cannot be empty for OAuth authentication');
    }
  }

  // Validate session authentication
  if (config.authMethod === 'session') {
    if (!config.sessionId || config.sessionId.length < 1) {
      throw new Error('SALESFORCE_SESSION_ID cannot be empty for session authentication');
    }
  }
}
