<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>一台主机，每一块屏幕。还有一个替你打理它们的 AI。</b></p>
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

把性能留在一台 Studio PC 上，把画面送到任何地方：客厅的电视、沙发上的平板、远程办公用的笔记本、手里的手机。就像接了一根 HDMI 线，只是这根线能穿过墙，也能穿过城市。

Studio PC 就是你那台最强的 Windows 电脑。上面的 AI 还能照看它连接的设备，比如让一台越用越卡的 Google TV 重新变得轻快。

<p align="center"><img src="../../docs/images/screens.zh.svg" alt="Studio PC，画面出现在家里、另一个家、手机和远程办公用的电脑上"></p>

## 能用来做什么

| 例子 | 效果 |
| --- | --- |
| **电视就是你的游戏机** | 在电视上选 Steam，Studio PC 里的游戏库就以大屏幕模式打开，拿起手柄就能玩。电视上只要装一个免费的 Moonlight。 |
| **平板就是第二块显示器** | 放在桌边就能用，不用接线。旧笔记本也行。 |
| **轻装出门** | 带一台轻薄本，用的是 Studio PC 的显卡、软件和文件。 |
| **叫上朋友** | 朋友家的电视也能连进来。只给手柄权限，周日自动到期。 |
| **问一句，就知道电视为什么卡** | Studio PC 上的 AI 检查它的内存、存储和应用，直接告诉你原因。 |
| **[让 Google TV 重新听你的](#用-claude-code-给-google-tv-做一次大扫除)** | AI 找出你从来不开的自带应用，等你同意后关掉。桌面清爽，内存空出来，这台安卓电视上只留你要用的。 |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.webp">
  <img src="../../docs/images/home-light.webp" alt="Orrery 的设备列表">
</picture>

## 家里家外，都是同一台主机

最高 4K 120 帧，支持 HDR。

- **在家，走局域网**：Wi-Fi 或网线都行，画面不出家门。
- **出门，走互联网**：由 Tailscale 全程加密，路由器不用开任何端口。
- **显示方式随你选**：接管主机画面、同步显示，或者多出一块屏幕。断开后，主机的桌面恢复原样。
- **权限按屏幕给**：只看、手柄、触控或完全控制，还能设到期时间。
- **手机随时接管**：查看每台设备，锁定主机，或者直接当触控板和键盘。
- **你手上的设备大多能用**：Android TV、Google TV、Apple TV、iOS、Android、Windows、macOS 和 Linux。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.webp">
    <img src="../../docs/images/device-light.webp" width="560" alt="设备页面：权限和显示方式">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.webp">
    <img src="../../docs/images/touchpad-light.webp" width="213" alt="手机当触控板和键盘">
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

### 有多快

显卡里有专门的视频编码器，压缩好每一帧就直接送到屏幕上。120 帧时，每一帧有 8.3 毫秒可用。压缩一帧 4K 画面，大约需要：

| 显卡 | 压缩一帧 4K | 适合 |
| --- | --- | --- |
| RTX 40 系列 | 3.4 毫秒 | 4K 120 帧 |
| RTX 3060 | 4–5 毫秒 | 4K 120 帧 |
| GTX 1060 | 7–8 毫秒 | 4K 60 帧或 1440p 120 帧 |

同一代显卡，入门型号和旗舰的编码速度差不多。网络和屏幕还会带来各自的延迟。串流变慢时，Orrery 会告诉你问题出在主机、网络还是设备。画面中途不经过任何存储或转换它的服务器。

## Studio PC 上的 AI，也能照看你的设备

Claude Code 运行在 Studio PC 上。坐在电脑前，或者从任何一块连接的屏幕上，都能跟它说话。有了 Add-on，它能看懂设备的系统，也能动手调整。安卓足够开放，不需要 root。每一处改动，都等你点头。

也可以换成别的 AI，只要它支持 MCP（Model Context Protocol）。

### 用 Claude Code 给 Google TV 做一次大扫除

很多电视一买回来就装满了你没要过的东西：商店、演示、试用软件。它们自己启动，占着本来就不多的内存。连上电视，说一句话：

> 请用 Orrery 帮我清理电视。

也可以在 Orrery 里点「交给你的 AI」。

1. **先摸清情况**：看内存、存储和装了哪些应用。
2. **问你平时用什么**：你用的，一个不动。其余的，先讲清楚是什么、关掉会少什么。
3. **你点头才动手**：一次最多 10 个，名单列得清清楚楚。
4. **每一轮都检查**：主屏幕、键盘和 Moonlight 都正常，才继续下一轮。

最后留下的，是清爽的桌面、空出来的内存，和你自己选的应用。其余的只是关闭，没有删除，想要哪个随时能恢复。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.webp">
    <img src="../../docs/images/addons-light.webp" width="720" alt="一台内存所剩不多的电视的报告，以及清理它的 Add-on">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.webp">
    <img src="../../docs/images/approve-light.webp" width="720" alt="AI 申请的一项修改，等待批准">
  </picture>
</p>

### Add-on

| Add-on | 平台 | 用途 |
| --- | --- | --- |
| [电视报告](../../addons/android-tv/device-insight) | Android TV、Google TV | 读取硬件、软件、视频能力和设置 |
| [清理电视](../../addons/android-tv/system-debloat) | Android TV、Google TV | 关闭不需要的应用，也能恢复 |

想为任何平台开发一个，请看 [Add-on 协议](../../sdk/PROTOCOL.md)。

## 背后的结构

你只需要打开 Orrery。它在 Studio PC 上装好各个部分，有新版时提供更新，再一步步带你连上每台设备。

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
