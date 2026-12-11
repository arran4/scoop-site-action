# scoop-site-action

Generate a searchable static website for your Scoop JSON manifest package recipe collection. Publish it on GitHub Pages or any static host; no hosted search service, package server or Go installation is needed by the action.

**Consumer example (after deployment):** [maintainer's package catalogue](https://arran4.github.io/scoop-bucket/) · [source repository](https://github.com/arran4/scoop-bucket) · [deployment workflow](https://github.com/arran4/scoop-bucket/blob/main/.github/workflows/pages.yml)

## Quick start

Enable GitHub Pages in your repository (**Settings → Pages → Source: GitHub Actions**). Add this workflow as `.github/workflows/pages.yml`. Change the branch name if your default branch is not main.

~~~yaml
name: Package catalogue
on:
  push:
    branches: [main]
  pull_request:
    branches: [main]
    types: [opened, synchronize]
  workflow_dispatch:
  schedule:
    - cron: '30 22 * * *'
permissions:
  contents: read
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          persist-credentials: false
      - uses: arran4/scoop-site-action@latest
      - uses: actions/upload-artifact@v4
        with:
          name: catalogue-preview
          path: public
      - uses: actions/upload-pages-artifact@v5
        if: github.ref == 'refs/heads/main' && github.event_name != 'pull_request'
        with:
          path: public
  deploy:
    needs: build
    if: github.ref == 'refs/heads/main' && github.event_name != 'pull_request'
    runs-on: ubuntu-latest
    concurrency:
      group: github-pages
      cancel-in-progress: false
    permissions:
      pages: write
      id-token: write
    environment:
      name: github-pages
      url: ${{ steps.deploy.outputs.page_url }}
    steps:
      - uses: actions/deploy-pages@v5
        id: deploy
~~~

PRs and manual branch runs build downloadable previews; only main deploys the public site. The optional daily run catches package updates pushed using GITHUB_TOKEN. You can remove the schedule if not needed.

## Versions

Use `@latest` to follow the latest verified stable release automatically. This is a maintained moving Git tag, not a built-in Actions keyword. For reproducible builds use `@v0.1.0` or another numbered release. The action downloads the matching GoReleaser archive and verifies its SHA-256 before extracting the binary. The template and site assets are embedded in the binary. No Go toolchain is installed by the action.

## Inputs

| Input | Default | Purpose |
|---|---|---|
| source | . | Recipe checkout directory relative to workspace |
| output | public | Empty output directory in workspace |
| repository | Caller GitHub repository | Source URL for recipe links |
| ref | Caller commit SHA | Revision used for links; override if checking out another repo |
| base-url | Caller's GitHub Pages project URL | Override for custom domain or user site |
| title | README heading or ecosystem name | Catalogue title |
| version | Action ref | Explicit release version override; required for non-release refs unless using local binary |
| binary-path | Empty | Local executable for testing unreleased changes |

## What gets generated

A searchable catalogue, stable package and individual version pages, upstream and recipe links, install/update/remove commands, declared metadata and checksums, packages.json, sitemap.xml and .nojekyll. Links reference the source revision; only versions present in the checkout are shown. The repository README remains the authoritative getting-started documentation.

Reads Scoop manifests from bucket/ or the root, including architecture-specific downloads, hashes, binaries, dependencies, licence and declared metadata. No scripts execute. Independent implementation inspired by Scoop Apps, without copying its code or assets.

## Development

Run gofmt, go test -race ./..., and go vet ./.... CI builds and tests GoReleaser snapshot archives against a real package repository before publication. For a new release use CI/CD manual release mode with an explicit semantic version, or push a new numbered tag. The latest alias advances only after successful release asset validation.
