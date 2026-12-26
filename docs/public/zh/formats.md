---
title: 启动器文件格式
description: NSGo Launcher 读写的每一种文件，附版本和可用示例。
group: 工具与工作流
order: 110
---

这里的文件都是 YAML。缺少版本键、版本比启动器能读的更新，或含有格式未定义的键的文件会被拒绝，错误会指出文件、行号和字段。保存时写出唯一的规范形式，因此没有改动的文件字节不变；手写文件第一次保存时会丢掉注释。本页的每个示例都由测试加载并保存。

## 格式

<!-- format: launcher -->
### 启动器配置

| 文件 | 版本 | 读写函数 | 字段 |
| --- | --- | --- | --- |
| `launcher.yaml` | `version: 1` | `launcher.ParseConfig`、`launcher.MarshalConfig` | 用户级 NSGo 启动器偏好（`language`、`theme`、`mode`）、默认引擎、默认独立编辑器（`defaultEditor`）与构建目标、Kiln 预览参数、固定项目、收藏游戏、自定义 `librarySources` 插件市场索引源及工作台项目列表 |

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
### 启动器游戏库安装记录

| 文件 | 版本 | 读写函数 | 字段 |
| --- | --- | --- | --- |
| `<gamesDir>/.nsgo-library/<slug>.yaml` | `version: 1` | 启动器「社区」下载（写入）与游戏库扫描（读取） | 启动器安装的一个社区 PC 发行版：`slug`（awesome-nsgo 项目标识，仅限小写字母、数字、`.`、`_` 与 `-`）、`title`、`description`（安装时界面语言的简介）、`developer`、`repo`、`versionTag`（发行版标签）、`path`（已安装的可执行文件或 `.app`，可用 `~`）、`platforms`、`coverURL` 与 `webURL`。`version`、`slug` 与 `path` 必填，未知字段会被拒绝；无法加载或 `path` 已不存在的记录不会出现在游戏库中 |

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
### 启动器插件清单

| 文件 | 版本 | 读写函数 | 字段 |
| --- | --- | --- | --- |
| `launcher-plugin.yaml` | `manifestVersion: 1` | `launcher.ParsePluginManifest`、`launcher.MarshalPluginManifest` | 本地声明式启动器插件的标识、权限申请、命令面板条目、项目详情操作与类型化配置项；schema `https://nsgo.games/schemas/launcher-plugin.v1.json` |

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

显示文本可以带可选的英文版本：插件上的 `nameEN` 与 `descriptionEN`，命令上的 `titleEN` 与 `subtitleEN`，项目操作上的 `labelEN`，配置项上的 `labelEN` 与 `descriptionEN`。启动器切换到英文时，每个英文版本替换对应的默认文本；没有英文版本的字段显示默认文本，所以不写这些字段的清单显示方式不变。它们是版本 1 的可选新增字段。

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
