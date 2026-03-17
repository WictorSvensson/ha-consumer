# Agent Instructions for ha-consumer

Welcome! You are an AI coding agent operating in the `ha-consumer` repository. This is a Go application (v1.26+) that acts as an MQTT consumer for Home Assistant / Zigbee2MQTT.

Please adhere strictly to the following guidelines, project conventions, and commands when reading, modifying, or architecting this codebase.

## 1. Build, Test, and Lint Commands

Whenever you make changes, verify them using the following commands. NEVER skip running tests or formatting after modifying Go files.

### Build and Run
- **Build the binary:**
  ```bash
  go build -o bin/ha-consumer ./cmd/main.go
  ```
- **Run the application directly:**
  ```bash
  go run ./cmd/main.go
  ```

### Testing
We use standard Go testing.
- **Run all tests in the project:**
  ```bash
  go test ./...
  ```
- **Run a single test function:**
  ```bash
  go test -run ^TestName$ ./path/to/pkg -v
  ```
  *(Replace `TestName` with the exact test function name and `path/to/pkg` with the package path)*
- **Run tests with coverage:**
  ```bash
  go test -cover ./...
  ```

### Linting and Formatting
- **Format code (MUST run before committing/completing a task):**
  ```bash
  go fmt ./...
  ```
- **Lint code (Recommended):**
  ```bash
  golangci-lint run
  ```

## 2. Code Style and Conventions

### Imports
- Group imports into three distinct blocks separated by blank lines:
  1. Standard library packages (e.g., `fmt`, `os`, `encoding/json`).
  2. Third-party packages (e.g., `github.com/eclipse/paho.mqtt.golang`).
  3. Internal/Local project packages (e.g., `ha-consumer/internal/mqtt`).
- Never use relative paths (`../`) for internal imports; always use the module path `ha-consumer/...`.

### Formatting & Syntax
- Strictly adhere to standard `gofmt` style. Use tabs for indentation, not spaces.
- Keep line lengths reasonable, but defer to `gofmt` for wrapping standard Go constructs.

### Types and Structs
- **Strong Typing over Maps:** While the prototype currently uses `map[string]interface{}` for JSON payloads, proactively transition to strongly-typed `structs` when implementing new features or parsing known Zigbee2MQTT payloads.
- **Struct Tags:** Always use `json:"snake_case"` tags when defining structs for MQTT payload serialization/deserialization.

### Naming Conventions
- **Variables and Functions:** Use `camelCase` for unexported (private) variables and functions. Use `PascalCase` for exported (public) entities.
- **Acronyms:** Keep acronyms in the same case (e.g., `MQTTClient`, not `MqttClient`; `userID`, not `userId`).
- **Receiver Names:** Use short, descriptive 1-2 letter receiver names (e.g., `func (c *Client) Connect()`, not `func (client *Client) Connect()`).
- **Interfaces:** Interface names should end in `-er` if they contain a single method (e.g., `Reader`, `Handler`, `Publisher`).

## 3. Error Handling and Logging

- **Explicit Checks:** Standard Go `if err != nil` checks are mandatory. Do not ignore errors.
- **No Panics:** Avoid `panic()` in library code or business logic. Return errors up the stack. Only `main()` should potentially panic or `os.Exit(1)` on startup failure.
- **Error Wrapping:** When returning an error from a lower level, wrap it with additional context using `fmt.Errorf`:
  ```go
  return fmt.Errorf("failed to parse message payload: %w", err)
  ```
- **Logging:** Prefer the standard library `log/slog` for structured logging over `fmt.Println` as the project matures. Log at appropriate levels (Info, Error, Debug).

## 4. Testing Guidelines

- **Table-Driven Tests:** Prefer table-driven tests for testing multiple scenarios of the same function. Use a slice of anonymous structs defining `name`, `input`, `expected`, and `wantErr`.
- **Standard `testing`:** Rely on the standard `testing` package rather than heavy external assertion libraries unless already present in `go.mod`.
- **Test Files:** Test files must end with `_test.go` and be placed in the same package as the code they test (or in a `_test` suffix package for black-box testing).

## 5. Architecture and Project Structure

- **Thin Main:** Keep `cmd/main.go` as thin as possible. It should only handle configuration loading, dependency injection, and starting services.
- **Package Layout:**
  - Place business logic, domain models, and MQTT handling in `internal/` (e.g., `internal/mqtt`, `internal/handler`).
  - Reusable packages can go in `pkg/`.
- **Dependency Injection:** Pass dependencies (like the MQTT client or a logger) as arguments or interface parameters to structs, rather than relying on global state.

## 6. Concurrency and MQTT Best Practices

- **Goroutines:** When spawning goroutines, ensure there is a clear mechanism to stop them (e.g., passing a `context.Context`).
- **MQTT Handlers:** The `paho.mqtt.golang` message handlers are called concurrently. Ensure that any shared state accessed within `messageHandler` or `handleEvent` is protected by a `sync.Mutex` or accessed via thread-safe channels.
- **Blocking in Handlers:** Avoid long-running or blocking operations inside the MQTT message handler directly. If processing takes time, dispatch the workload to a worker pool or a channel.

## 7. AI Agent Directives

- **Analyze Before Acting:** Use tools to read files and glob directories extensively to understand the codebase context before making edits.
- **Incremental Changes:** Make small, testable changes. Run tests and builds between logical steps.
- **Do Not Hallucinate Dependencies:** Check `go.mod` before assuming a third-party package is available. If adding one, use `go get`.
- **Self-Correction:** If a build or test command fails after your changes, prioritize fixing that error immediately before proceeding to new tasks.