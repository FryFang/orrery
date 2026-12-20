<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Tu PC en casa, tu escritorio contigo. Pantalla que tocas, pantalla que estrenas.</b><br>Donde estás tú, está tu Studio. Detrás de cada pantalla, tu mejor PC y tu IA.</p>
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

Tu Studio PC es el mejor ordenador que tienes. Ahí viven tus juegos, tu trabajo y una IA como Claude Code. Enciende la tele del salón, la tableta del sofá, el portátil del teletrabajo o el móvil que tienes en la mano, y sigue donde lo dejaste.

El Studio PC necesita Windows. Su IA también puede limpiar un Google TV que se ha vuelto lento.

<p align="center"><img src="../../docs/images/screens.es.svg" alt="El Studio PC, con su imagen en pantallas en casa, en el teletrabajo, en otra casa y en un móvil"></p>

## Qué puedes hacer

| Ejemplo | Qué ocurre |
| --- | --- |
| **Juega en la tele a los juegos de tu PC** | Elige Steam en la tele y tu biblioteca se abre en modo Big Picture. Coge un mando y a jugar. |
| **Convierte una tableta en un monitor** | Ponla en el escritorio, sin cables. Un portátil viejo también sirve. |
| **Deja en casa el portátil pesado** | Lleva un portátil fino y trabaja con la tarjeta gráfica, los programas y los archivos del Studio PC. |
| **Que juegue también un amigo** | Puede conectarse desde la tele de su casa. Si quieres, permítele solo un mando y que el acceso acabe el domingo. |
| **Pregunta qué frena tu TV** | La IA del Studio PC revisa su memoria, su almacenamiento y sus apps, y te dice la causa. |
| **[Desactiva las apps que nunca pediste](#limpieza-a-fondo-de-tu-google-tv-con-claude-code)** | La IA encuentra las apps que venían en tu Google TV y nunca abres, y las desactiva si estás de acuerdo. Así se libera memoria y te quedas solo con lo que usas. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.es.webp">
  <img src="../../docs/images/home-light.es.webp" alt="La lista de dispositivos de Orrery">
</picture>

## En casa o fuera, el mismo PC

Hasta 4K a 120 fotogramas por segundo, con HDR.

- **En casa, por tu red local (LAN).** Por Wi-Fi o cable, y nada sale de casa.
- **Fuera, por internet.** Cifrado por Tailscale, sin abrir ningún puerto del router.
- **La pantalla que quieras.** Toma la imagen del PC, duplícala o añade una pantalla más. Al desconectar, el escritorio del PC queda como estaba.
- **Permisos para cada pantalla.** Solo ver, mando, táctil o control total, con fecha de fin si quieres.
- **Gestiónalo desde el móvil.** Mira todos los dispositivos, bloquea el PC o usa el móvil como panel táctil y teclado.
- **Funciona con lo que ya tienes.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS y Linux.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.es.webp">
    <img src="../../docs/images/device-light.es.webp" width="560" alt="La página de un dispositivo, con sus permisos y su modo de pantalla">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.es.webp">
    <img src="../../docs/images/touchpad-light.es.webp" width="213" alt="El móvil como panel táctil y teclado">
  </picture>
</p>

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

### ¿Qué rapidez tiene?

Tu tarjeta gráfica tiene su propio codificador de vídeo, que comprime cada fotograma y lo envía directo a la pantalla. A 120 fotogramas por segundo dispone de 8,3 ms para cada uno. Un fotograma en 4K tarda aproximadamente:

| Tarjeta gráfica | Un fotograma en 4K | Ideal para |
| --- | --- | --- |
| Serie RTX 40 | 3,4 ms | 4K a 120 fotogramas por segundo |
| RTX 3060 | 4–5 ms | 4K a 120 fotogramas por segundo |
| GTX 1060 | 7–8 ms | 4K a 60 o 1440p a 120 |

Dentro de una generación, una tarjeta modesta comprime casi tan rápido como una grande. La red y la pantalla añaden su propio retraso. Si una transmisión va lenta, Orrery te dice si es el PC, la red o el dispositivo. Ningún servidor guarda ni convierte la imagen por el camino.

## La IA de tu PC también pone a punto la tele

Claude Code se ejecuta en el Studio PC. Úsalo allí o desde cualquier pantalla conectada. Con un complemento puede ver el sistema de un dispositivo y cambiarlo. Los dispositivos Android no necesitan root. No se cambia nada hasta que lo apruebes.

También sirve otra IA, siempre que sea compatible con el Model Context Protocol (MCP).

### Limpieza a fondo de tu Google TV con Claude Code

Muchas TV vienen llenas de cosas que nunca pediste: tiendas, demos, apps de prueba. Se inician solas y ocupan la poca memoria que hay. Conecta la TV y di una frase:

> Ayúdame a limpiar mi TV con Orrery.

O elige **Dárselo a tu IA** en Orrery.

1. **Revisa la tele.** Memoria, almacenamiento y todas las apps instaladas.
2. **Pregunta qué usas.** Lo que usas se queda. Del resto, explica qué hace cada app y qué perderías.
3. **Tú apruebas la lista.** Como máximo 10 apps a la vez, cada una con su nombre.
4. **Comprueba que todo sigue funcionando.** La pantalla de inicio, el teclado y el streaming deben seguir funcionando antes de continuar.

Al final tienes más memoria libre y solo las apps que elegiste. Las demás están desactivadas, no borradas, y puedes recuperar cualquiera.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.es.webp">
    <img src="../../docs/images/addons-light.es.webp" width="720" alt="El informe de una TV con poca memoria libre y el complemento que la limpia">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.es.webp">
    <img src="../../docs/images/approve-light.es.webp" width="720" alt="Un cambio que pide la IA, a la espera de aprobación">
  </picture>
</p>

### Complementos

| Complemento | Plataforma | Uso |
| --- | --- | --- |
| [Informe de la tele](../../addons/android-tv/device-insight) | Android TV, Google TV | Lee el hardware, el software, las capacidades de vídeo y los ajustes |
| [Limpiar una tele](../../addons/android-tv/system-debloat) | Android TV, Google TV | Desactiva las aplicaciones que no hacen falta y las restaura |

Para crear uno, consulta el [protocolo de complementos](../../sdk/PROTOCOL.md).

## Cómo funciona

Tú solo abres Orrery. Instala las piezas en el Studio PC, ofrece sus actualizaciones y te guía con cada dispositivo.

<p align="center"><img src="../../docs/images/parts.es.svg" alt="Orrery en el Studio PC une el motor de transmisión, tu IA, la red local, Tailscale y la app Moonlight de cada dispositivo"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), el motor de transmisión del PC
- [Moonlight](https://moonlight-stream.org), la aplicación de cada dispositivo
- [Tailscale](https://tailscale.com), la conexión remota

## Instalación

Requisitos: Windows 10 u 11 (64 bits) y una tarjeta gráfica con codificador de vídeo por hardware.

1. Descarga `OrrerySetup.exe` (6 MB) de la [última versión](https://github.com/yulunwang/orrery/releases/latest) y ejecútalo. Si aparece SmartScreen, elige **Más información** y luego **Ejecutar de todas formas**.
2. Sigue la configuración. Instala el motor de transmisión y, si quieres acceso remoto, Tailscale.
3. Elige **Añadir un dispositivo** y sigue los pasos para el tuyo.

> [!TIP]
> Se admiten instalaciones existentes de Sunshine, Apollo y Vibepollo, y se conservan los dispositivos emparejados.

## Seguridad

Orrery no tiene cuentas ni telemetría. La exposición en la red, los permisos y cómo verificar una descarga se describen en [SECURITY.md](../../SECURITY.md).

## Contribuir

Los avisos de errores y las ideas son bienvenidos en [Issues](https://github.com/yulunwang/orrery/issues); los complementos y las traducciones, como pull requests. Consulta [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Licencia

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/yulunwang/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Si Orrery te ayuda, una estrella en GitHub ayuda a otros a encontrarlo.</p>
