#!/usr/bin/env node

import { Command } from 'commander';

const program = new Command();

program
  .name('oauth-helper')
  .description('Helper script for Salesforce OAuth 2.0 authentication')
  .version('1.0.0');

program
  .command('setup-guide')
  .description('Show step-by-step OAuth setup guide')
  .action(() => {
    console.log('🚀 Salesforce OAuth 2.0 Setup Guide');
    console.log('=====================================\n');
    
    console.log('📋 Step 1: Create Connected App in Salesforce');
    console.log('   • Go to Setup → App Manager → New Connected App');
    console.log('   • Enable OAuth Settings');
    console.log('   • Add Callback URL: http://localhost:3000/oauth/callback');
    console.log('   • Select OAuth Scope: "Access and manage your data (api)"');
    console.log('   • Save and note your Client ID and Client Secret\n');
    
    console.log('📋 Step 2: Get Access Token (Choose one method)');
    console.log('\n   Method A: Using Salesforce CLI (Recommended)');
    console.log('   • Install: npm install -g @salesforce/cli');
    console.log('   • Login: sf org login web');
    console.log('   • Get token: sf org display --target-org your-org-alias');
    console.log('   • Copy the "Access Token" value\n');
    
    console.log('   Method B: Using Postman');
    console.log('   • Create new request → Authorization → OAuth 2.0');
    console.log('   • Configure with your Connected App details');
    console.log('   • Get New Access Token → Copy the token\n');
    
    console.log('   Method C: From Browser Console');
    console.log('   • Open Salesforce in browser → F12 → Console');
    console.log('   • Run: console.log("Access Token:", sessionId)');
    console.log('   • Copy the displayed token\n');
    
    console.log('📋 Step 3: Configure Your Environment');
    console.log('   • Copy env.example to .env');
    console.log('   • Set SALESFORCE_ACCESS_TOKEN=your_token_here');
    console.log('   • Set SALESFORCE_LOGIN_URL=https://login.salesforce.com');
    console.log('   • For sandbox: use https://test.salesforce.com\n');
    
    console.log('📋 Step 4: Test Your Setup');
    console.log('   • Test connection: pnpm run test-connection');
    console.log('   • Create a case: pnpm run create-case -- -s "Test Case" -d "Testing OAuth"');
    
    console.log('\n🔒 Security Notes:');
    console.log('   • Never commit access tokens to version control');
    console.log('   • Tokens expire after 2 hours (refresh token needed for longer sessions)');
    console.log('   • Use environment variables for all sensitive data');
    console.log('   • Consider using JWT Bearer tokens for server-to-server authentication');
    
    console.log('\n📚 Additional Resources:');
    console.log('   • Salesforce OAuth 2.0 Guide: https://help.salesforce.com/s/articleView?id=sf.remoteaccess_oidc_flows.htm');
    console.log('   • JSForce Documentation: https://jsforce.github.io/');
    console.log('   • Connected App Setup: https://help.salesforce.com/s/articleView?id=connected_app_create.htm');
  });

program
  .command('quick-start')
  .description('Quick start guide for getting an access token')
  .action(() => {
    console.log('⚡ Quick Start: Get Salesforce Access Token');
    console.log('==========================================\n');
    
    console.log('🚀 Fastest Method (Salesforce CLI):');
    console.log('1. Install Salesforce CLI: npm install -g @salesforce/cli');
    console.log('2. Login to your org: sf org login web');
    console.log('3. Get your access token: sf org display');
    console.log('4. Copy the "Access Token" value to your .env file\n');
    
    console.log('🔑 Alternative (Browser Console):');
    console.log('1. Open Salesforce in your browser');
    console.log('2. Press F12 → Console tab');
    console.log('3. Type: console.log("Token:", sessionId)');
    console.log('4. Copy the displayed token\n');
    
    console.log('📝 Next Steps:');
    console.log('• Add SALESFORCE_ACCESS_TOKEN=your_token to .env');
    console.log('• Run: pnpm run test-connection');
    console.log('• Start creating cases: pnpm run create-case -- -s "Hello World"');
  });

// Parse command line arguments
program.parse();
