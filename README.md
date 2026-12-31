# DevSecOps CI pipeline templates for GitHub Actions

[![Check templates](https://github.com/nasir-mahmood/devsecops-github-actions-templates/actions/workflows/check.yml/badge.svg)](https://github.com/nasir-mahmood/devsecops-github-actions-templates/actions/workflows/check.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Ready-to-use GitHub Actions workflow examples for **Node.js, TypeScript, Python, Java and Go**, with security scanning
built in. Copy one `ci.yml` file into your project. Every pull request is then tested, scanned for leaked secrets, unsafe
code and vulnerable packages, and built as a Docker image.

- **One file per language.** There is nothing else to install or connect.
- **Free tools:** Gitleaks, Semgrep, Trivy, Checkov and Docker. No account or secret is needed to start.
- **Easy to read.** Comments explain every step and mark the parts you can change.
- **Tested.** Every template's commands run on a small example app in this repository.

## Quick start

**1. Copy the file for your language.** Run one of these in the root of your project:

```bash
mkdir -p .github/workflows
BASE=https://raw.githubusercontent.com/nasir-mahmood/devsecops-github-actions-templates/main/workflows

curl -fsSL $BASE/node.yml   -o .github/workflows/ci.yml   # Node.js or TypeScript
curl -fsSL $BASE/python.yml -o .github/workflows/ci.yml   # Python
curl -fsSL $BASE/java.yml   -o .github/workflows/ci.yml   # Java with Maven
curl -fsSL $BASE/go.yml     -o .github/workflows/ci.yml   # Go
```

**2. Check three things in the file:**

- The language version and the commands in the `test` job.
- Your main branch name, if it is not `main`.
- The `docker` job. Delete it if you have no `Dockerfile`.

**3. Commit and push it.** Open the **Actions** tab to watch it run.

## Which file do I need?

| Your project | File | What your project needs |
|---|---|---|
| Node.js, JavaScript, TypeScript, React, Next.js | [`workflows/node.yml`](workflows/node.yml) | `package-lock.json` and a `test` script |
| Python, Django, Flask, FastAPI | [`workflows/python.yml`](workflows/python.yml) | `requirements.txt` and pytest tests |
| Java, Spring Boot (Maven) | [`workflows/java.yml`](workflows/java.yml) | `pom.xml` |
| Go | [`workflows/go.yml`](workflows/go.yml) | `go.mod` |

Each file works alone. Each language also has a short guide with a working example app:
[Node.js and TypeScript](examples/node), [Python](examples/python), [Java](examples/java) and [Go](examples/go).

## What the DevSecOps pipeline does

```mermaid
flowchart LR
  A[Pull request or push] --> B[Test]
  A --> C[Security]
  B --> D[Docker: build and scan]
  C --> D
  D -->|only on main| E[Publish image]
```

| Job | Step | Tool | It fails when |
|---|---|---|---|
| Test | Lint, test, build | Your commands | A command fails |
| Test | Code quality (optional) | SonarQube | The scan fails |
| Security | Secret scanning | [Gitleaks](https://github.com/gitleaks/gitleaks) | A password or key is in the code or its history |
| Security | Code scanning (SAST) | [Semgrep](https://github.com/semgrep/semgrep) | A high-severity code problem is found |
| Security | Dependency scanning (SCA) | [Trivy](https://github.com/aquasecurity/trivy) | A HIGH or CRITICAL vulnerability has a fix |
| Security | Infrastructure scanning (IaC) | [Checkov](https://github.com/bridgecrewio/checkov) | A Dockerfile, Terraform, Kubernetes or workflow check fails |
| Docker | Image build | Docker BuildKit | The build fails |
| Docker | Image scanning | Trivy | A HIGH or CRITICAL vulnerability has a fix, or the image holds a secret |

On a push to `main`, the image is published to GitHub Container Registry as `ghcr.io/<owner>/<repo>:<commit>`.
To turn that off, delete the last two steps of the file.

## How to fix a failed security scan

| Tool | Fix it | If it is a false alarm |
|---|---|---|
| Gitleaks | Change the leaked password or key first. Deleting the line is not enough, because it stays in the Git history | Add the fingerprint from the log to a `.gitleaksignore` file |
| Semgrep | Follow the advice in the log | Add `# nosemgrep: rule-id` to the end of the line |
| Trivy (dependencies) | Update the package to the version in the "Fixed Version" column | Add the CVE ID to a `.trivyignore` file |
| Trivy (image) | Use a newer base image, or add `RUN apk upgrade --no-cache` on Alpine | Same as above |
| Checkov | Follow the check's advice | Add its ID to `--skip-check` in the workflow |

**Existing projects** often fail on the first run, because the scans read all the code and its history. To see the
results without blocking anyone, add `continue-on-error: true` to a step, and remove it once the findings are fixed.

## How to block a merge when a check fails

GitHub shows a failed check, but it does not stop a merge until you require it. Go to **Settings > Rules > Rulesets**, create a branch
ruleset for `main`, turn on **Require status checks to pass**, and add `Test`, `Security` and `Docker`.

## Common questions

**What is a DevSecOps pipeline?** It is a CI/CD pipeline that checks security automatically on every change, next to the
normal tests. Problems are found in the pull request, not after release.

**What is the difference between SAST, SCA and IaC scanning?** SAST checks the code you wrote. SCA checks the packages you
installed. IaC scanning checks settings files such as Dockerfiles, Terraform and Kubernetes.

**When should I not use this?** It covers CI only. It does not deploy, and it does not build images for several CPU
types at once. The Java file is for Maven, not Gradle.

**How is this different from GitHub's starter workflows?** [Those](https://github.com/actions/starter-workflows) mostly
do one job per file, such as only testing or only scanning. Each file here has tests, four security scans and a Docker
build together.

**Does it work in private repositories?** Yes. The results are in the job logs, so you do not need GitHub's paid
security features.

**Does it cost anything?** In a public repository, GitHub's standard runners are
[free](https://docs.github.com/en/billing/concepts/product-billing/github-actions). In a private repository, runs use the
included Actions usage of the account that owns that repository.

**How do I turn on SonarQube?** In **Settings > Secrets and variables > Actions**, add the variable
`SONAR_ENABLED` with the value `true` and the secret `SONAR_TOKEN`. Then add a `sonar-project.properties` file,
or for Java set `sonar.organization` in `pom.xml`.

**Why do the actions have long codes instead of versions?** Each code is an exact commit. Tags can be moved: in March
2026 attackers [moved the version tags of the Trivy action](https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23)
to steal credentials. A commit code cannot be moved.

**How do I keep it up to date?** Copy [`.github/dependabot.yml`](.github/dependabot.yml) and change `directories` to
`["/"]`. Dependabot then opens pull requests for new action versions. It does not update the four scanners, so change
their version numbers in the file by hand from time to time.

**My tests need a database.** Add a [service container](https://docs.github.com/en/actions/tutorials/use-containerized-services)
to the `test` job.

## Repository layout

```
workflows/       The templates. Copy one of these.
examples/        One small app per language, used to test the templates
.github/         Checks for this repository. Do not copy check.yml.
AGENTS.md        Short instructions for AI coding assistants
```

## Contributing

Issues and pull requests are welcome. The `security` and `docker` jobs must stay the same in all four templates.
A check compares them, and runs every template's commands on its example app.

## License

[MIT](LICENSE). You can use these files in personal and commercial projects.
