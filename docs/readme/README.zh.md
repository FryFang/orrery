<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>电脑在家，桌面随行。所到之屏，焕然一新。</b><br>人在哪里，Studio 就在哪里。每块屏幕背后，都是你最强的电脑和 AI。</p>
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

Studio PC 就是你最好的那台电脑，游戏、工作、文件，还有 Claude Code 这样的 AI，都在上面。客厅的电视、沙发上的平板、远程办公的笔记本、手里的手机，打开就能接着用。

Studio PC 需要是 Windows 电脑。Google TV 用久了变卡，也可以让电脑上的 AI 帮忙清理。

<p align="center"><img src="../../docs/images/screens.zh.svg" alt="Studio PC，画面出现在家里、另一个家、手机和远程办公用的电脑上"></p>

## 能用来做什么

| 例子 | 效果 |
| --- | --- |
| **在电视上玩电脑里的游戏** | 在电视上选 Steam，游戏库就会以大屏幕模式打开，拿起手柄就能玩。 |
| **平板当第二块显示器** | 放在桌边就能用，不用接线。旧笔记本也行。 |
| **出门不用背重电脑** | 带台轻薄本就行，显卡、软件、文件都用家里 Studio PC 上的。 |
| **让朋友也来玩** | 朋友在自己家的电视上就能连进来。可以只让对方用手柄，再设成周日到期。 |
| **电视卡，先问问 AI** | Studio PC 上的 AI 会查电视的内存、存储和应用，告诉你卡在哪儿。 |
| **[关掉电视自带的那堆应用](#用-claude-code-给-google-tv-做一次大扫除)** | AI 会找出 Google TV 上那些你从来不开的自带应用，你同意了它才关。内存空出来，只剩你要用的。 |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.zh.webp">
  <img src="../../docs/images/home-light.zh.webp" alt="Orrery 的设备列表">
</picture>

## 在家、在外面，用的都是同一台电脑

最高 4K 120 帧，支持 HDR。

- **在家，走局域网**：Wi-Fi 或网线都行，画面不出家门。
- **在外面，走互联网**：由 Tailscale 加密，不用在路由器上开端口。
- **三种显示方式**：只用这块屏幕、和电脑一样，或者多一块屏幕。断开后，电脑的屏幕会恢复原样。
- **每台设备单独设权限**：只看画面、用手柄、能点按，或者完全控制，还能设到期时间。
- **用手机就能管**：看有哪些设备连着，锁定电脑，或者把手机当触控板和键盘。
- **你手上的设备大多能用**：Android TV、Google TV、Apple TV、iOS、Android、Windows、macOS 和 Linux。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.zh.webp">
    <img src="../../docs/images/device-light.zh.webp" width="560" alt="设备页面：权限和显示方式">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.zh.webp">
    <img src="../../docs/images/touchpad-light.zh.webp" width="213" alt="手机当触控板和键盘">
  </picture>
</p>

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

### 速度怎么样

显卡里有专门压缩视频的硬件，每一帧压好就直接发给屏幕。要跑 120 帧，每帧最多只有 8.3 毫秒。压一帧 4K 画面大约要：

| 显卡 | 压缩一帧 4K | 适合 |
| --- | --- | --- |
| RTX 40 系列 | 3.4 毫秒 | 4K 120 帧 |
| RTX 3060 | 4–5 毫秒 | 4K 120 帧 |
| GTX 1060 | 7–8 毫秒 | 4K 60 帧或 1440p 120 帧 |

同一代的显卡，低端和高端在这件事上差不多快。网络和屏幕也会有一点延迟。要是卡了，Orrery 会告诉你是电脑、网络还是设备的问题。画面传输途中不会被任何服务器保存或转码。

## 电脑上的 AI，也能帮你收拾电视

Claude Code 装在 Studio PC 上，坐在电脑前能用，在任何一块连着的屏幕上也能用。装了 Add-on，它就能查看设备的系统，也能动手改。安卓设备不用 root。每次改动都要你先批准。

也可以换成别的 AI，只要它支持 MCP（Model Context Protocol）。

### 用 Claude Code 给 Google TV 做一次大扫除

很多电视买回来就带着一堆你没要过的东西：各种商店、演示程序、试用软件。它们会自己启动，把本来就不大的内存占满。连上电视，跟 AI 说一句：

> 请用 Orrery 帮我清理电视。

也可以在 Orrery 里点「交给你的 AI」。

1. **先看看电视的情况**：内存和存储还剩多少，装了哪些应用。
2. **问你平时用什么**：你在用的都留着。其他的，它会告诉你是干什么的，关了会少什么。
3. **你批准了才关**：一次最多 10 个，每个都写明名字。
4. **关完检查一遍**：主屏幕、键盘和串流都正常，才会接着关下一批。

最后电视上只剩你自己选的应用，内存也宽裕了。其他的只是关掉，没有删，想用哪个随时能开回来。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.zh.webp">
    <img src="../../docs/images/addons-light.zh.webp" width="720" alt="一台内存所剩不多的电视的报告，以及清理它的 Add-on">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.zh.webp">
    <img src="../../docs/images/approve-light.zh.webp" width="720" alt="AI 申请的一项修改，等待批准">
  </picture>
</p>

### Add-on

| Add-on | 平台 | 用途 |
| --- | --- | --- |
| [电视报告](../../addons/android-tv/device-insight) | Android TV、Google TV | 读取硬件、软件、视频能力和设置 |
| [清理电视](../../addons/android-tv/system-debloat) | Android TV、Google TV | 关闭不需要的应用，也能恢复 |

想为任何平台开发一个，请看 [Add-on 协议](../../sdk/PROTOCOL.md)。

## 它是怎么工作的

平时只用打开 Orrery。要用到的软件，它会在 Studio PC 上装好，有新版会提醒你，添加设备时也会一步步教你。

<p align="center"><img src="../../docs/images/parts.zh.svg" alt="Studio PC 上的 Orrery 把串流引擎、你的 AI、局域网、Tailscale 和每台设备上的 Moonlight 串在一起"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo)：Studio PC 上的串流引擎
- [Moonlight](https://moonlight-stream.org)：每台设备上的应用
- [Tailscale](https://tailscale.com)：从其他地方连接

## 安装

系统要求：64 位 Windows 10 或 11，以及支持硬件视频编码的显卡。

1. 从[最新版本](https://github.com/yulunwang/orrery/releases/latest)下载 `OrrerySetup.exe`（6 MB） 并运行。如果出现 SmartScreen 提示，选择**更多信息**，再选择**仍要运行**。
2. 按照向导完成设置。它会安装串流引擎；需要远程连接时，还会安装 Tailscale。
3. 点击**添加设备**，按照对应设备的步骤操作。

> [!TIP]
> 支持已有的 Sunshine、Apollo 和 Vibepollo，已配对的设备会保留。

## 安全

Orrery 没有账号，也没有遥测。网络暴露范围、权限和下载验证方法，请参阅 [SECURITY.md](../../SECURITY.md)。

## 参与贡献

欢迎在 [Issues](https://github.com/yulunwang/orrery/issues) 反馈问题和想法，也欢迎通过 PR 提交 Add-on 和翻译。请参阅 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 许可证

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/yulunwang/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>如果 Orrery 帮到了你，点个星标能让更多人找到它。</p>
