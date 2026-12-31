# GitHub Actions CI for Java with Maven and Docker

A GitHub Actions workflow that builds and tests a Maven project, scans it for security problems, and builds a Docker image.
It works for Spring Boot and plain Java projects.

## Add it to your project

```bash
mkdir -p .github/workflows
curl -fsSL https://raw.githubusercontent.com/nasir-mahmood/devsecops-github-actions-templates/main/workflows/java.yml \
  -o .github/workflows/ci.yml
```

Your project needs a `pom.xml` file. If you have no `Dockerfile`, delete the `docker` job.

## What it runs

1. `mvn -B verify` compiles the code, runs the tests and builds the package.

After the tests, [the same security scans and Docker build](../../README.md#what-the-devsecops-pipeline-does) run for every
language.

## Common changes

- **Maven wrapper:** use `./mvnw -B verify`.
- **Gradle:** set `cache` to `gradle` and use `./gradlew build`.
- **Another Java version:** change `java-version`.

## Try the example app

```bash
mvn -B verify
java -cp target/app.jar App   # http://localhost:8080
```

The full workflow, with comments, is [`workflows/java.yml`](../../workflows/java.yml).
