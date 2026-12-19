<p align="center"><img src="docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>One PC. Every screen. And an AI that looks after them.</b></p>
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

Keep the power in one Studio PC and send its picture anywhere: the TV in the living room, the tablet on the couch, the laptop you work on remotely, the phone in your hand. Think of an HDMI cable that runs through walls and across cities.

The Studio PC is your most powerful Windows computer. The AI on it can also look after the devices it connects to, such as a Google TV that has grown slow.

<p align="center"><img src="docs/images/screens.svg" alt="The Studio PC, with its picture on screens at home, for remote work, in another home and on a phone"></p>

## What you can do with it

| Example | What happens |
| --- | --- |
| **Turn the TV into a game console** | Choose Steam on the TV, and the games on your Studio PC open in Big Picture mode. Pick up a gamepad and play. The TV needs only the free Moonlight app. |
| **Turn a tablet into a monitor** | Put it on your desk, no cable needed. An old laptop works too. |
| **Travel light** | Carry a thin laptop, and work with the graphics card, programs and files of the Studio PC. |
| **Invite a friend** | The TV at a friend's home can join in. Hand out a gamepad, and let the access end on Sunday. |
| **Ask what slows down your TV** | The AI on the Studio PC checks its memory, storage and apps, and tells you the cause. |
| **[Make your Google TV yours again](#spring-clean-your-google-tv-with-claude-code)** | The AI finds the bundled apps you never open and turns them off once you agree. You get a clean home screen, free memory, and an Android TV with only what you use. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/home-dark.webp">
  <img src="docs/images/home-light.webp" alt="Orrery's list of devices">
</picture>

## At home or away, the same PC

Up to 4K at 120 frames per second, with HDR.

- **At home, over your local network (LAN).** Wi-Fi or cable, and nothing leaves the house.
- **Away, over the internet.** Encrypted by Tailscale, without opening a port on your router.
- **The display you want.** Take over the PC's picture, mirror it, or add one more screen. When you disconnect, the PC's desktop is as it was.
- **Rights for each screen.** View only, gamepad, touch or full control, with an end date if you like.
- **Your phone is in charge.** See every device, lock the PC, or use the phone as a touchpad and keyboard.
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
| Only see | ✓ | – | – | – |
| See and use a gamepad | ✓ | ✓ | – | – |
| See and tap | ✓ | – | ✓ | – |
| Full control | ✓ | ✓ | ✓ | ✓ |

No role can use the clipboard, transfer files or run server commands.

</details>

### How fast is it?

Your graphics card has a video encoder of its own, which compresses each frame and sends it straight to the screen. At 120 frames per second it has 8.3 ms for each. A 4K frame takes about:

| Graphics card | One 4K frame | Good for |
| --- | --- | --- |
| RTX 40 series | 3.4 ms | 4K at 120 frames per second |
| RTX 3060 | 4–5 ms | 4K at 120 frames per second |
| GTX 1060 | 7–8 ms | 4K at 60 or 1440p at 120 |

Within a generation, a small card encodes about as fast as a big one. The network and the screen add their own delay. When a stream is slow, Orrery tells you whether it is the PC, the network or the device. No server stores or converts the picture on the way.

## The AI on the Studio PC looks after your devices too

Claude Code runs on the Studio PC. Talk to it there, or from any connected screen. Add-ons let it understand and adjust a device's system. Android is open enough for this, with no need to root anything. Every change waits for your yes.

Another AI works too, as long as it supports the Model Context Protocol (MCP).

### Spring-clean your Google TV with Claude Code

Many TVs come full of things you never asked for: shops, demos, trial apps. They start by themselves and take up the little memory there is. Connect the TV and say one sentence:

> Help me clear out my TV with Orrery.

or choose **Hand it to your AI** in Orrery.

1. **It takes stock.** Memory, storage and every installed app.
2. **It asks what you use.** What you use stays. For the rest, it explains what each app does and what you would lose.
3. **You say yes.** At most 10 apps at a time, each listed by name.
4. **It makes sure all is well.** The home screen, the keyboard and Moonlight still have to work before it goes on.

What remains is a clean home screen, free memory and the apps you chose. The others are turned off, not deleted, so any of them can come back.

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
| [TV report](addons/android-tv/device-insight) | Android TV, Google TV | Reads hardware, software, video abilities and settings |
| [Clear out a TV](addons/android-tv/system-debloat) | Android TV, Google TV | Turns off apps that are not needed, and restores them |

To build one for any platform, see the [add-on protocol](sdk/PROTOCOL.md).

## What is behind it

You only open Orrery. It installs the parts on the Studio PC, offers their updates, and walks you through each device.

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
