<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/zh-dark.webp">
    <source media="(prefers-color-scheme: light)" srcset="../../.github/banner/zh-light.webp">
    <img src="../../.github/banner/zh-light.webp" alt="NSGo Launcher：从这里开始用 NSGo" width="100%">
  </picture>
</p>

<p align="center">
  <a href="../../README.md">English</a> |
  <strong>简体中文</strong>
</p>

<p align="center">
  <a href="https://nsgo.dev/zh/launcher/"><img alt="官网" src="https://img.shields.io/badge/%E5%AE%98%E7%BD%91-nsgo.dev%2Flauncher-0969da"></a>
  <a href="https://nsgo.dev/sponsors/"><img alt="赞助" src="https://img.shields.io/badge/%E8%B5%9E%E5%8A%A9-nsgo.dev-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  从这里开始用 <a href="https://nsgo.dev">NSGo</a>：带你从一台空电脑走到跑起来的应用或游戏，之后在一个窗口里管理项目、SDK 版本、组件和插件。
</p>

## 功能

- **新手引导**：选择做应用还是做游戏，检查 Go 是否就绪，再从模板创建第一个项目。
- **应用与游戏工作区**：新建、导入、运行、检查、构建和发布 NSGo 应用与 [NSGo Game](https://github.com/nsgo-dev/nsgo-game) 项目。
- **SDK 版本**：安装、切换和移除 NSGo 与 NSGo Game 的发布版，也可以使用本地检出的源码。
- **组件与社区**：为项目添加 NSGo 组件，浏览并安装社区应用和游戏。
- **Kiln 建模**：查看、预览、烘焙和导出 3D 场景。
- **插件**：用 YAML 清单或 Go 包扩展启动器，并从市场安装资产包。

## 运行

从 [Releases](https://github.com/nsgo-dev/nsgo-launcher/releases) 下载 macOS、Windows 或 Linux 安装包，或者用 Go 1.27.5 及以上版本直接运行：

```sh
go run github.com/nsgo-dev/nsgo-launcher@latest
```

## 快速开始

1. 在欢迎页选择**做应用**或**做游戏**；缺少 Go 或版本太旧时，这里会提示。
2. 从模板新建项目，或导入含有 `nsgo.yaml` 或 `game.yaml` 的文件夹。
3. 在项目页运行、构建或发布；构建日志会显示每条命令的输出。

[使用指南](../public/zh/launcher.md)介绍每个视图、命令行参数以及如何嵌入 `pkg/launcher`；[文件格式](../public/zh/formats.md)介绍 `launcher.yaml` 和插件清单。

## 开发

改代码前先读 [ARCHITECTURE.md](../../ARCHITECTURE.md) 和 [AGENTS.md](../../AGENTS.md)。

```sh
go tool nsgo dev
go tool nsgo check
go tool nsgo test ./...
go tool nsgo build
```

## 许可证

[Apache-2.0](../../LICENSE)。Kiln 示例中的第三方模型保留各自的许可证，见 [CREDITS.md](../../pkg/launcher/launcherassets/CREDITS.md)。
