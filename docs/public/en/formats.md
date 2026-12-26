---
title: Launcher File Formats
description: Every file NSGo Launcher reads or writes, with its version and a working example.
group: Tools & Workflow
order: 110
---

Every file here is YAML. A file without its version key, with a version newer than the launcher reads, or with a key the format does not define is refused, with an error naming the file, line and field. Saving writes one canonical form, so an unchanged file keeps its bytes; the first save of a hand-written file drops its comments. The tests load and save every example on this page.

## Formats

<!-- format: launcher -->
### Launcher configuration

| File | Version | Read and written by | Fields |
| --- | --- | --- | --- |
| `launcher.yaml` | `version: 1` | `launcher.ParseConfig`, `launcher.MarshalConfig` | Per-user NSGo Launcher preferences (`language`, `theme`, `mode`), default engine, default standalone editor (`defaultEditor`), and build targets, Kiln preview settings, pinned projects, favorite games, custom `librarySources` marketplace indexes, and workspace project entries |

```yaml
version: 1
language: zh-CN
theme: system
mode: game
startPage: home
minimizeToTray: true
defaultEngine: v0.5.0
updateChannel: stable
engineDir: ~/sdk/nsgo
defaultTargets:
  - mac
  - win
  - web
parallelJobs: auto
vetBeforeBuild: true
notifyOnBuild: true
kilnPreviewSize: 960x540
kilnAntialias: MSAA 4
kilnAutoCheck: true
bandwidthLimit: unlimited
gamesDir: ~/Games/NSGo
profileName: Alex Chen
profileEmail: alex@example.com
pinnedProjects:
  - orbit
  - sandial
favoriteGames:
  - 星环学院
  - CryptQuest
projects:
  - id: orbit
    name: 星环学院
    path: ~/code/orbit-academy-game
    engine: v0.5.1-nightly.20261204
    sdk: Game v0.4.0-rc.3
    version: 0.6.0
    repo: orbit-academy-game
    targets:
      - web
      - win
      - mac
librarySources:
  - https://example.com/library/index.yaml
```

<!-- format: launcher#library-install -->
### Launcher library install record

| File | Version | Read and written by | Fields |
| --- | --- | --- | --- |
| `<gamesDir>/.nsgo-library/<slug>.yaml` | `version: 1` | the launcher's Community download (written) and Game Library scan (read) | One community PC release the launcher installed: `slug` (the awesome-nsgo project slug, lowercase letters, digits, `.`, `_` and `-`), `title`, `description` (the summary in the UI language at install time), `developer`, `repo`, `versionTag` (the release tag), `path` (the installed executable or `.app`, `~` allowed), `platforms`, `coverURL` and `webURL`. `version`, `slug` and `path` are required and unknown fields are refused; a record that does not load, or whose `path` no longer exists, is left out of the Game Library |

```yaml
version: 1
slug: ember-vigil
title: Ember Vigil
description: A small survival game about keeping the last fire alive.
developer: '@nsgo-dev'
repo: nsgo-dev/game-ember-vigil
versionTag: v0.1.0
path: ~/Games/NSGo/Ember Vigil.app
platforms: macOS
coverURL: https://awesomensgo.dev/shots/ember-vigil.webp
webURL: https://nsgo-dev.github.io/game-ember-vigil/
```

<!-- format: launcher#plugin -->
### Launcher plugin manifest

| File | Version | Read and written by | Fields |
| --- | --- | --- | --- |
| `launcher-plugin.yaml` | `manifestVersion: 1` | `launcher.ParsePluginManifest`, `launcher.MarshalPluginManifest` | Declarative local launcher plugin identity, requested permissions, command palette entries, project actions, and typed settings; schema `https://nsgo.games/schemas/launcher-plugin.v1.json` |

```yaml
manifestVersion: 1
id: custom-deploy
name: Custom Deploy
description: Deploy game builds to a custom staging server
version: 1.0.0
author: Studio Team
homepage: https://example.com/custom-deploy
engine: '>=0.4.0'
api: 1
permissions:
  - projects.read
  - builds.run
  - ui.commands
commands:
  - id: upload
    title: Upload Staging Build
    subtitle: custom-deploy
    action: staging upload
projectActions:
  - id: deploy
    label: Deploy Staging
    command: nsgo-deploy --staging
settings:
  - key: endpoint
    label: Endpoint URL
    description: Staging upload endpoint
    type: string
    default: https://staging.example.com
  - key: channel
    label: Release Channel
    type: select
    default: beta
    options:
      - beta
      - stable
```

The display text has optional English variants: `nameEN` and `descriptionEN` on the plugin, `titleEN` and `subtitleEN` on a command, `labelEN` on a project action, and `labelEN` and `descriptionEN` on a setting. With the launcher in English each variant replaces its default text, and a field without one shows the default text, so a manifest without any of them reads as before. They are optional additions to version 1.

```yaml
manifestVersion: 1
id: custom-deploy
name: 自定义部署
nameEN: Custom Deploy
description: 把游戏构建部署到自定义的预发布服务器
descriptionEN: Deploy game builds to a custom staging server
version: 1.0.0
author: Studio Team
api: 1
permissions:
  - projects.read
  - ui.commands
commands:
  - id: upload
    title: 上传预发布构建
    titleEN: Upload Staging Build
    subtitle: 插件 · custom-deploy
    subtitleEN: Plugin · custom-deploy
    action: staging upload
projectActions:
  - id: deploy
    label: 部署到预发布
    labelEN: Deploy Staging
    command: nsgo-deploy --staging
settings:
  - key: endpoint
    label: 上传地址
    labelEN: Endpoint URL
    description: 预发布服务器的上传地址
    descriptionEN: Staging upload endpoint
    type: string
    default: https://staging.example.com
  - key: channel
    label: 发布渠道
    type: select
    default: beta
    options:
      - beta
      - stable
```
