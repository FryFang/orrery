<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>把所有屏幕连到你的电脑，让 AI 来管理它们。</b></p>
<p align="center">
  <a href="../../README.md">English</a> ·
  <b>简体中文</b> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.pt.md">Português</a>
</p>
<p align="center">
  <a href="https://github.com/yulunwang/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/yulunwang/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/yulunwang/orrery/actions/workflows/ci.yml"><img src="https://github.com/yulunwang/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

Orrery 把电视、手机、平板和其他电脑，从本地或远程连接到你的 Windows 主机。以这台主机为支撑，AI 可以直接读取和修改这些设备的系统。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.png">
  <img src="../../docs/images/home-light.png" alt="Orrery 的设备列表">
</picture>

## 功能

### 连接本地和远程屏幕

- **本地、远程都能连**：在同一网络内直接连接，在其他地方通过 Tailscale 加密连接，无需端口映射。
- **高画质**：最高 4K 120 帧，支持 HDR。可用于 Android TV、Apple TV、iOS、Android、Windows、macOS 和 Linux。
- **多种显示方式**：设备可以取代主机屏幕、镜像主机屏幕，或作为扩展屏。断开后主机自动恢复原来的屏幕布局。
- **按设备设置权限**：仅观看、手柄、触控或完全控制。
- **随时管理**：在主机或手机上管理所有设备，可以一键全部断开并锁定。内置诊断，能查出串流卡顿的来源。手机还可以当这台电脑的触控板和键盘。

<details>
<summary>各权限的具体范围</summary>

| 权限 | 观看和打开应用 | 手柄 | 触摸和鼠标 | 键盘 |
| --- | :-: | :-: | :-: | :-: |
| 只看画面 | ✓ | – | – | – |
| 看画面和用手柄 | ✓ | ✓ | – | – |
| 看画面和点按 | ✓ | – | ✓ | – |
| 完全控制 | ✓ | ✓ | ✓ | ✓ |

任何权限都不能使用剪贴板、传输文件或执行服务器命令。

</details>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.png">
    <img src="../../docs/images/device-light.png" width="720" alt="设备页面：权限和显示方式">
  </picture>
</p>

### 用 AI 控制设备

主机上的 AI 通过 Add-on 直接访问设备的系统：读取设备状态，提出修改建议，并负责执行。

- **使用你自己的 AI**：支持 Claude Code，以及任何 MCP（Model Context Protocol）客户端。
- **每次修改都由你批准**：Orrery 会列出将要执行的具体内容，你同意之前不会做任何改动。
- **可以扩展**：每个 Add-on 都为 AI 增加一项针对某个平台的能力。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.png">
    <img src="../../docs/images/approve-light.png" width="720" alt="AI 申请的修改，等待批准">
  </picture>
</p>

| Add-on | 平台 | 用途 |
| --- | --- | --- |
| [Device insight](../../addons/android-tv/device-insight) | Android TV、Google TV | 读取硬件、系统、视频能力和设置 |
| [System debloat](../../addons/android-tv/system-debloat) | Android TV、Google TV | 停用不需要的应用，并可恢复 |

开发 Add-on，请参阅 [Add-on 协议](../../sdk/PROTOCOL.md)。

## 安装

系统要求：64 位 Windows 10 或 11，以及支持硬件视频编码的显卡。

1. 从[最新版本](https://github.com/yulunwang/orrery/releases/latest)下载 `OrrerySetup.exe`（6 MB） 并运行。如果出现 SmartScreen 提示，选择**更多信息**，再选择**仍要运行**。
2. 按照向导完成设置。它会安装串流引擎；需要远程连接时，还会安装 Tailscale。
3. 点击**添加设备**，按照对应设备的步骤操作。

> [!TIP]
> 支持已有的 Sunshine、Apollo 和 Vibepollo，已配对的设备会保留。

## 基于

- [Vibepollo](https://github.com/Nonary/Vibepollo)：主机上的串流引擎
- [Moonlight](https://moonlight-stream.org)：各设备上的应用
- [Tailscale](https://tailscale.com)：远程连接

## 安全

Orrery 没有账号，也没有遥测。网络暴露范围、权限和下载验证方法，请参阅 [SECURITY.md](../../SECURITY.md)。

## 参与贡献

欢迎在 [Issues](https://github.com/yulunwang/orrery/issues) 反馈问题和想法，也欢迎通过 PR 提交 Add-on 和翻译。请参阅 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 许可证

[Apache License 2.0](../../LICENSE)
