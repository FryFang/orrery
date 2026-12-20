<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Der PC bleibt, der Desktop reist. Und jeder Bildschirm glänzt wie neu.</b><br>Wo du bist, ist dein Studio. Hinter jedem Bildschirm: dein bester PC und deine KI.</p>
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

Dein Studio PC ist der beste Computer, den du hast. Deine Spiele, deine Arbeit und eine KI wie Claude Code sind dort zu Hause. Schalte den Fernseher im Wohnzimmer, das Tablet auf dem Sofa, den Laptop fürs mobile Arbeiten oder das Handy in deiner Hand ein, und mach dort weiter, wo du aufgehört hast.

Der Studio PC braucht Windows. Die KI darauf kann auch einen Google TV aufräumen, der langsam geworden ist.

<p align="center"><img src="../../docs/images/screens.de.svg" alt="Der Studio PC und sein Bild auf Bildschirmen zu Hause, beim mobilen Arbeiten, in einer anderen Wohnung und auf einem Handy"></p>

## Was du damit machen kannst

| Beispiel | Was passiert |
| --- | --- |
| **Spiel deine PC-Spiele am Fernseher** | Wähle am Fernseher Steam, und deine Spiele öffnen sich im Big-Picture-Modus. Gamepad nehmen und losspielen. |
| **Mach ein Tablet zum Monitor** | Auf den Schreibtisch stellen, ganz ohne Kabel. Ein alter Laptop geht auch. |
| **Lass den schweren Laptop zu Hause** | Nimm einen dünnen Laptop mit und arbeite mit Grafikkarte, Programmen und Dateien des Studio PC. |
| **Lass Freunde mitspielen** | Sie verbinden sich vom Fernseher bei sich zu Hause. Wenn du willst, erlaubst du nur ein Gamepad und lässt den Zugang am Sonntag enden. |
| **Frag, was den Fernseher bremst** | Die KI auf dem Studio PC prüft Arbeitsspeicher, Speicherplatz und Apps und nennt dir die Ursache. |
| **[Schalte Apps ab, die du nie wolltest](#frühjahrsputz-für-deinen-google-tv-mit-claude-code)** | Die KI findet die mitgelieferten Apps auf deinem Google TV, die du nie öffnest, und schaltet sie ab, sobald du zustimmst. Das schafft freien Speicher, und es bleibt nur, was du nutzt. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.de.webp">
  <img src="../../docs/images/home-light.de.webp" alt="Die Geräteliste von Orrery">
</picture>

## Zu Hause oder unterwegs, derselbe PC

Bis zu 4K mit 120 Bildern pro Sekunde und HDR.

- **Zu Hause über dein lokales Netzwerk (LAN).** Per WLAN oder Kabel, und nichts verlässt das Haus.
- **Unterwegs über das Internet.** Verschlüsselt von Tailscale, ohne einen Port am Router zu öffnen.
- **Die Anzeige, die du willst.** Übernimm das Bild des PCs, spiegle es oder füge einen Bildschirm hinzu. Nach dem Trennen ist der Desktop wie zuvor.
- **Rechte für jeden Bildschirm.** Nur sehen, Gamepad, Touch oder volle Kontrolle, auf Wunsch mit Enddatum.
- **Vom Handy aus verwalten.** Sieh jedes Gerät, sperre den PC oder nutze das Handy als Touchpad und Tastatur.
- **Läuft mit dem, was du hast.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS und Linux.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.de.webp">
    <img src="../../docs/images/device-light.de.webp" width="560" alt="Die Seite eines Geräts mit Rechten und Anzeigemodus">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.de.webp">
    <img src="../../docs/images/touchpad-light.de.webp" width="213" alt="Das Handy als Touchpad und Tastatur">
  </picture>
</p>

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

### Wie schnell ist es?

Deine Grafikkarte hat einen eigenen Video-Encoder, der jedes Bild komprimiert und direkt an den Bildschirm schickt. Bei 120 Bildern pro Sekunde hat er dafür 8,3 ms. So lange braucht ein 4K-Bild ungefähr:

| Grafikkarte | Ein 4K-Bild | Gut für |
| --- | --- | --- |
| RTX-40-Serie | 3,4 ms | 4K mit 120 Bildern pro Sekunde |
| RTX 3060 | 4–5 ms | 4K mit 120 Bildern pro Sekunde |
| GTX 1060 | 7–8 ms | 4K mit 60 oder 1440p mit 120 |

Innerhalb einer Generation komprimiert eine kleine Karte fast so schnell wie eine große. Netzwerk und Bildschirm haben ihre eigene Verzögerung. Ist ein Stream langsam, sagt dir Orrery, ob es am PC, am Netzwerk oder am Gerät liegt. Kein Server speichert oder wandelt das Bild unterwegs um.

## Die KI auf deinem PC bringt auch den Fernseher in Ordnung

Claude Code läuft auf dem Studio PC. Du nutzt es dort oder von jedem verbundenen Bildschirm aus. Mit einem Add-on kann es das System eines Geräts ansehen und ändern. Android-Geräte brauchen kein Root. Geändert wird erst etwas, wenn du es genehmigst.

Eine andere KI geht auch, wenn sie das Model Context Protocol (MCP) unterstützt.

### Frühjahrsputz für deinen Google TV mit Claude Code

Viele Fernseher kommen voll mit Dingen, um die du nie gebeten hast: Shops, Demos, Testversionen. Sie starten von selbst und belegen den knappen Arbeitsspeicher. Verbinde den Fernseher und sag einen Satz:

> Hilf mir, meinen Fernseher mit Orrery aufzuräumen.

Oder wähle in Orrery **Deiner KI übergeben**.

1. **Sie sieht sich den Fernseher an.** Arbeitsspeicher, Speicherplatz und jede installierte App.
2. **Sie fragt, was du nutzt.** Was du nutzt, bleibt. Bei allem anderen erklärt sie, was die App tut und was dir fehlen würde.
3. **Du genehmigst die Liste.** Höchstens 10 Apps auf einmal, jede mit Namen.
4. **Sie prüft, ob noch alles läuft.** Startbildschirm, Tastatur und Streaming müssen funktionieren, bevor es weitergeht.

Am Ende hast du mehr freien Speicher und nur die Apps, die du gewählt hast. Die anderen sind abgeschaltet, nicht gelöscht. Du kannst jede davon zurückholen.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.de.webp">
    <img src="../../docs/images/addons-light.de.webp" width="720" alt="Der Bericht eines Fernsehers mit wenig freiem Speicher und das Add-on, das ihn aufräumt">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.de.webp">
    <img src="../../docs/images/approve-light.de.webp" width="720" alt="Eine Änderung, die die KI anfragt, wartet auf Genehmigung">
  </picture>
</p>

### Add-ons

| Add-on | Plattform | Zweck |
| --- | --- | --- |
| [Fernseher-Bericht](../../addons/android-tv/device-insight) | Android TV, Google TV | Liest Hardware, Software, Videofähigkeiten und Einstellungen aus |
| [Fernseher aufräumen](../../addons/android-tv/system-debloat) | Android TV, Google TV | Schaltet nicht benötigte Apps ab und wieder ein |

Wie du selbst eines entwickelst, steht im [Add-on-Protokoll](../../sdk/PROTOCOL.md).

## So funktioniert es

Du öffnest nur Orrery. Es installiert die Teile auf dem Studio PC, bietet ihre Updates an und führt dich durch jedes Gerät.

<p align="center"><img src="../../docs/images/parts.de.svg" alt="Orrery auf dem Studio PC verbindet die Streaming-Engine, deine KI, das lokale Netzwerk, Tailscale und die Moonlight-App auf jedem Gerät"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), die Streaming-Engine auf dem PC
- [Moonlight](https://moonlight-stream.org), die App auf jedem Gerät
- [Tailscale](https://tailscale.com), die Verbindung aus der Ferne

## Installation

Voraussetzungen: Windows 10 oder 11 (64 Bit) und eine Grafikkarte mit Hardware-Videoencoder.

1. Lade `OrrerySetup.exe` (6 MB) aus dem [neuesten Release](https://github.com/yulunwang/orrery/releases/latest) herunter und führe sie aus. Erscheint SmartScreen, wähle **Weitere Informationen** und dann **Trotzdem ausführen**.
2. Folge der Einrichtung. Sie installiert die Streaming-Engine und, wenn du Fernzugriff möchtest, Tailscale.
3. Wähle **Gerät hinzufügen** und folge den Schritten für dein Gerät.

> [!TIP]
> Vorhandene Installationen von Sunshine, Apollo und Vibepollo werden unterstützt, gekoppelte Geräte bleiben erhalten.

## Sicherheit

Orrery hat kein Konto und keine Telemetrie. Erreichbarkeit im Netzwerk, Rechte und die Überprüfung eines Downloads beschreibt [SECURITY.md](../../SECURITY.md).

## Mitmachen

Fehlermeldungen und Ideen sind in den [Issues](https://github.com/yulunwang/orrery/issues) willkommen, Add-ons und Übersetzungen als Pull Request. Siehe [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Lizenz

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/yulunwang/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Wenn Orrery dir hilft, hilft ein Stern auf GitHub anderen, es zu finden.</p>
