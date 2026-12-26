<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/banner/en-dark.webp">
    <source media="(prefers-color-scheme: light)" srcset=".github/banner/en-light.webp">
    <img src=".github/banner/en-light.webp" alt="NSGo Launcher: the place to start with NSGo" width="100%">
  </picture>
</p>

<p align="center">
  <strong>English</strong> |
  <a href="docs/readme/README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://nsgo.dev/launcher/"><img alt="Website" src="https://img.shields.io/badge/Website-nsgo.dev%2Flauncher-0969da"></a>
  <a href="https://nsgo.dev/sponsors/"><img alt="Sponsors" src="https://img.shields.io/badge/Sponsors-nsgo.dev-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  The place to start with <a href="https://nsgo.dev">NSGo</a>: go from an empty computer to a running app or game, then manage projects, SDK versions, components and plugins in one window.
</p>

## Features

- **Guided start**: choose an app or a game, check that Go is ready, and create a first project from a template.
- **App and game workspaces**: create, import, run, check, build and publish NSGo apps and [NSGo Game](https://github.com/nsgo-dev/nsgo-game) projects.
- **SDK versions**: install, switch and remove NSGo and NSGo Game releases, or use a local checkout.
- **Components and community**: add NSGo components to a project, and browse and install community apps and games.
- **Kiln modeling**: inspect, preview, bake and export 3D scenes.
- **Plugins**: extend the launcher with a YAML manifest or a Go package, and install asset packs from the marketplace.

## Run

Download a package for macOS, Windows or Linux from [Releases](https://github.com/nsgo-dev/nsgo-launcher/releases), or run the launcher with Go 1.27.5 or later:

```sh
go run github.com/nsgo-dev/nsgo-launcher@latest
```

## Getting started

1. Choose **Make an App** or **Make a Game** on the welcome page; it says when Go is missing or too old.
2. Create a project from a template, or import a folder that holds `nsgo.yaml` or `game.yaml`.
3. Run, build or publish it from its page; the build log shows each command's output.

The [guide](docs/public/en/launcher.md) covers every view, the command-line flags and embedding `pkg/launcher`; [File Formats](docs/public/en/formats.md) describes `launcher.yaml` and plugin manifests.

## Development

Read [ARCHITECTURE.md](ARCHITECTURE.md) and [AGENTS.md](AGENTS.md) before changing code.

```sh
go tool nsgo dev
go tool nsgo check
go tool nsgo test ./...
go tool nsgo build
```

## License

[Apache-2.0](LICENSE). The third-party models among the Kiln examples keep their own licenses, listed in [CREDITS.md](pkg/launcher/launcherassets/CREDITS.md).
