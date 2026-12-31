# Instructions for AI assistants

This repository holds copy-paste DevSecOps CI pipeline templates for GitHub Actions, with tests, security scans
(Gitleaks, Semgrep, Trivy, Checkov) and a Docker build.

## Adding a template to a user's project

1. Pick one file: `workflows/node.yml` (JavaScript or TypeScript, npm), `workflows/python.yml` (pip),
   `workflows/java.yml` (Maven) or `workflows/go.yml`.
2. Save it in the user's project as `.github/workflows/ci.yml`. Do not copy `.github/workflows/check.yml`.
3. Adjust it to the project:
   - Set the language version and the commands in the `test` job.
   - Set the branch under `push` to the project's default branch.
   - Delete the `docker` job if there is no `Dockerfile` in the root.
   - Tell the user that a push to the default branch publishes an image to ghcr.io. If they do not want that,
     delete the last two steps of the `docker` job.
4. Keep the commit hashes after `uses:`. Do not replace them with tags or invent new hashes.
5. If a scan fails, fix the finding. Do not remove the scan or add an ignore rule without asking the user.

Not covered: deployment, Gradle, pnpm, yarn, Poetry, and images for several CPU types.

## Changing this repository

- The `security` and `docker` jobs must be identical in all four files in `workflows/`.
- Each template must pass on its app in `examples/`. `.github/workflows/check.yml` tests this.
- Write for junior engineers: short comments and no clever shell code.
