# Salesforce Connector (Go)

A Go-based Salesforce connector that provides authentication and API operations for Salesforce. This project is a Go implementation of the original TypeScript-based Salesforce connector.

## Features

- **Multiple Authentication Methods**: Support for OAuth 2.0, JWT Bearer, Username/Password, and Session ID authentication
- **Case Management**: Create new Case records in Salesforce
- **SOQL Queries**: Execute SOQL queries against Salesforce data
- **Connection Testing**: Test Salesforce connectivity without creating records
- **CLI Interface**: Command-line interface for easy integration and scripting
- **Environment Configuration**: Flexible configuration via environment variables

## Prerequisites

- Go 1.21 or higher
- Salesforce account with appropriate permissions
- Network access to Salesforce APIs

## Installation

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd salesforce-connector
   ```

2. **Install dependencies**:
   ```bash
   make install-deps
   # or manually:
   go mod tidy
   go mod download
   ```

3. **Build the application**:
   ```bash
   make build
   # or manually:
   go build -o bin/salesforce-connector ./cmd
   ```

## Configuration

Create a `.env` file in the project root with your Salesforce credentials. Choose one authentication method:

### Method 1: OAuth 2.0 Access Token (Recommended)
```env
SALESFORCE_LOGIN_URL=https://login.salesforce.com
SALESFORCE_ACCESS_TOKEN=your_access_token_here
```

### Method 2: Username/Password
```env
SALESFORCE_LOGIN_URL=https://login.salesforce.com
SALESFORCE_USERNAME=your_username@example.com
SALESFORCE_PASSWORD=your_password
SALESFORCE_SECURITY_TOKEN=your_security_token
```

### Method 3: Session ID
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

**Note**: For sandbox environments, use `https://test.salesforce.com` as the login URL.

## Usage

### Command Line Interface

The application provides a CLI with several commands:

#### 1. Create a Case
```bash
# Basic case creation
./bin/salesforce-connector create-case -s "Technical Issue"

# Case with additional details
./bin/salesforce-connector create-case \
  -s "Bug Report" \
  -d "Application crashes on startup" \
  --status "New" \
  --priority "High" \
  --origin "Phone" \
  --type "Bug" \
  --account-id "001XXXXXXXXXXXXXXX"
```

**Flags**:
- `-s, --subject`: Case subject (required)
- `-d, --description`: Case description
- `--status`: Case status (default: "New")
- `--priority`: Case priority (default: "Medium")
- `--origin`: Case origin (default: "Web")
- `--type`: Case type
- `--account-id`: Related Account ID
- `--contact-id`: Related Contact ID
- `--owner-id`: Case owner ID

#### 2. Test Connection
```bash
./bin/salesforce-connector test-connection
```

#### 3. Execute SOQL Query
```bash
./bin/salesforce-connector query "SELECT Id, Name, Status FROM Case LIMIT 10"
```

### Programmatic Usage

You can also use the connector as a Go library:

```go
package main

import (
    "fmt"
    "log"
    
    "salesforce-connector/services"
    "salesforce-connector/types"
    "salesforce-connector/utils"
)

func main() {
    // Load configuration
    config, err := utils.LoadSalesforceConfig()
    if err != nil {
        log.Fatal(err)
    }
    
    // Validate configuration
    if err := utils.ValidateConfig(config); err != nil {
        log.Fatal(err)
    }
    
    // Create service and authenticate
    service := services.NewSalesforceService(config)
    if err := service.Authenticate(); err != nil {
        log.Fatal(err)
    }
    
    // Create a case
    caseData := &types.CaseRecord{
        Subject:  "API Test Case",
        Status:   "New",
        Priority: "Medium",
        Origin:   "Web",
    }
    
    result, err := service.CreateCase(caseData)
    if err != nil {
        log.Fatal(err)
    }
    
    if result.Success {
        fmt.Printf("Case created with ID: %s\n", result.ID)
    } else {
        fmt.Printf("Failed to create case: %v\n", result.Errors)
    }
}
```

## Development

### Project Structure
```
salesforce-connector/
├── cmd/                    # Main application entry point
│   └── main.go           # CLI implementation
├── services/              # Business logic
│   └── salesforce.go     # Salesforce API service
├── types/                 # Data structures
│   └── salesforce.go     # Salesforce types and interfaces
├── utils/                 # Utility functions
│   └── config.go         # Configuration management
├── go.mod                # Go module file
├── Makefile              # Build and development tasks
└── README.md             # This file
```

### Available Make Commands

```bash
make help          # Show available commands
make install-deps  # Install Go dependencies
make build         # Build the application
make test          # Run tests
make run           # Build and run the application
make clean         # Clean build artifacts
make all           # Install deps, build, and test
```

### Running Tests
```bash
make test
# or manually:
go test -v ./...
```

### Building for Different Platforms
```bash
# Build for current platform
go build -o bin/salesforce-connector ./cmd

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o bin/salesforce-connector-linux ./cmd

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o bin/salesforce-connector.exe ./cmd

# Build for macOS
GOOS=darwin GOARCH=amd64 go build -o bin/salesforce-connector-darwin ./cmd
```

## Error Handling

The application provides comprehensive error handling:

- **Configuration Errors**: Clear messages for missing or invalid configuration
- **Authentication Errors**: Detailed feedback on authentication failures
- **API Errors**: Salesforce API error messages and codes
- **Validation Errors**: Input validation with helpful error messages

## Security Considerations

- **Environment Variables**: Never commit `.env` files to version control
- **Access Tokens**: Store access tokens securely and rotate regularly
- **Network Security**: Use HTTPS for all Salesforce communications
- **Credentials**: Avoid hardcoding credentials in source code

## Troubleshooting

### Common Issues

1. **Authentication Failed**
   - Verify your credentials in the `.env` file
   - Check that your Salesforce account is active
   - Ensure you have the correct login URL (production vs. sandbox)

2. **Permission Denied**
   - Verify your Salesforce user has the necessary permissions
   - Check that the connected app (if using JWT) is properly configured

3. **Network Issues**
   - Check your firewall settings
   - Verify network connectivity to Salesforce
   - Check for proxy configurations

### Debug Mode

For additional debugging information, you can modify the service to include more verbose logging.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For issues and questions:
1. Check the troubleshooting section above
2. Review Salesforce API documentation
3. Open an issue in the project repository

## Changelog

### Version 1.0.0
- Initial Go implementation
- Support for multiple authentication methods
- Case creation functionality
- SOQL query execution
- CLI interface
- Configuration management
