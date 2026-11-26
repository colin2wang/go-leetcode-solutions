# Go LeetCode Solutions

![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)

A collection of LeetCode problem solutions with automated testing.

## Overview

This repository contains my solutions to various LeetCode coding challenges implemented in Go. Each solution includes comprehensive test cases to verify correctness.

## Project Structure

```
├── problems/                 # Directory containing all problem solutions
│   ├── 0001-two-sum_test.go # Example: Two Sum problem solution
│   └── 0021-merge-two-sorted-lists_test.go
├── tools/                   # Utility tools for managing the repository
│   ├── new-problem.go       # Tool to generate template for new problems
│   └── problem-template.txt # Template used for new problem files
├── go.mod                   # Go module definition
└── go.sum                   # Go module checksums
```

## Getting Started

### Prerequisites

- Go 1.20 or higher

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/your-username/go-leetcode-solutions.git
   ```

2. Navigate to the project directory:
   ```bash
   cd go-leetcode-solutions
   ```

3. Run tests for a specific problem:
   ```bash
   go test ./problems/0001-two-sum_test.go
   ```

4. Run all tests:
   ```bash
   go test ./...
   ```

## Adding New Problems

The repository includes a utility tool to automatically generate templates for new problems:

1. Run the new problem generator:
   ```bash
   go run tools/new-problem.go
   ```

2. Enter the problem number and name when prompted.

3. The tool will create a new file in the `problems/` directory with the appropriate naming convention and template structure.

## Solution Format

Each solution follows this format:

```go
package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

// Problem solution function
func problemName(parameters) returnType {
    // Implementation here
}

// Test cases
func TestProblemName(t *testing.T) {
    assert.Equal(t, expectedOutput, problemName(input))
    // Additional test cases
}
```

## Naming Convention

Files are named using the format: `{problem_number}-{problem-name}_test.go`

For example: `0001-two-sum_test.go`

## Testing

All solutions include unit tests using the testify assertion library. Tests verify the correctness of each solution against multiple test cases.

Run tests with:
```bash
go test ./...
```

## Contributing

While this is primarily a personal repository for tracking my LeetCode progress, suggestions and improvements are welcome.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/NewProblem`)
3. Commit your changes (`git commit -am 'Add some problem'`)
4. Push to the branch (`git push origin feature/NewProblem`)
5. Create a new Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details if it exists.

## Acknowledgments

- [LeetCode](https://leetcode.com/) for providing the coding challenges
- [Testify](https://github.com/stretchr/testify) for the testing framework