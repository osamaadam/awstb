# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
go build -o awstb          # build binary
go test ./...              # run all tests
go test ./internal/aws/cognito/...  # run tests in a specific package
go vet ./...               # static analysis
```

## Architecture

`awstb` is a TUI CLI for common AWS operations. Commands are interactive by default (TUI selectors), with direct mode available when flags are provided.

**Layer structure:**

- `cmd/` — Cobra command definitions; thin wrappers that parse flags, create clients, and call internal functions. Each service has a subdirectory (`cmd/cognito/`, `cmd/sqs/`, `cmd/ecs/`). Global `--profile` and `--region` flags live on the root command.
- `internal/aws/<service>/` — AWS service abstraction. Each service has a `client.go` with a `Client` struct embedding `aws.Config`, plus files for each operation domain. Business logic lives here, not in `cmd/`.
- `internal/ui/` — Reusable Bubbletea TUI components: `selector/` (single/multi-select), `spinner/`, `progress/`.
- `internal/awsutil/` — Shared AWS utilities. `Paginate` handles all token-based AWS pagination.

**Key patterns:**

- All AWS pagination goes through `awsutil.Paginate(ctx, func(token *string) (*string, error))` — do not write manual token loops.
- AWS errors are inspected via `findAPIErrorCode(err)` (in `internal/aws/cognito/user.go`), which unwraps `smithy.APIError`. Reuse this pattern for error-code checks rather than string-matching `err.Error()`.
- Bulk operations (add/remove user groups, etc.) are parallelized with goroutines and a buffered results channel.
- Rate limiting for Cognito: `rate.NewLimiter(rate.Every(100ms), 10)` — maintain this for any new Cognito bulk operations.

## Code Standards

**No inline comments.** Godoc only for exported symbols. Code must be self-explanatory through naming.

**Switch statements contain only function calls, never inline logic.** Extract each case body into a named function. Use tagged `switch x { case val: }` form when all cases compare the same variable.

Errors: always wrap with `fmt.Errorf("context: %w", err)`. Return errors; never panic outside `main` initialization.
