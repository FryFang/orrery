<p align="center"><img src="docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Connect every screen to your PC. Let AI manage them.</b></p>
<p align="center">
  <b>English</b> ·
  <a href="docs/readme/README.zh.md">简体中文</a> ·
  <a href="docs/readme/README.zh-tw.md">繁體中文</a> ·
  <a href="docs/readme/README.ja.md">日本語</a> ·
  <a href="docs/readme/README.ko.md">한국어</a> ·
  <a href="docs/readme/README.de.md">Deutsch</a> ·
  <a href="docs/readme/README.es.md">Español</a> ·
  <a href="docs/readme/README.fr.md">Français</a> ·
  <a href="docs/readme/README.pt.md">Português</a>
</p>
<p align="center">
  <a href="https://github.com/yulunwang/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/yulunwang/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/yulunwang/orrery/actions/workflows/ci.yml"><img src="https://github.com/yulunwang/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

Orrery connects your TVs, phones, tablets and computers to one Windows PC, on the local network or remotely. With that PC as its base, an AI can read and change the systems of the connected devices directly.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/home-dark.png">
  <img src="docs/images/home-light.png" alt="Orrery's list of devices">
</picture>

## Features

### Connect local and remote screens

- **Local or remote.** A device connects directly on the same network, and through an encrypted Tailscale connection from anywhere else. No port forwarding.
- **High quality.** Up to 4K at 120 frames per second, with HDR, on Android TV, Apple TV, iOS, Android, Windows, macOS and Linux.
- **Display modes.** A device can replace the PC's screens, mirror them, or extend them. The PC's own layout is restored afterwards.
- **Permissions per device.** View only, gamepad, touch, or full control.
- **Remote management.** Control Orrery from the PC or from your phone, and disconnect and lock all devices at once. Built-in diagnostics show where a slow stream comes from. The phone can also be the PC's touchpad and keyboard.

<details>
<summary>Permissions in detail</summary>

| Role | Watch and open apps | Gamepad | Touch and mouse | Keyboard |
| --- | :-: | :-: | :-: | :-: |
| Only see | ✓ | – | – | – |
| See and use a gamepad | ✓ | ✓ | – | – |
| See and tap | ✓ | – | ✓ | – |
| Full control | ✓ | ✓ | ✓ | ✓ |

No role can use the clipboard, transfer files or run server commands.

</details>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/device-dark.png">
    <img src="docs/images/device-light.png" width="720" alt="A device's page, with its permissions and display mode">
  </picture>
</p>

### Control devices with AI

The AI on your PC gets direct access to the systems of your devices through add-ons. It reads the state of a device, suggests changes, and carries them out.

- **Works with your AI.** Claude Code, or any client of the Model Context Protocol (MCP).
- **You approve every change.** Orrery shows exactly what will run. Nothing is changed before you agree.
- **Extensible.** Each add-on gives the AI new abilities for a platform.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/approve-dark.png">
    <img src="docs/images/approve-light.png" width="720" alt="A change that the AI asks for, waiting for approval">
  </picture>
</p>

| Add-on | Platform | Purpose |
| --- | --- | --- |
| [Device insight](addons/android-tv/device-insight) | Android TV, Google TV | Reads hardware, software, video abilities and settings |
| [System debloat](addons/android-tv/system-debloat) | Android TV, Google TV | Turns off apps that are not needed, and restores them |

To build one, see the [add-on protocol](sdk/PROTOCOL.md).

## Installation

Requirements: Windows 10 or 11 (64-bit) and a graphics card with a hardware video encoder.

1. Download `OrrerySetup.exe` (6 MB) from the [latest release](https://github.com/yulunwang/orrery/releases/latest) and run it. If SmartScreen appears, choose **More info**, then **Run anyway**.
2. Follow the setup. It installs the streaming engine, and Tailscale if you want remote access.
3. Choose **Add a device** and follow the steps for your device.

> [!TIP]
> Existing Sunshine, Apollo and Vibepollo installations are supported, and paired devices are kept.

## Built on

- [Vibepollo](https://github.com/Nonary/Vibepollo), the streaming engine on the PC
- [Moonlight](https://moonlight-stream.org), the app on each device
- [Tailscale](https://tailscale.com), the remote connection

## Security

Orrery has no account and no telemetry. Network exposure, permissions and how to verify a download are described in [SECURITY.md](SECURITY.md).

## Contributing

Bug reports and ideas are welcome in the [issues](https://github.com/yulunwang/orrery/issues), add-ons and translations as pull requests. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache License 2.0](LICENSE)
