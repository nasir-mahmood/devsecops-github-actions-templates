# GitHub Actions CI for Python with pytest and Docker

A GitHub Actions workflow that installs a Python project, lints it with ruff, tests it with pytest, scans it for security
problems, and builds a Docker image. It works for Flask, FastAPI, Django and plain Python projects.

## Add it to your project

```bash
mkdir -p .github/workflows
curl -fsSL https://raw.githubusercontent.com/nasir-mahmood/devsecops-github-actions-templates/main/workflows/python.yml \
  -o .github/workflows/ci.yml
```

Your project needs a `requirements.txt` file and tests that pytest can find. If you have no `Dockerfile`, delete the `docker` job.

## What it runs

1. `pip install` installs your packages, plus pytest and ruff.
2. `ruff check .` finds common mistakes.
3. `python -m pytest` runs your tests.

After the tests, [the same security scans and Docker build](../../README.md#what-the-devsecops-pipeline-does) run for every
language.

## Common changes

- **Django:** replace the pytest line with `python manage.py test`.
- **Poetry or uv:** replace the `pip install` line with your tool's install command.
- **Another Python version:** change `python-version`.

## Try the example app

```bash
pip install -r requirements.txt pytest
python -m pytest
flask run   # http://localhost:5000
```

The full workflow, with comments, is [`workflows/python.yml`](../../workflows/python.yml).
