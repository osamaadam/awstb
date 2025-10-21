# awstb - AWS Toolbox

A command-line tool for common AWS operations with interactive menus and beautiful terminal UI.

## Installation

### Using go install

```bash
go install github.com/osamaadam/awstb@latest
```

### Building from source

```bash
git clone https://github.com/osamaadam/awstb.git
cd awstb
go build -o awstb
```

## Quick Start

```bash
# Run with your AWS credentials
awstb cognito set-password --username user@example.com
awstb sqs purge
```

## Prerequisites

Configure AWS credentials using one of these methods:

1. **Environment variables**:

   ```bash
   export AWS_ACCESS_KEY_ID="your-key"
   export AWS_SECRET_ACCESS_KEY="your-secret"
   ```

2. **AWS credentials file** (`~/.aws/credentials`):

   ```ini
   [default]
   aws_access_key_id = your-key
   aws_secret_access_key = your-secret

   [production]
   aws_access_key_id = prod-key
   aws_secret_access_key = prod-secret
   ```

3. **IAM roles** (when running on EC2/ECS/Lambda)

## Global Options

These work with any command:

- `--profile <name>` - Use a specific AWS profile (e.g., `production`, `staging`)
- `--region <region>` - Override AWS region (e.g., `us-west-2`, `eu-west-1`)

Example:

```bash
awstb --profile production --region us-west-2 cognito set-password --username user@example.com
```

## Cognito Commands

### Set User Password

Change a user's password without requiring the old password (admin operation).

```bash
# Interactive mode - select pool from list
awstb cognito set-password --username user@example.com

# Direct mode - specify pool ID
awstb cognito set-password --pool-id us-east-1_ABC123 --username user@example.com
```

### Verify User Attributes

Mark email or phone as verified without sending confirmation code.

```bash
# Verify email address
awstb cognito verify --username user@example.com --email

# Verify phone number
awstb cognito verify --username user@example.com --phone

# Verify both email and phone
awstb cognito verify --pool-id us-east-1_ABC123 --username user@example.com --email --phone
```

### Unverify User Attributes

Mark email or phone as unverified.

```bash
# Unverify email address
awstb cognito unverify --username user@example.com --email

# Unverify phone number
awstb cognito unverify --username user@example.com --phone

# Unverify both email and phone
awstb cognito unverify --pool-id us-east-1_ABC123 --username user@example.com --email --phone
```

### Manage User Groups

Add or remove users from Cognito groups using multi-select menus.

```bash
# Add user to groups (select from available groups)
awstb cognito add-group --username user@example.com

# Remove user from groups (select from user's current groups)
awstb cognito remove-group --username user@example.com
```

**Navigation**:

- ↑/↓ or j/k - Move up/down
- Space - Select/deselect (✓ marks selected)
- / - Search/filter
- Enter - Confirm
- Esc or Ctrl+C - Cancel

### Export Users

Export all users from a pool to a file (JSON Lines format).

```bash
awstb cognito export --file backup.jsonl
```

Exports include:

- User attributes (email, name, etc.)
- Group memberships
- Account status (enabled/disabled)
- Verification status

### Import Users

Import users from a file into a pool.

```bash
awstb cognito import --file backup.jsonl
```

Creates users with:

- All attributes restored
- Group memberships applied
- Account status preserved

## SQS Commands

### Purge Queues

Delete all messages from one or more queues.

```bash
# Interactive mode - select from list
awstb sqs purge

# Direct mode - specify queue names
awstb sqs purge --queue "queue1,queue2,queue3"
```

The interactive list shows each queue's approximate message count, sorted by most messages first.

## Tips

**Use interactive mode** when you're not sure of exact IDs:

```bash
awstb cognito set-password --username user@example.com
# You'll see a list of pools to choose from
```

**Use direct mode** in scripts or when you know the IDs:

```bash
awstb cognito set-password --pool-id us-east-1_ABC123 --username user@example.com
```

**Combine with AWS profiles** for different environments:

```bash
awstb --profile staging cognito export --file staging-backup.jsonl
awstb --profile production cognito export --file prod-backup.jsonl
```

## Troubleshooting

### "No AWS credentials found"

- Check your `~/.aws/credentials` file exists
- Or set `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` environment variables

### "Rate limit exceeded"

- The tool has built-in rate limiting and retries
- If issues persist, wait a few minutes and try again

### "Access denied"

- Ensure your AWS credentials have the necessary permissions
- For Cognito: `cognito-idp:*` permissions
- For SQS: `sqs:ListQueues`, `sqs:GetQueueAttributes`, `sqs:PurgeQueue`
