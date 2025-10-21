# awstb - AWS Toolbox

A TUI (Terminal User Interface) application for common AWS operations.

## Features

- **Interactive User Experience**: Uses Bubbletea for rich terminal UIs
- **AWS Cognito Operations**: Manage Cognito user pools and users
- **Beautiful Error Messages**: Formatted error output with padding and styling
- **Profile Support**: Use AWS profiles from `~/.aws/credentials`
- **Region Overrides**: Specify AWS region via flag

## Installation

```bash
go build -o awstb
```

## Configuration

awstb uses standard AWS credential configuration:

1. Environment variables: `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`
2. AWS credentials file: `~/.aws/credentials`
3. IAM roles (when running on EC2/ECS/Lambda)

## Commands

### Cognito

#### Set Password

Set a permanent password for a Cognito user (admin operation).

```bash
# With pool ID specified
awstb cognito set-password --pool-id us-east-1_ABC123 --username user@example.com

# Interactive pool selection
awstb cognito set-password --username user@example.com

# With AWS profile
awstb cognito set-password --profile production --username user@example.com

# With custom region
awstb cognito set-password --region us-west-2 --username user@example.com
```

## Global Flags

- `--profile` - AWS profile to use from credentials file
- `--region` - AWS region to use (overrides AWS_REGION env var)

## Architecture

- **CLI Framework**: [Cobra](https://github.com/spf13/cobra)
- **TUI Framework**: [Bubbletea](https://github.com/charmbracelet/bubbletea)
- **Configuration**: [Viper](https://github.com/spf13/viper) (ready for future use)
- **AWS SDK**: AWS SDK for Go v2

### Project Structure

```
awstb/
├── cmd/                    # Command definitions
│   ├── root.go            # Root command
│   └── cognito/           # Cognito commands
│       ├── cognito.go
│       └── set_password.go
├── internal/
│   ├── aws/               # AWS operations
│   │   ├── credentials.go # Credential verification
│   │   └── cognito/       # Cognito service
│   │       └── password.go
│   └── ui/                # UI components
│       ├── format.go      # Error/success formatting
│       └── selector/      # Reusable list selector
│           └── selector.go
└── main.go                # Entry point
```

## Development

See [.github/copilot-instructions.md](.github/copilot-instructions.md) for coding standards and contribution guidelines.
