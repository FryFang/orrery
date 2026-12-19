<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Conecta todas tus pantallas a tu PC. Deja que la IA las gestione.</b></p>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <b>Español</b> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.pt.md">Português</a>
</p>
<p align="center">
  <a href="https://github.com/yulunwang/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/yulunwang/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/yulunwang/orrery/actions/workflows/ci.yml"><img src="https://github.com/yulunwang/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

Orrery conecta tus teles, móviles, tabletas y ordenadores a un PC con Windows, en la red local o a distancia. Con ese PC como base, una IA puede leer y cambiar directamente los sistemas de los dispositivos conectados.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.png">
  <img src="../../docs/images/home-light.png" alt="La lista de dispositivos de Orrery">
</picture>

## Funciones

### Conecta pantallas locales y remotas

- **En local o a distancia.** En la misma red, el dispositivo se conecta directamente; desde cualquier otro lugar, con una conexión cifrada de Tailscale. Sin abrir puertos.
- **Alta calidad.** Hasta 4K a 120 fotogramas por segundo, con HDR, en Android TV, Apple TV, iOS, Android, Windows, macOS y Linux.
- **Modos de pantalla.** Un dispositivo puede sustituir, duplicar o ampliar las pantallas del PC. Después, el PC recupera su disposición.
- **Permisos por dispositivo.** Solo ver, mando, táctil o control total.
- **Gestión a distancia.** Controla Orrery desde el PC o el móvil, y desconecta y bloquea todos los dispositivos a la vez. Un diagnóstico integrado muestra de dónde viene una transmisión lenta. El móvil también puede ser el panel táctil y el teclado del PC.

<details>
<summary>Los permisos en detalle</summary>

| Permiso | Ver y abrir aplicaciones | Mando | Táctil y ratón | Teclado |
| --- | :-: | :-: | :-: | :-: |
| Solo ver | ✓ | – | – | – |
| Ver y usar un mando | ✓ | ✓ | – | – |
| Ver y tocar | ✓ | – | ✓ | – |
| Control total | ✓ | ✓ | ✓ | ✓ |

Ningún permiso da acceso al portapapeles, a la transferencia de archivos ni a comandos del servidor.

</details>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.png">
    <img src="../../docs/images/device-light.png" width="720" alt="La página de un dispositivo, con sus permisos y su modo de pantalla">
  </picture>
</p>

### Controla los dispositivos con IA

Mediante complementos, la IA de tu PC accede directamente a los sistemas de tus dispositivos. Lee el estado de un dispositivo, propone cambios y los lleva a cabo.

- **Con tu IA.** Claude Code o cualquier cliente de Model Context Protocol (MCP).
- **Tú apruebas cada cambio.** Orrery muestra exactamente lo que se va a ejecutar. Nada cambia sin tu aprobación.
- **Ampliable.** Cada complemento da a la IA nuevas capacidades para una plataforma.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.png">
    <img src="../../docs/images/approve-light.png" width="720" alt="Un cambio que pide la IA, a la espera de aprobación">
  </picture>
</p>

| Complemento | Plataforma | Uso |
| --- | --- | --- |
| [Device insight](../../addons/android-tv/device-insight) | Android TV, Google TV | Lee el hardware, el software, las capacidades de vídeo y los ajustes |
| [System debloat](../../addons/android-tv/system-debloat) | Android TV, Google TV | Desactiva las aplicaciones que no hacen falta y las restaura |

Para crear uno, consulta el [protocolo de complementos](../../sdk/PROTOCOL.md).

## Instalación

Requisitos: Windows 10 u 11 (64 bits) y una tarjeta gráfica con codificador de vídeo por hardware.

1. Descarga `OrrerySetup.exe` (6 MB) de la [última versión](https://github.com/yulunwang/orrery/releases/latest) y ejecútalo. Si aparece SmartScreen, elige **Más información** y luego **Ejecutar de todas formas**.
2. Sigue la configuración. Instala el motor de transmisión y, si quieres acceso remoto, Tailscale.
3. Elige **Añadir un dispositivo** y sigue los pasos para el tuyo.

> [!TIP]
> Se admiten instalaciones existentes de Sunshine, Apollo y Vibepollo, y se conservan los dispositivos emparejados.

## Basado en

- [Vibepollo](https://github.com/Nonary/Vibepollo), el motor de transmisión del PC
- [Moonlight](https://moonlight-stream.org), la aplicación de cada dispositivo
- [Tailscale](https://tailscale.com), la conexión remota

## Seguridad

Orrery no tiene cuentas ni telemetría. La exposición en la red, los permisos y cómo verificar una descarga se describen en [SECURITY.md](../../SECURITY.md).

## Contribuir

Los avisos de errores y las ideas son bienvenidos en [Issues](https://github.com/yulunwang/orrery/issues); los complementos y las traducciones, como pull requests. Consulta [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Licencia

[Apache License 2.0](../../LICENSE)
