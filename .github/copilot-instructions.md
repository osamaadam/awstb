# awstb - AWS Toolbox

## Project Overview

`awstb` is a TUI (Terminal User Interface) application for AWS operations, providing common recipes like restarting containers, Cognito operations, and other AWS management tasks.

**Language:** Go
**Type:** CLI/TUI application
**Status:** In active development

## Core Technology Stack

- **CLI Framework:** [Cobra](https://github.com/spf13/cobra) - command structure and execution
- **Configuration:** [Viper](https://github.com/spf13/viper) - config management (AWS-like config convention)
- **TUI Framework:** [Bubbletea](https://github.com/charmbracelet/bubbletea) - interactive terminal interfaces
- **AWS SDK:** Use official AWS SDK for Go v2

## Configuration Management

- Config file location: `~/.awstb`
- Use Viper to read/write configuration following AWS CLI config conventions
- Support multiple profiles similar to AWS credentials/config files
- Environment variables should override config file settings

## Code Standards

### Comments and Documentation

**CRITICAL RULE: NO INLINE COMMENTS**

- **DO:** Write godoc comments ONLY for exported types, functions, methods, and constants
- **DO NOT:** Write ANY inline comments to explain code logic
- **DO NOT:** Write comments like `// Check for...`, `// Loop through...`, `// Set the...`
- **NEVER:** Use comments to describe what the code does - the code itself must be self-explanatory
- **Principle:** Code must be self-descriptive through clear naming and structure

```go
// CORRECT - Only godoc for exported function
// RestartContainer restarts an ECS container in the specified cluster.
func RestartContainer(clusterName, serviceName string) error {
    if clusterName == "" {
        return fmt.Errorf("cluster name is required")
    }

    client := ecs.NewClient(cfg)
    return client.ForceNewDeployment(clusterName, serviceName)
}

// WRONG - Inline comments explaining code
func RestartContainer(clusterName, serviceName string) error {
    // Check if cluster name is empty
    if clusterName == "" {
        return fmt.Errorf("cluster name is required")
    }

    // Create ECS client
    client := ecs.NewClient(cfg)

    // Force a new deployment
    return client.ForceNewDeployment(clusterName, serviceName)
}
```

**Exception:** Blank import comments for side effects are acceptable:

```go
import (
    _ "github.com/lib/pq" // PostgreSQL driver
)
```

### Code Organization and Modularity

- **DRY Principle:** Always scan existing modules before creating new ones
- **Reusability:** Write modular code that can be reused across commands
- **Package Structure:** Organize by domain/feature, not by type
  - `internal/aws/ecs/` - ECS operations
  - `internal/aws/cognito/` - Cognito operations
  - `internal/config/` - Configuration handling
  - `internal/ui/` - TUI components
  - `cmd/` - Cobra command definitions

### Design Patterns

Apply industry-standard design patterns where appropriate:

- **Factory Pattern:** For creating AWS clients with different configurations
- **Strategy Pattern:** For different AWS operation strategies
- **Builder Pattern:** For complex configuration or request objects
- **Repository Pattern:** For abstracting AWS API calls
- **Command Pattern:** Already in use via Cobra
- **Observer Pattern:** For TUI state management in Bubbletea

Avoid spaghetti code - maintain clear separation of concerns.

### Dependencies

- **Prefer well-tested, popular packages** over custom implementations
- Check existing dependencies before adding new ones
- Use `go.mod` to manage all dependencies
- Pin specific versions for stability

## Development Workflow

1. **Before Creating New Code:**

   - Search existing codebase for similar functionality
   - Check if existing modules can be extended/reused
   - Review godoc comments to understand existing APIs

2. **When Adding Features:**

   - Create modular, testable functions
   - Add godoc comments for all exported symbols
   - Use Cobra for command structure
   - Use Bubbletea for any interactive UI
   - Store config using Viper

3. **Code Review Checklist:**
   - [ ] No explanatory inline comments
   - [ ] All exports have godoc comments
   - [ ] Code follows DRY principle
   - [ ] Appropriate design patterns applied
   - [ ] Uses existing modules where possible
   - [ ] TUI elements use Bubbletea
   - [ ] Configuration uses Viper
   - [ ] Commands use Cobra

## AWS Operations

Structure AWS operations as reusable functions that can be:

- Called from multiple commands
- Tested independently
- Composed together for complex workflows

Example structure:

```go
// internal/aws/ecs/service.go
package ecs

// RestartService forces a new deployment of an ECS service.
func RestartService(ctx context.Context, client *ecs.Client, clusterName, serviceName string) error {
    // Implementation
}

// cmd/ecs/restart.go
package ecs

func newRestartCmd() *cobra.Command {
    return &cobra.Command{
        Use:   "restart",
        Short: "Restart an ECS service",
        RunE: func(cmd *cobra.Command, args []string) error {
            // Get config, create client, call reusable function
        },
    }
}
```

## TUI Guidelines

- All interactive features use Bubbletea's Elm architecture
- Create reusable Bubbletea components for common UI patterns
- Keep UI logic separate from business logic
- Use appropriate Bubble components from the Charm ecosystem

## Error Handling

- Return errors, don't panic (except in `main` initialization)
- Wrap errors with context using `fmt.Errorf("context: %w", err)`
- Handle AWS errors gracefully with user-friendly messages
- Log errors appropriately (consider structured logging)

## Testing

- Write unit tests for business logic
- Mock AWS clients for testing
- Test TUI components where practical
- Use table-driven tests for multiple scenarios

---

**Remember:** This project emphasizes clean, modular, self-documenting code. Quality over speed. Reusability over duplication.
