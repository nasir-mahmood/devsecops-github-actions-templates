# GitHub Actions CI for Node.js and TypeScript

A GitHub Actions workflow that installs, lints, type-checks, tests and builds an npm project, scans it for security problems,
and builds a Docker image. It works for JavaScript, TypeScript, React, Next.js and Express projects that use npm.

## Add it to your project

```bash
mkdir -p .github/workflows
curl -fsSL https://raw.githubusercontent.com/nasir-mahmood/devsecops-github-actions-templates/main/workflows/node.yml \
  -o .github/workflows/ci.yml
```

Your project needs a `package-lock.json` file and a `test` script in `package.json`. If you have no `Dockerfile`, delete the `docker` job.

## What it runs

1. `npm ci` installs the exact versions in your lock file.
2. `npm run lint`, `npm run typecheck` and `npm run build` run if your `package.json` has them.
3. `npm test` runs your tests.

After the tests, [the same security scans and Docker build](../../README.md#what-the-devsecops-pipeline-does) run for every
language.

## Common changes

- **TypeScript:** add `"typecheck": "tsc --noEmit"` to the scripts in `package.json`.
- **Yarn or pnpm:** change `cache` and the npm commands. The comments in the file explain how.
- **Another Node.js version:** change `node-version`.

## Try the example app

```bash
npm ci
npm run typecheck
npm test
npm start   # http://localhost:8080
```

The full workflow, with comments, is [`workflows/node.yml`](../../workflows/node.yml).
