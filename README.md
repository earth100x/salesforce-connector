# Salesforce Connector

A TypeScript-based Salesforce connector using JSForce library that provides a command-line interface for interacting with Salesforce via REST API.

## Features

- 🔐 Secure authentication with Salesforce
- 📝 Create Case records via command line
- 🔍 Query SObject records using SOQL
- 📋 Describe SObject fields and metadata
- 📊 List available SObject types
- 🧪 Test connection functionality
- 📦 TypeScript support with full type definitions
- 🚀 Easy to extend for other Salesforce objects

## Prerequisites

- Node.js (v16 or higher)
- npm or yarn
- Salesforce account with API access
- Salesforce Security Token

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd salesforce-connector
```

2. Install dependencies:
```bash
npm install
```

3. Build the project:
```bash
npm run build
```

## Configuration

1. Copy the environment example file:
```bash
cp env.example .env
```

2. Edit `.env` with your Salesforce credentials. Choose ONE authentication method:

### Method 1: Username/Password (Traditional)
```env
SALESFORCE_LOGIN_URL=https://login.salesforce.com
SALESFORCE_USERNAME=your_username@example.com
SALESFORCE_PASSWORD=your_password
SALESFORCE_SECURITY_TOKEN=your_security_token
```

### Method 2: OAuth 2.0 Access Token (Most Secure)
```env
SALESFORCE_LOGIN_URL=https://login.salesforce.com
SALESFORCE_ACCESS_TOKEN=your_access_token_here
```

**Getting OAuth Access Token:**
```bash
# Show detailed setup guide
pnpm run oauth setup-guide

# Quick start guide
pnpm run oauth quick-start
```

**Recommended Method (Salesforce CLI):**
```bash
# Install Salesforce CLI
npm install -g @salesforce/cli

# Login to your org
sf org login web

# Get your access token
sf org display --target-org your-org-alias

# Copy the "Access Token" value to your .env file
```

### Method 3: Session ID (From existing session)
```env
SALESFORCE_LOGIN_URL=https://login.salesforce.com
SALESFORCE_SESSION_ID=your_session_id_here
```

### Method 4: JWT Bearer (Connected App)
```env
SALESFORCE_LOGIN_URL=https://login.salesforce.com
SALESFORCE_CLIENT_ID=your_connected_app_client_id
SALESFORCE_CLIENT_SECRET=your_connected_app_client_secret
SALESFORCE_PRIVATE_KEY=your_private_key_content
SALESFORCE_USERNAME=your_username@example.com
```

**Note:** For sandbox environments, use `https://test.salesforce.com` as the login URL.

## Usage

### Test Connection

Before creating records, test your Salesforce connection:

```bash
npm run test-connection
```

Or directly with ts-node:
```bash
npx ts-node src/index.ts test-connection
```

### Create a Case

Create a new Case record in Salesforce:

```bash
# Basic case creation
npm run create-case -- create -s "Technical Issue" -d "User experiencing login problems"

# With additional options
npm run create-case -- create \
  -s "Bug Report" \
  -d "Application crashes on startup" \
  --status "New" \
  --priority "High" \
  --origin "Phone" \
  --type "Bug"
```

### Query SObjects

Query SObject records from Salesforce using SOQL:

```bash
# Basic query with default fields (Id, Name)
npm run query query -s Account

# Query with specific fields
npm run query query -s Contact -f "Id,FirstName,LastName,Email,Phone"

# Query with WHERE clause
npm run query query -s Case -f "Id,Subject,Status,Priority" -w "Status = 'Open'"

# Query with ORDER BY and LIMIT
npm run query query -s Lead -f "Id,Company,FirstName,LastName" -o "Company ASC" -l 50

# Custom SOQL query
npm run query query -s Account -q "SELECT Id, Name, Industry FROM Account WHERE Industry = 'Technology' ORDER BY Name LIMIT 100"

# Output in JSON format
npm run query query -s Contact -f "Id,FirstName,LastName" --json --pretty
```

### Describe SObjects

