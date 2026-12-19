<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Verbinde alle Bildschirme mit deinem PC. Lass KI sie verwalten.</b></p>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <b>Deutsch</b> ·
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

Orrery verbindet Fernseher, Handys, Tablets und Computer mit einem Windows-PC, im lokalen Netzwerk oder aus der Ferne. Mit diesem PC als Basis kann eine KI die Systeme der verbundenen Geräte direkt auslesen und ändern.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.png">
  <img src="../../docs/images/home-light.png" alt="Die Geräteliste von Orrery">
</picture>

## Funktionen

### Lokale und entfernte Bildschirme verbinden

- **Lokal oder aus der Ferne.** Im selben Netzwerk verbindet sich ein Gerät direkt, von überall sonst verschlüsselt über Tailscale. Ohne Portweiterleitung.
- **Hohe Qualität.** Bis zu 4K mit 120 Bildern pro Sekunde und HDR, auf Android TV, Apple TV, iOS, Android, Windows, macOS und Linux.
- **Anzeigemodi.** Ein Gerät kann die Bildschirme des PCs ersetzen, spiegeln oder erweitern. Danach wird die Anordnung des PCs wiederhergestellt.
- **Rechte pro Gerät.** Nur ansehen, Gamepad, Touch oder volle Steuerung.
- **Verwaltung aus der Ferne.** Steuere Orrery am PC oder vom Handy aus und trenne und sperre alle Geräte auf einmal. Eine eingebaute Diagnose zeigt, woher ein langsamer Stream kommt. Das Handy kann auch Touchpad und Tastatur des PCs sein.

<details>
<summary>Die Rechte im Einzelnen</summary>

| Rechte | Ansehen und Apps öffnen | Gamepad | Touch und Maus | Tastatur |
| --- | :-: | :-: | :-: | :-: |
| Nur sehen | ✓ | – | – | – |
| Sehen und Gamepad | ✓ | ✓ | – | – |
| Sehen und tippen | ✓ | – | ✓ | – |
| Volle Kontrolle | ✓ | ✓ | ✓ | ✓ |

Zwischenablage, Dateiübertragung und Serverbefehle sind mit keinem Recht möglich.

</details>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.png">
    <img src="../../docs/images/device-light.png" width="720" alt="Die Seite eines Geräts mit Rechten und Anzeigemodus">
  </picture>
</p>

### Geräte mit KI steuern

Über Add-ons erhält die KI auf deinem PC direkten Zugriff auf die Systeme deiner Geräte. Sie liest den Zustand eines Geräts aus, schlägt Änderungen vor und führt sie durch.

- **Mit deiner KI.** Claude Code oder jeder Client für das Model Context Protocol (MCP).
- **Du genehmigst jede Änderung.** Orrery zeigt genau, was ausgeführt wird. Ohne deine Zustimmung ändert sich nichts.
- **Erweiterbar.** Jedes Add-on gibt der KI neue Fähigkeiten für eine Plattform.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.png">
    <img src="../../docs/images/approve-light.png" width="720" alt="Eine Änderung, die die KI anfragt, wartet auf Genehmigung">
  </picture>
</p>

| Add-on | Plattform | Zweck |
| --- | --- | --- |
| [Device insight](../../addons/android-tv/device-insight) | Android TV, Google TV | Liest Hardware, Software, Videofähigkeiten und Einstellungen aus |
| [System debloat](../../addons/android-tv/system-debloat) | Android TV, Google TV | Schaltet nicht benötigte Apps ab und wieder ein |

Wie du selbst eines entwickelst, steht im [Add-on-Protokoll](../../sdk/PROTOCOL.md).

## Installation

Voraussetzungen: Windows 10 oder 11 (64 Bit) und eine Grafikkarte mit Hardware-Videoencoder.

1. Lade `OrrerySetup.exe` (6 MB) aus dem [neuesten Release](https://github.com/yulunwang/orrery/releases/latest) herunter und führe sie aus. Erscheint SmartScreen, wähle **Weitere Informationen** und dann **Trotzdem ausführen**.
2. Folge der Einrichtung. Sie installiert die Streaming-Engine und, wenn du Fernzugriff möchtest, Tailscale.
3. Wähle **Gerät hinzufügen** und folge den Schritten für dein Gerät.

> [!TIP]
> Vorhandene Installationen von Sunshine, Apollo und Vibepollo werden unterstützt, gekoppelte Geräte bleiben erhalten.

## Grundlage

- [Vibepollo](https://github.com/Nonary/Vibepollo), die Streaming-Engine auf dem PC
- [Moonlight](https://moonlight-stream.org), die App auf jedem Gerät
- [Tailscale](https://tailscale.com), die Verbindung aus der Ferne

## Sicherheit

Orrery hat kein Konto und keine Telemetrie. Erreichbarkeit im Netzwerk, Rechte und die Überprüfung eines Downloads beschreibt [SECURITY.md](../../SECURITY.md).

## Mitmachen

Fehlermeldungen und Ideen sind in den [Issues](https://github.com/yulunwang/orrery/issues) willkommen, Add-ons und Übersetzungen als Pull Request. Siehe [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Lizenz

[Apache License 2.0](../../LICENSE)
