<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Ein PC. Jeder Bildschirm. Und eine KI, die sich darum kümmert.</b></p>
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

Lass die Leistung in einem Studio PC und schick sein Bild überallhin: auf den Fernseher im Wohnzimmer, das Tablet auf dem Sofa, den Laptop fürs mobile Arbeiten, das Handy in deiner Hand. Wie ein HDMI-Kabel, das durch Wände und quer durch Städte reicht.

Der Studio PC ist dein stärkster Windows-Computer. Die KI darauf kümmert sich auch um die Geräte, mit denen er verbunden ist, etwa um einen Google TV, der langsam geworden ist.

<p align="center"><img src="../../docs/images/screens.de.svg" alt="Der Studio PC und sein Bild auf Bildschirmen zu Hause, beim mobilen Arbeiten, in einer anderen Wohnung und auf einem Handy"></p>

## Was du damit machen kannst

| Beispiel | Was passiert |
| --- | --- |
| **Mach den Fernseher zur Spielkonsole** | Wähle am Fernseher Steam, und die Spiele auf deinem Studio PC öffnen sich im Big-Picture-Modus. Gamepad nehmen und losspielen. Der Fernseher braucht nur die kostenlose App Moonlight. |
| **Mach ein Tablet zum Monitor** | Auf den Schreibtisch stellen, ganz ohne Kabel. Ein alter Laptop geht auch. |
| **Mit leichtem Gepäck** | Nimm einen dünnen Laptop mit und arbeite mit Grafikkarte, Programmen und Dateien des Studio PC. |
| **Lade Freunde ein** | Auch der Fernseher bei einem Freund kann mitmachen. Erlaube nur ein Gamepad, und lass den Zugang am Sonntag enden. |
| **Frag, was den Fernseher bremst** | Die KI auf dem Studio PC prüft Arbeitsspeicher, Speicherplatz und Apps und nennt dir die Ursache. |
| **[Hol dir deinen Google TV zurück](#frühjahrsputz-für-deinen-google-tv-mit-claude-code)** | Die KI findet die mitgelieferten Apps, die du nie öffnest, und schaltet sie ab, sobald du zustimmst. Das Ergebnis: ein aufgeräumter Startbildschirm, freier Speicher und ein Android TV nur mit dem, was du nutzt. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.webp">
  <img src="../../docs/images/home-light.webp" alt="Die Geräteliste von Orrery">
</picture>

## Zu Hause oder unterwegs, derselbe PC

Bis zu 4K mit 120 Bildern pro Sekunde und HDR.

- **Zu Hause über dein lokales Netzwerk (LAN).** Per WLAN oder Kabel, und nichts verlässt das Haus.
- **Unterwegs über das Internet.** Verschlüsselt von Tailscale, ohne einen Port am Router zu öffnen.
- **Die Anzeige, die du willst.** Übernimm das Bild des PCs, spiegle es oder füge einen Bildschirm hinzu. Nach dem Trennen ist der Desktop wie zuvor.
- **Rechte für jeden Bildschirm.** Nur sehen, Gamepad, Touch oder volle Kontrolle, auf Wunsch mit Enddatum.
- **Dein Handy hat das Sagen.** Sieh jedes Gerät, sperre den PC oder nutze das Handy als Touchpad und Tastatur.
- **Läuft mit dem, was du hast.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS und Linux.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.webp">
    <img src="../../docs/images/device-light.webp" width="560" alt="Die Seite eines Geräts mit Rechten und Anzeigemodus">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.webp">
    <img src="../../docs/images/touchpad-light.webp" width="213" alt="Das Handy als Touchpad und Tastatur">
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

## Die KI auf dem Studio PC kümmert sich auch um deine Geräte

Claude Code läuft auf dem Studio PC. Sprich dort mit der KI oder von jedem verbundenen Bildschirm aus. Mit Add-ons versteht sie das System eines Geräts und kann es anpassen. Android ist dafür offen genug, ganz ohne Root. Jede Änderung wartet auf dein Ja.

Eine andere KI geht auch, wenn sie das Model Context Protocol (MCP) unterstützt.

### Frühjahrsputz für deinen Google TV mit Claude Code

Viele Fernseher kommen voll mit Dingen, um die du nie gebeten hast: Shops, Demos, Testversionen. Sie starten von selbst und belegen den knappen Arbeitsspeicher. Verbinde den Fernseher und sag einen Satz:

> Hilf mir, meinen Fernseher mit Orrery aufzuräumen.

Oder wähle in Orrery **Deiner KI übergeben**.

1. **Sie macht Inventur.** Arbeitsspeicher, Speicherplatz und jede installierte App.
2. **Sie fragt, was du nutzt.** Was du nutzt, bleibt. Bei allem anderen erklärt sie, was die App tut und was dir fehlen würde.
3. **Du sagst Ja.** Höchstens 10 Apps auf einmal, jede mit Namen.
4. **Sie prüft, ob alles läuft.** Startbildschirm, Tastatur und Moonlight müssen funktionieren, bevor es weitergeht.

Was bleibt: ein aufgeräumter Startbildschirm, freier Speicher und die Apps, die du gewählt hast. Die anderen sind abgeschaltet, nicht gelöscht, und jede kann zurückkommen.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.webp">
    <img src="../../docs/images/addons-light.webp" width="720" alt="Der Bericht eines Fernsehers mit wenig freiem Speicher und das Add-on, das ihn aufräumt">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.webp">
    <img src="../../docs/images/approve-light.webp" width="720" alt="Eine Änderung, die die KI anfragt, wartet auf Genehmigung">
  </picture>
</p>

### Add-ons

| Add-on | Plattform | Zweck |
| --- | --- | --- |
| [Fernseher-Bericht](../../addons/android-tv/device-insight) | Android TV, Google TV | Liest Hardware, Software, Videofähigkeiten und Einstellungen aus |
| [Fernseher aufräumen](../../addons/android-tv/system-debloat) | Android TV, Google TV | Schaltet nicht benötigte Apps ab und wieder ein |

Wie du selbst eines entwickelst, steht im [Add-on-Protokoll](../../sdk/PROTOCOL.md).

## Was dahintersteckt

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