Get detailed information about SObject fields and metadata:

```bash
# Describe Account SObject
npm run query describe -s Account

# Describe Case SObject with JSON output
npm run query describe -s Case --json --pretty
```

### List Available SObjects

View all available SObject types in your Salesforce org:

```bash
# List all SObjects
npm run query list-sobjects

# List with JSON output
npm run query list-sobjects --json --pretty
```

### Command Line Options

#### Create Case Options

| Option | Short | Description | Default |
|--------|-------|-------------|---------|
| `--subject` | `-s` | Case subject (required) | - |
| `--description` | `-d` | Case description | - |
| `--status` | - | Case status | "New" |
| `--priority` | - | Case priority | "Medium" |
| `--origin` | - | Case origin | "Web" |
| `--type` | - | Case type | - |
| `--account-id` | - | Related Account ID | - |
| `--contact-id` | - | Related Contact ID | - |
| `--owner-id` | - | Case owner ID | - |

#### Query SObject Options

| Option | Short | Description | Default |
|--------|-------|-------------|---------|
| `--sobject` | `-s` | SObject type (e.g., Account, Contact, Case) | - |
| `--query` | `-q` | Custom SOQL query (overrides other options) | - |
| `--fields` | `-f` | Comma-separated list of fields to select | "Id,Name" |
| `--where` | `-w` | WHERE clause conditions | - |
| `--order` | `-o` | ORDER BY clause | - |
| `--limit` | `-l` | Maximum number of records to return | 100 |
| `--json` | `-j` | Output results in JSON format | false |
| `--pretty` | - | Pretty print JSON output | false |

#### Describe SObject Options

| Option | Short | Description | Default |
|--------|-------|-------------|---------|
| `--sobject` | `-s` | SObject type to describe (required) | - |
| `--json` | `-j` | Output results in JSON format | false |
| `--pretty` | - | Pretty print JSON output | false |

#### List SObjects Options

| Option | Short | Description | Default |
|--------|-------|-------------|---------|
| `--json` | `-j` | Output results in JSON format | false |
| `--pretty` | - | Pretty print JSON output | false |

### Using as a Library

You can also use this connector as a library in your own TypeScript projects:

```typescript
import { SalesforceService, loadSalesforceConfig } from './src';

async function createCase() {
  const config = loadSalesforceConfig();
  const service = new SalesforceService(config);
  
  await service.authenticate();
  
  const result = await service.createCase({
    Subject: "Test Case",
    Description: "This is a test case",
    Status: "New",
    Priority: "Medium",
    Origin: "Web"
  });
  
  console.log(`Case created with ID: ${result.id}`);
  await service.logout();
}
```

## Development

### Available Scripts

- `npm run build` - Compile TypeScript to JavaScript
- `npm run dev` - Run with ts-node for development
- `npm run start` - Run compiled JavaScript
- `npm run create-case` - Create Case records in Salesforce
- `npm run test-connection` - Test Salesforce connection
- `npm run query` - Query SObjects, describe metadata, and list available types
- `npm run clean` - Remove compiled files
- `npm run test` - Run tests (when implemented)

### Project Structure

```
src/
├── types/           # TypeScript type definitions
├── services/        # Business logic services
├── utils/           # Utility functions
├── scripts/         # Command-line scripts
└── index.ts         # Main entry point
```

## Security Notes

- Never commit your `.env` file to version control
- Keep your Salesforce security token secure
- Use environment variables for sensitive configuration
- Consider using Salesforce OAuth flows for production applications

## Troubleshooting

### Common Issues

1. **Authentication Failed**
   - Verify your username and password
   - Ensure your security token is correct
   - Check if your IP is whitelisted in Salesforce

2. **Permission Denied**
   - Ensure your user has API access enabled
   - Check if you have permission to create Case records
   - Verify your profile settings

3. **Connection Timeout**
   - Check your network connection
   - Verify the login URL is correct
   - Ensure Salesforce is accessible from your network

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

MIT License - see LICENSE file for details.

## Support

For issues and questions, please create an issue in the repository.
