# Temporal Go Project

This is a Go project using Temporal.io for workflow orchestration and Rancher Desktop for container management.

## Project Structure

```
.
├── cmd
│   ├── starter        # Workflow starter application
│   └── worker         # Workflow worker application
├── workflows          # Workflow and activity definitions
└── docker-compose.yml # Local Temporal server setup
```

## Prerequisites

- Go 1.21 or later
- Rancher Desktop with Docker enabled
- Temporal CLI (optional)

## Getting Started

1. Start the Temporal server using Docker Compose:
   ```bash
   docker-compose up -d
   ```

2. Start the worker:
   ```bash
   go run cmd/worker/main.go
   ```

3. In a new terminal, run the workflow:
   ```bash
   go run cmd/starter/main.go
   ```

## Accessing Temporal Web UI

The Temporal Web UI is available at [http://localhost:8088](http://localhost:8088)

## Development

- The sample workflow is defined in `workflows/sample_workflow.go`
- The sample activity is defined in `workflows/sample_activity.go`
- The worker implementation is in `cmd/worker/main.go`
- The workflow starter is in `cmd/starter/main.go`

## Self Setup in conjuction with copilot setup above

1. get Windows wsl up to date 
1.1 wsl --install -d Ubuntu-24.04
1.2 wsl --update

2. download install rancher desktop (required wsl)

3. add recommended plugins from training outline (below)

## Training outline

## Remember
1. wsl --install to bring it up
2. start rancher desktop
3. in VSCode ... docker-compose up -d

# Temporal Go Development with TDD

A comprehensive guide and project template for developing production-ready Temporal applications using Go with Test-Driven Development (TDD) methodology and Docker alternatives.

## 🚀 Quick Start

1. **Clone this repository**
   ```bash
   git clone <your-repo-url>
   cd temporal-go-tdd-project
   ```

2. **Install prerequisites** (see [Development Environment Setup](#development-environment-setup))

3. **Start Temporal server**
   ```bash
   temporal server start-dev
   ```

4. **Run tests**
   ```bash
   go test -v -cover ./...
   ```

5. **Start developing with TDD!** 🎯

## 📋 Table of Contents

- [Development Environment Setup](#development-environment-setup)
- [Docker Alternatives](#docker-alternatives)
- [Project Structure](#project-structure)
- [TDD Methodology](#tdd-methodology)
- [Getting Started](#getting-started)
- [Testing Strategy](#testing-strategy)
- [VSCode Configuration](#vscode-configuration)
- [Development Workflow](#development-workflow)
- [Deployment](#deployment)
- [Resources](#resources)
- [Contributing](#contributing)

## 🛠 Development Environment Setup

### Prerequisites

- **Go 1.21+** - [Download from golang.org](https://golang.org)
- **VSCode** - [Download from code.visualstudio.com](https://code.visualstudio.com)
- **Container Runtime** - See [Docker Alternatives](#docker-alternatives) section
- **Temporal CLI** - [Installation guide](https://docs.temporal.io/cli)

### Installation Steps

1. **Install Go**
   ```bash
   # Verify installation
   go version
   ```

2. **Install Temporal CLI**
   ```bash
   # Download from temporal.io and add to PATH
   temporal --version
   ```

3. **Setup VSCode Extensions** (see [VSCode Configuration](#vscode-configuration))

## 🐳 Docker Alternatives

We support multiple container runtimes to avoid Docker Desktop licensing restrictions:

### Recommended Options

#### 🥇 Rancher Desktop (Kubernetes-focused)
**Best for:** Teams planning Kubernetes deployment, need local K8s environment

```bash
# Download from rancherdesktop.io
# Choose containerd runtime for better K8s compatibility
```

**Pros:**
- ✅ Free and open-source
- ✅ Excellent Kubernetes integration
- ✅ Cross-platform compatibility
- ✅ Switch between containerd/dockerd runtimes

#### 🥈 Podman Desktop (Security-focused)
**Best for:** Security-conscious environments, avoiding Docker licensing

```bash
# Download from podman-desktop.io
# Use 'podman' instead of 'docker' commands
podman run hello-world
```

**Pros:**
- ✅ Daemonless architecture
- ✅ Rootless containers by default
- ✅ Docker-compatible CLI
- ✅ Completely free for commercial use

#### 🥉 OrbStack (Mac Performance)
**Best for:** Mac developers prioritizing performance

```bash
# Download from orbstack.dev
# 10x faster container startup than Docker Desktop
```

**Pros:**
- ✅ Native macOS integration
- ✅ Extremely fast startup times
- ✅ Lightweight resource usage
- ✅ Free for commercial use

#### Alternative: Colima (CLI-focused)
**Best for:** Developers preferring command-line tools

```bash
# Install via Homebrew (Mac)
brew install colima
colima start
```

## 📁 Project Structure

```
temporal-go-tdd-project/
├── README.md                    # This file
├── go.mod                       # Go modules
├── go.sum                       # Go dependencies
├── .github/
│   └── workflows/
│       └── ci.yml              # CI/CD pipeline
├── .vscode/
│   ├── settings.json           # VSCode configuration
│   ├── launch.json             # Debug configuration
│   └── extensions.json         # Recommended extensions
├── cmd/
│   ├── worker/
│   │   └── main.go             # Worker entry point
│   └── client/
│       └── main.go             # Client to start workflows
├── internal/
│   ├── workflows/
│   │   ├── workflows.go        # Workflow definitions
│   │   └── workflows_test.go   # Workflow tests (TDD)
│   ├── activities/
│   │   ├── activities.go       # Activity implementations
│   │   └── activities_test.go  # Activity tests (TDD)
│   └── models/
│       └── types.go            # Shared types and models
├── tests/
│   ├── integration/            # Integration tests
│   │   └── workflow_test.go
│   └── e2e/                    # End-to-end tests
│       └── system_test.go
├── scripts/
│   ├── setup.sh               # Environment setup script
│   └── test.sh                # Test runner script
└── docs/
    ├── DEVELOPMENT.md         # Development guidelines
    └── DEPLOYMENT.md          # Deployment instructions
```

## 🧪 TDD Methodology

This project follows strict Test-Driven Development practices:

### The Red-Green-Refactor Cycle

```
🔴 RED    → Write a failing test
🟢 GREEN  → Write minimal code to pass
🔵 REFACTOR → Improve code while keeping tests green
```

### TDD Benefits for Temporal Development

- ✅ **Early Error Detection** - Catch issues before they reach production
- ✅ **Better Code Quality** - Forces modular, testable design
- ✅ **Living Documentation** - Tests serve as executable specifications  
- ✅ **Confident Refactoring** - Comprehensive test coverage enables safe changes
- ✅ **Faster Debugging** - Immediate feedback on code changes

### Testing Pyramid for Temporal

```
           🔺 E2E Tests (Few)
         🔺🔺 Integration Tests (Some)  
       🔺🔺🔺 Unit Tests (Many)
```

- **Unit Tests (70%)** - Individual functions/methods with mocks
- **Integration Tests (20%)** - Workflows with real activities using test server
- **E2E Tests (10%)** - Complete system with all components

## 🏁 Getting Started

### 1. Start Local Temporal Server

```bash
# Start development server with persistent database
temporal server start-dev --db-filename temporal.db --ui-port 8080
```

Access Web UI at: http://localhost:8080

### 2. Initialize Go Module

```bash
go mod init your-temporal-app
go get go.temporal.io/sdk
go get github.com/stretchr/testify
go get go.temporal.io/sdk/testsuite
```

### 3. Write Your First Test (TDD Style)

```go
// internal/activities/activities_test.go
func TestGetGreeting_Success(t *testing.T) {
    // Setup test environment
    testSuite := &testsuite.WorkflowTestSuite{}
    env := testSuite.NewTestActivityEnvironment()
    
    // Register the activity (doesn't exist yet - RED phase)
    env.RegisterActivity(GetGreeting)
    
    // Execute and assert
    val, err := env.ExecuteActivity(GetGreeting, "World")
    require.NoError(t, err)
    
    var result string
    err = val.Get(&result)
    require.NoError(t, err)
    require.Equal(t, "Hello, World!", result)
}
```

### 4. Run Test (Should Fail - RED)

```bash
go test ./internal/activities/
# Expected: compilation error - GetGreeting doesn't exist
```

### 5. Write Minimal Implementation (GREEN)

```go
// internal/activities/activities.go
func GetGreeting(ctx context.Context, name string) (string, error) {
    return fmt.Sprintf("Hello, %s!", name), nil
}
```

### 6. Run Test (Should Pass - GREEN)

```bash
go test ./internal/activities/
# Expected: PASS
```

### 7. Refactor and Repeat

Continue the cycle for workflows, error handling, etc.

## 🧪 Testing Strategy

### Test Configuration

```go
// Test suite setup
type TemporalTestSuite struct {
    suite.Suite
    testsuite.WorkflowTestSuite
    env *testsuite.TestWorkflowEnvironment
}

func (s *TemporalTestSuite) SetupTest() {
    s.env = s.NewTestWorkflowEnvironment()
    s.env.SetTestTimeout(30 * time.Second)
    s.env.SetWorkerOptions(worker.Options{
        EnableLoggingInReplay: true,
    })
}
```

### Running Tests

```bash
# Run all tests with coverage
go test -v -race -coverprofile=coverage.out ./...

# Run specific test pattern
go test -v -run TestWorkflow ./internal/workflows/

# View coverage report
go tool cover -html=coverage.out

# Run tests with short flag (skip integration)
go test -short ./...
```

### Test Categories

```bash
# Unit tests only
go test -tags=unit ./...

# Integration tests only  
go test -tags=integration ./...

# End-to-end tests only
go test -tags=e2e ./...
```

## ⚙️ VSCode Configuration

### Required Extensions

Add to `.vscode/extensions.json`:

```json
{
  "recommendations": [
    "golang.go",
    "hbenl.vscode-test-explorer",
    "eamodio.gitlens",
    "temporalio.temporal-vscode",
    "ryanluker.vscode-coverage-gutters"
  ]
}
```

### Settings Configuration

Add to `.vscode/settings.json`:

```json
{
  "go.toolsManagement.autoUpdate": true,
  "go.useLanguageServer": true,
  "go.lintTool": "golangci-lint",
  "go.testFlags": ["-cover", "-race", "-count=1", "-v"],
  "go.coverOnSave": true,
  "go.coverageOptions": "showCoveredCodeInEditor",
  "[go]": {
    "editor.formatOnSave": true,
    "editor.codeActionsOnSave": {
      "source.organizeImports": "always"
    }
  },
  "gopls": {
    "formatting.gofumpt": true,
    "ui.semanticTokens": true
  },
  "go.enableCodeLens": {
    "runtest": true,
    "references": false
  },
  "go.testTimeout": "30s"
}
```

### Debug Configuration

Add to `.vscode/launch.json`:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Test",
      "type": "go",
      "request": "launch",
      "mode": "test",
      "program": "${workspaceFolder}/internal/workflows",
      "args": ["-test.run", "TestWorkflow"]
    },
    {
      "name": "Debug Worker",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/worker/main.go"
    }
  ]
}
```

## 🔄 Development Workflow

### Daily TDD Workflow

1. **Start Day**
   ```bash
   git pull origin main
   temporal server start-dev --db-filename temporal.db
   ```

2. **Pick a Feature/User Story**
   ```
   Story: As a user, I want to process orders with payment validation
   ```

3. **Write Acceptance Test First**
   ```go
   func TestOrderProcessing_PaymentValidation(t *testing.T) {
       // Given: An order with payment info
       // When: Processing the order
       // Then: Payment should be validated first
   }
   ```

4. **Follow Red-Green-Refactor**
   - 🔴 Write failing unit tests
   - 🟢 Write minimal code to pass
   - 🔵 Refactor with confidence

5. **Commit Often**
   ```bash
   git add .
   git commit -m "feat: add payment validation with TDD"
   ```

### Git Hooks (Optional)

Add to `.git/hooks/pre-commit`:

```bash
#!/bin/sh
# Run tests before commit
go test -short ./...
if [ $? -ne 0 ]; then
    echo "Tests failed. Commit aborted."
    exit 1
fi
```

## 🚀 Deployment

### Container Build

Choose your container runtime:

```bash
# Podman
podman build -t temporal-worker:latest .

# Rancher Desktop (nerdctl)
nerdctl build -t temporal-worker:latest .

# OrbStack (docker-compatible)
docker build -t temporal-worker:latest .
```

### Multi-stage Dockerfile

```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Run tests during build (fail fast)
RUN go test -short ./...

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o temporal-worker ./cmd/worker/

# Production stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/temporal-worker .

CMD ["./temporal-worker"]
```

### CI/CD Pipeline

See `.github/workflows/ci.yml` for complete GitHub Actions workflow with:
- ✅ Automated testing on push/PR
- ✅ Test coverage reporting
- ✅ Container image building
- ✅ Security scanning

## 📚 Resources

### Learning Resources

- **[Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests)** - Interactive TDD learning
- **[Temporal Go SDK Documentation](https://docs.temporal.io/develop/go)** - Official docs
- **[Temporal Samples](https://github.com/temporalio/samples-go)** - Code examples

### Books

- "Test-Driven Development in Go" - Comprehensive TDD guide
- "Test Driven Development: By Example" - Kent Beck
- "Clean Code" - Robert C. Martin

### Community

- **[Temporal Community Slack](https://temporal.io/slack)** - Get help from experts
- **[Temporal Forum](https://community.temporal.io)** - Discussion and Q&A
- **[GitHub Issues](https://github.com/temporalio/sdk-go/issues)** - Bug reports and features

## 🤝 Contributing

### Code Standards

- ✅ **100% TDD** - All code must be test-driven
- ✅ **80%+ Coverage** - Minimum test coverage requirement
- ✅ **Go Conventions** - Follow standard Go practices
- ✅ **Documentation** - All public APIs must be documented

### Contribution Workflow

1. Fork the repository
2. Create feature branch: `git checkout -b feature/amazing-feature`
3. Write tests first (TDD approach)
4. Implement feature with tests passing
5. Ensure test coverage: `go test -cover ./...`
6. Commit changes: `git commit -m 'feat: add amazing feature'`
7. Push branch: `git push origin feature/amazing-feature`
8. Open Pull Request

### Code Review Checklist

- [ ] Tests written first (TDD approach)
- [ ] All tests passing
- [ ] Test coverage maintained/improved
- [ ] Code follows Go conventions
- [ ] Documentation updated
- [ ] No breaking changes (or properly documented)

## 📊 Project Status

[![Tests](https://github.com/your-org/temporal-go-tdd/workflows/Tests/badge.svg)](https://github.com/your-org/temporal-go-tdd/actions)
[![Coverage](https://codecov.io/gh/your-org/temporal-go-tdd/branch/main/graph/badge.svg)](https://codecov.io/gh/your-org/temporal-go-tdd)
[![Go Report Card](https://goreportcard.com/badge/github.com/your-org/temporal-go-tdd)](https://goreportcard.com/report/github.com/your-org/temporal-go-tdd)

### Milestones

- [x] TDD methodology integration
- [x] Docker alternatives support
- [x] VSCode configuration optimization
- [x] CI/CD pipeline setup
- [ ] Production deployment examples
- [ ] Performance optimization guide
- [ ] Advanced patterns documentation

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- **Temporal Team** - For the amazing workflow orchestration platform
- **Go Team** - For the excellent testing framework
- **TDD Community** - For promoting best practices in software development

---

**Happy Coding with TDD! 🎯**

*Remember: Red → Green → Refactor → Repeat*