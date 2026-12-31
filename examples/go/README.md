# GitHub Actions CI for Go with Docker

A GitHub Actions workflow that checks, tests and builds a Go project, scans it for security problems, and builds a small
Docker image.

## Add it to your project

```bash
mkdir -p .github/workflows
curl -fsSL https://raw.githubusercontent.com/nasir-mahmood/devsecops-github-actions-templates/main/workflows/go.yml \
  -o .github/workflows/ci.yml
```

Your project needs a `go.mod` file. If you have no `Dockerfile`, delete the `docker` job.

## What it runs

1. `go vet ./...` finds suspicious code.
2. `go test -race ./...` runs your tests and finds data races.
3. `go build ./...` confirms that everything compiles.

After the tests, [the same security scans and Docker build](../../README.md#what-the-devsecops-pipeline-does) run for every
language.

## Common changes

- **A fixed Go version:** replace `stable` with a version such as `"1.27"`.

## Try the example app

```bash
go test ./...
go run .   # http://localhost:8080
```

The full workflow, with comments, is [`workflows/go.yml`](../../workflows/go.yml).
