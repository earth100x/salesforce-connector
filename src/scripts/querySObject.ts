#!/usr/bin/env node

import { Command } from 'commander';
import { SalesforceService } from '../services/salesforceService';
import { loadSalesforceConfig, validateConfig } from '../utils/config';

const program = new Command();

program
  .name('query-sobject')
  .description('Query SObject records from Salesforce')
  .version('1.0.0');

program
  .command('query')
  .description('Query SObject records using SOQL')
  .requiredOption('-s, --sobject <sobject>', 'SObject type (e.g., Account, Contact, Case, Lead)')
  .option('-q, --query <soql>', 'Custom SOQL query (overrides other options)')
  .option('-f, --fields <fields>', 'Comma-separated list of fields to select', 'Id,Name')
  .option('-w, --where <where>', 'WHERE clause conditions')
  .option('-o, --order <order>', 'ORDER BY clause')
  .option('-l, --limit <limit>', 'Maximum number of records to return', '100')
  .option('-j, --json', 'Output results in JSON format')
  .option('--pretty', 'Pretty print JSON output')
  .action(async (options) => {
    try {
      console.log('🔍 Starting Salesforce SObject query...\n');

      // Load and validate configuration
      const config = loadSalesforceConfig();
      validateConfig(config);

      // Create Salesforce service instance
      const salesforceService = new SalesforceService(config);

      // Authenticate with Salesforce
      await salesforceService.authenticate();

      // Build SOQL query
      let soqlQuery: string;
      
      if (options.query) {
        soqlQuery = options.query;
        console.log('📝 Using custom SOQL query');
      } else {
        soqlQuery = `SELECT ${options.fields} FROM ${options.sobject}`;
        
        if (options.where) {
          soqlQuery += ` WHERE ${options.where}`;
        }
        
        if (options.order) {
          soqlQuery += ` ORDER BY ${options.order}`;
        }
        
        soqlQuery += ` LIMIT ${options.limit}`;
        
        console.log('📝 Generated SOQL query:');
        console.log(soqlQuery);
      }
      
      console.log('');

      // Execute the query
      const result = await salesforceService.querySObject(soqlQuery);

      if (result.success) {
        console.log(`✅ Query executed successfully!`);
        console.log(`📊 Total records: ${result.records.length}`);
        console.log(`📄 Total size: ${result.totalSize}`);
        console.log(`🔄 Done: ${result.done}`);
        console.log('');

        if (result.records.length > 0) {
          if (options.json) {
            const output = options.pretty 
              ? JSON.stringify(result.records, null, 2)
              : JSON.stringify(result.records);
            console.log(output);
          } else {
            console.log('📋 Query Results:');
            console.log('─'.repeat(80));
            
            result.records.forEach((record, index) => {
              console.log(`Record ${index + 1}:`);
              Object.entries(record).forEach(([key, value]) => {
                console.log(`  ${key}: ${value}`);
              });
              console.log('─'.repeat(40));
            });
          }
        } else {
          console.log('ℹ️  No records found matching the query criteria.');
        }
      } else {
        console.error('❌ Query failed:');
        result.errors.forEach(error => console.error(`   - ${error}`));
        process.exit(1);
      }

    } catch (error) {
      console.error('💥 Error:', error);
      process.exit(1);
    }
  });

program
  .command('describe')
  .description('Describe SObject fields and metadata')
  .requiredOption('-s, --sobject <sobject>', 'SObject type to describe')
  .option('-j, --json', 'Output results in JSON format')
  .option('--pretty', 'Pretty print JSON output')
  .action(async (options) => {
    try {
      console.log('📋 Starting SObject description...\n');

      const config = loadSalesforceConfig();
      validateConfig(config);

      const salesforceService = new SalesforceService(config);
      await salesforceService.authenticate();

      console.log(`🔍 Describing ${options.sobject} SObject...\n`);

      const result = await salesforceService.describeSObject(options.sobject);

      if (result.success) {
        console.log(`✅ SObject description retrieved successfully!`);
        console.log(`📊 Total fields: ${result.fields.length}`);
        console.log(`🏷️  Label: ${result.label}`);
        console.log(`📝 Name: ${result.name}`);
        console.log(`🔑 Key prefix: ${result.keyPrefix}`);
        console.log('');

        if (options.json) {
          const output = options.pretty 
            ? JSON.stringify(result, null, 2)
            : JSON.stringify(result);
          console.log(output);
        } else {
          console.log('📋 SObject Fields:');
          console.log('─'.repeat(100));
          console.log(`${'Field Name'.padEnd(30)} ${'Label'.padEnd(25)} ${'Type'.padEnd(15)} ${'Required'.padEnd(10)} ${'Unique'.padEnd(10)}`);
          console.log('─'.repeat(100));
          
          result.fields.forEach(field => {
            const name = (field.name || '').padEnd(30);
            const label = (field.label || '').padEnd(25);
            const type = (field.type || '').padEnd(15);
            const required = (field.nillable ? 'No' : 'Yes').padEnd(10);
            const unique = (field.unique ? 'Yes' : 'No').padEnd(10);
            console.log(`${name} ${label} ${type} ${required} ${unique}`);
          });
        }
      } else {
        console.error('❌ Failed to describe SObject:');
        result.errors.forEach(error => console.error(`   - ${error}`));
        process.exit(1);
      }

    } catch (error) {
      console.error('💥 Error:', error);
      process.exit(1);
    }
  });

program
  .command('list-sobjects')
  .description('List all available SObject types')
  .option('-j, --json', 'Output results in JSON format')
  .option('--pretty', 'Pretty print JSON output')
  .action(async (options) => {
    try {
      console.log('📋 Starting SObject list retrieval...\n');

      const config = loadSalesforceConfig();
      validateConfig(config);

      const salesforceService = new SalesforceService(config);
      await salesforceService.authenticate();

      console.log('🔍 Retrieving available SObject types...\n');

      const result = await salesforceService.listSObjects();

      if (result.success) {
        console.log(`✅ SObject list retrieved successfully!`);
        console.log(`📊 Total SObjects: ${result.sobjects.length}`);
        console.log('');

        if (options.json) {
          const output = options.pretty 
            ? JSON.stringify(result.sobjects, null, 2)
            : JSON.stringify(result.sobjects);
          console.log(output);
        } else {
          console.log('📋 Available SObjects:');
          console.log('─'.repeat(80));
          console.log(`${'SObject Name'.padEnd(30)} ${'Label'.padEnd(30)} ${'Queryable'.padEnd(10)} ${'Createable'.padEnd(10)}`);
          console.log('─'.repeat(80));
          
          result.sobjects.forEach(sobject => {
            const name = (sobject.name || '').padEnd(30);
            const label = (sobject.label || '').padEnd(30);
            const queryable = (sobject.queryable ? 'Yes' : 'No').padEnd(10);
            const createable = (sobject.createable ? 'Yes' : 'No').padEnd(10);
            console.log(`${name} ${label} ${queryable} ${createable}`);
          });
        }
      } else {
        console.error('❌ Failed to retrieve SObject list:');
        result.errors.forEach(error => console.error(`   - ${error}`));
        process.exit(1);
      }

    } catch (error) {
      console.error('💥 Error:', error);
      process.exit(1);
    }
  });

// Parse command line arguments
program.parse();
