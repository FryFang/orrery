<p align="center"><img src="docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Your PC stays home. Your desktop roams. Every screen it meets, made new.</b><br>Your Studio goes where you go. Behind every screen, your best PC and your AI.</p>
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

Your Studio PC is the best computer you own. Your games, your work and an AI such as Claude Code all live there. Turn on the living room TV, the tablet on the couch, the laptop you work on remotely or the phone in your hand, and pick up where you left off.

The Studio PC has to run Windows. Its AI can also clean up a Google TV that has become slow.

<p align="center"><img src="docs/images/screens.svg" alt="The Studio PC, with its picture on screens at home, for remote work, in another home and on a phone"></p>

## What you can do with it

| Example | What happens |
| --- | --- |
| **Play your PC games on the TV** | Pick Steam on the TV, and your library opens in Big Picture mode. Grab a gamepad and play. |
| **Use a tablet as a second monitor** | Put it next to your monitor, no cable needed. An old laptop works too. |
| **Leave the heavy laptop at home** | Take a thin one, and use the graphics card, programs and files of your Studio PC. |
| **Let a friend play too** | They can connect from their own TV. You can allow just a gamepad, and have it end on Sunday. |
| **Find out why your TV is slow** | Ask the AI on your Studio PC. It checks the TV's memory, storage and apps, and tells you what's wrong. |
| **[Turn off the apps you never asked for](#spring-clean-your-google-tv-with-claude-code)** | The AI finds the preinstalled apps on your Google TV that you never open. If you agree, it turns them off, which frees up memory. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/home-dark.webp">
  <img src="docs/images/home-light.webp" alt="Orrery's list of devices">
</picture>

## The same PC, at home and away

Up to 4K at 120 frames per second, with HDR.

- **At home, over your local network (LAN).** Wi-Fi or cable, and the picture never leaves the house.
- **Away, over the internet.** Encrypted by Tailscale, with no open ports on your router.
- **Three ways to show the PC.** Use only this screen, show the same as the PC, or add one more screen. When you disconnect, the PC's screens go back to the way they were.
- **Permissions for each device.** View only, gamepad, touch or full control, with an end date if you like.
- **Manage it from your phone.** See what's connected, lock the PC, or use the phone as a touchpad and keyboard.
- **Works with what you have.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS and Linux.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/device-dark.webp">
    <img src="docs/images/device-light.webp" width="560" alt="A device's page, with its permissions and display mode">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/touchpad-dark.webp">
    <img src="docs/images/touchpad-light.webp" width="213" alt="The phone as a touchpad and keyboard">
  </picture>
</p>

<details>
<summary>Permissions in detail</summary>

| Role | Watch and open apps | Gamepad | Touch and mouse | Keyboard |
| --- | :-: | :-: | :-: | :-: |
| View only | ✓ | – | – | – |
| View and use a gamepad | ✓ | ✓ | – | – |
| View and tap | ✓ | – | ✓ | – |
| Full control | ✓ | ✓ | ✓ | ✓ |

No role can use the clipboard, transfer files or run server commands.

</details>

### How fast is it?

Your graphics card has a dedicated video encoder. It compresses each frame, which then goes straight to the screen. At 120 frames per second, there are 8.3 ms for each one. A 4K frame takes about:

| Graphics card | One 4K frame | Good for |
| --- | --- | --- |
| RTX 40 series | 3.4 ms | 4K at 120 frames per second |
| RTX 3060 | 4–5 ms | 4K at 120 frames per second |
| GTX 1060 | 7–8 ms | 4K at 60 or 1440p at 120 |

Cheaper cards are about as fast at this as expensive ones of the same generation. The network and the screen add a little delay too. If the picture stutters, Orrery tells you whether it's the PC, the network or the device. The picture isn't stored or converted by any server on the way.

## The AI on your PC can clean up your TV, too

Claude Code runs on your Studio PC. Talk to it there, or from any screen you've connected. With an add-on, it can look into a device's system and change things. Android devices don't need root, and nothing changes until you approve it.

You can use another AI too, as long as it supports MCP (Model Context Protocol).

### Spring-clean your Google TV with Claude Code

Many TVs come loaded with things you never asked for: stores, demos, trial apps. They start on their own and eat up what little memory there is. Connect your TV, then tell the AI:

> Help me clear out my TV with Orrery.

You can also choose **Hand it to your AI** in Orrery.

1. **It checks the TV.** How much memory and storage is left, and which apps are installed.
2. **It asks what you use.** Whatever you use stays. For the rest, it explains what each app does and what you'd lose without it.
3. **You approve the list.** Up to 10 apps at a time, each listed by name.
4. **It checks that everything still works.** The home screen, the keyboard and streaming all have to work before it starts the next batch.

When it's done, you have more free memory and only the apps you picked. The rest are turned off, not deleted, so you can always bring them back.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/addons-dark.webp">
    <img src="docs/images/addons-light.webp" width="720" alt="A TV's report with little free memory, and the add-on that clears it out">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/approve-dark.webp">
    <img src="docs/images/approve-light.webp" width="720" alt="A change that the AI asks for, waiting for approval">
  </picture>
</p>

### Add-ons

| Add-on | Platform | Purpose |
| --- | --- | --- |
| [TV report](addons/android-tv/device-insight) | Android TV, Google TV | Reads the TV's hardware, software, video formats and settings |
| [Clear out a TV](addons/android-tv/system-debloat) | Android TV, Google TV | Turns off apps you don't need, and can turn them back on |

To build one for any platform, see the [add-on protocol](sdk/PROTOCOL.md).

## How it works

Orrery is the only app you need to open on the Studio PC. It installs everything else it needs, tells you about updates, and walks you through adding each device.

<p align="center"><img src="docs/images/parts.svg" alt="Orrery on the Studio PC joins the streaming engine, your AI, the local network, Tailscale and the Moonlight app on each device"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), the streaming engine on the Studio PC
- [Moonlight](https://moonlight-stream.org), the app on each device
- [Tailscale](https://tailscale.com), the connection from anywhere else

## Installation

Requirements: Windows 10 or 11 (64-bit) and a graphics card with a hardware video encoder.

1. Download `OrrerySetup.exe` (6 MB) from the [latest release](https://github.com/yulunwang/orrery/releases/latest) and run it. If SmartScreen appears, choose **More info**, then **Run anyway**.
2. Follow the setup. It installs the streaming engine, and Tailscale if you want remote access.
3. Choose **Add a device** and follow the steps for your device.

> [!TIP]
> Existing Sunshine, Apollo and Vibepollo installations are supported, and paired devices are kept.

## Security

Orrery has no account and no telemetry. Network exposure, permissions and how to verify a download are described in [SECURITY.md](SECURITY.md).

## Contributing

Bug reports and ideas are welcome in the [issues](https://github.com/yulunwang/orrery/issues), add-ons and translations as pull requests. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache License 2.0](LICENSE)

<p align="center"><a href="https://github.com/yulunwang/orrery"><img src="docs/images/star.svg" width="44" alt=""></a><br>If Orrery helps you, a star on GitHub helps others find it.</p>
