#!/usr/bin/env node

import { Command } from 'commander';
import { SalesforceService } from './services/salesforceService';
import { loadSalesforceConfig, validateConfig } from './utils/config';
import { CaseRecord } from './types/salesforce';

const program = new Command();

program
  .name('salesforce-connector')
  .description('TypeScript-based Salesforce connector using JSForce')
  .version('1.0.0');

program
  .command('create-case')
  .description('Create a new Case record in Salesforce')
  .requiredOption('-s, --subject <subject>', 'Case subject')
  .option('-d, --description <description>', 'Case description')
  .option('--status <status>', 'Case status', 'New')
  .option('--priority <priority>', 'Case priority', 'Medium')
  .option('--origin <origin>', 'Case origin', 'Web')
  .option('--type <type>', 'Case type')
  .option('--account-id <accountId>', 'Related Account ID')
  .option('--contact-id <contactId>', 'Related Contact ID')
  .option('--owner-id <ownerId>', 'Case owner ID')
  .action(async (options) => {
    try {
      console.log('🚀 Starting Salesforce Case creation...\n');

      const config = loadSalesforceConfig();
      validateConfig(config);

      const salesforceService = new SalesforceService(config);
      await salesforceService.authenticate();

      const caseData: CaseRecord = {
        Subject: options.subject,
        Status: options.status,
        Priority: options.priority,
        Origin: options.origin,
        ...(options.description && { Description: options.description }),
        ...(options.type && { Type: options.type }),
        ...(options.accountId && { AccountId: options.accountId }),
        ...(options.contactId && { ContactId: options.contactId }),
        ...(options.ownerId && { OwnerId: options.ownerId })
      };

      console.log('📝 Case data to create:');
      console.log(JSON.stringify(caseData, null, 2));
      console.log('');

      const result = await salesforceService.createCase(caseData);

      if (result.success) {
        console.log(`🎉 Case created successfully!`);
        console.log(`🆔 Case ID: ${result.id}`);
      } else {
        console.error('❌ Failed to create case:');
        result.errors.forEach(error => console.error(`   - ${error}`));
        process.exit(1);
      }

      await salesforceService.logout();

    } catch (error) {
      console.error('💥 Error:', error);
      process.exit(1);
    }
  });

program
  .command('test-connection')
  .description('Test Salesforce connection without creating any records')
  .action(async () => {
    try {
      console.log('🔍 Testing Salesforce connection...\n');

      const config = loadSalesforceConfig();
      validateConfig(config);

      const salesforceService = new SalesforceService(config);
      await salesforceService.authenticate();

      const connectionInfo = salesforceService.getConnectionInfo();
      if (connectionInfo) {
        console.log('✅ Connection successful!');
        console.log(`🏢 Instance URL: ${connectionInfo.instanceUrl}`);
        console.log(`👤 User: ${(connectionInfo.userInfo as any)?.username || 'Unknown'}`);
      }

      await salesforceService.logout();

    } catch (error) {
      console.error('❌ Connection test failed:', error);
      process.exit(1);
    }
  });

// If this file is run directly, parse command line arguments
if (require.main === module) {
  program.parse();
}

// Export for use as a library
export { SalesforceService } from './services/salesforceService';
export { loadSalesforceConfig, validateConfig } from './utils/config';
export * from './types/salesforce';
