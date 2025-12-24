# Contributing to task-manager-cli

Thank you for considering contributing! This file outlines a minimal contribution workflow for this repository.

## Getting Started

1. Fork the repository.
2. Clone your fork:

```bash
git clone git@github.com:<your-username>/task-manager-cli.git
cd task-manager-cli
```

3. Create a branch for your changes:

```bash
git checkout -b feature/your-feature
```

## Coding Guidelines

- Use `go fmt` or `gofmt -w` before committing.
- Keep functions small and focused.
- Write clear error messages and return errors (do not panic).
- Follow Go naming conventions.

## Tests

- Add unit tests under `_test.go` files.
- Run tests with `go test ./...`.

## Pull Requests

- Open a pull request against the `main` branch of the upstream repository.
- Include a clear description of the change and why it is needed.
- Ensure all CI checks pass.

## Code of Conduct

Please follow standard community etiquette. Be respectful and inclusive.
