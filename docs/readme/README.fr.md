<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Connectez tous vos écrans à votre PC. Laissez l’IA les gérer.</b></p>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.es.md">Español</a> ·
  <b>Français</b> ·
  <a href="README.pt.md">Português</a>
</p>
<p align="center">
  <a href="https://github.com/yulunwang/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/yulunwang/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/yulunwang/orrery/actions/workflows/ci.yml"><img src="https://github.com/yulunwang/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

Orrery connecte vos télés, téléphones, tablettes et ordinateurs à un PC Windows, sur le réseau local ou à distance. À partir de ce PC, une IA peut lire et modifier directement les systèmes des appareils connectés.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.png">
  <img src="../../docs/images/home-light.png" alt="La liste des appareils d’Orrery">
</picture>

## Fonctionnalités

### Connecter des écrans locaux et distants

- **En local ou à distance.** Sur le même réseau, l’appareil se connecte directement ; partout ailleurs, par une connexion Tailscale chiffrée. Sans redirection de port.
- **Haute qualité.** Jusqu’en 4K à 120 images par seconde, avec HDR, sur Android TV, Apple TV, iOS, Android, Windows, macOS et Linux.
- **Modes d’affichage.** Un appareil peut remplacer, dupliquer ou étendre les écrans du PC. La disposition du PC est ensuite rétablie.
- **Autorisations par appareil.** Affichage seul, manette, tactile ou contrôle total.
- **Gestion à distance.** Pilotez Orrery depuis le PC ou le téléphone, déconnectez et verrouillez tous les appareils d’un coup. Un diagnostic intégré montre d’où vient un streaming lent. Le téléphone peut aussi servir de pavé tactile et de clavier au PC.

<details>
<summary>Les autorisations en détail</summary>

| Autorisation | Voir et ouvrir des applications | Manette | Tactile et souris | Clavier |
| --- | :-: | :-: | :-: | :-: |
| Voir seulement | ✓ | – | – | – |
| Voir et jouer à la manette | ✓ | ✓ | – | – |
| Voir et toucher | ✓ | – | ✓ | – |
| Contrôle total | ✓ | ✓ | ✓ | ✓ |

Aucune autorisation ne donne accès au presse-papiers, au transfert de fichiers ni aux commandes du serveur.

</details>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.png">
    <img src="../../docs/images/device-light.png" width="720" alt="La page d’un appareil, avec ses autorisations et son mode d’affichage">
  </picture>
</p>

### Contrôler les appareils avec l’IA

Grâce aux modules, l’IA de votre PC accède directement aux systèmes de vos appareils. Elle lit l’état d’un appareil, propose des changements et les applique.

- **Avec votre IA.** Claude Code ou tout client Model Context Protocol (MCP).
- **Vous approuvez chaque changement.** Orrery montre exactement ce qui sera exécuté. Rien ne change sans votre accord.
- **Extensible.** Chaque module donne à l’IA de nouvelles capacités pour une plateforme.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.png">
    <img src="../../docs/images/approve-light.png" width="720" alt="Un changement demandé par l’IA, en attente d’approbation">
  </picture>
</p>

| Module | Plateforme | Rôle |
| --- | --- | --- |
| [Device insight](../../addons/android-tv/device-insight) | Android TV, Google TV | Lit le matériel, le logiciel, les capacités vidéo et les réglages |
| [System debloat](../../addons/android-tv/system-debloat) | Android TV, Google TV | Désactive les applications inutiles et les rétablit |

Pour en créer un, consultez le [protocole des modules](../../sdk/PROTOCOL.md).

## Installation

Configuration requise : Windows 10 ou 11 (64 bits) et une carte graphique avec encodeur vidéo matériel.

1. Téléchargez `OrrerySetup.exe` (6 Mo) depuis la [dernière version](https://github.com/yulunwang/orrery/releases/latest) et lancez-le. Si SmartScreen s’affiche, choisissez **Informations complémentaires**, puis **Exécuter quand même**.
2. Suivez l’installation. Elle met en place le moteur de streaming et, si vous voulez un accès à distance, Tailscale.
3. Choisissez **Ajouter un appareil** et suivez les étapes pour le vôtre.

> [!TIP]
> Les installations existantes de Sunshine, Apollo et Vibepollo sont prises en charge, et les appareils associés sont conservés.

## Composants

- [Vibepollo](https://github.com/Nonary/Vibepollo), le moteur de streaming sur le PC
- [Moonlight](https://moonlight-stream.org), l’application sur chaque appareil
- [Tailscale](https://tailscale.com), la connexion à distance

## Sécurité

Orrery n’a ni compte ni télémétrie. L’exposition réseau, les autorisations et la vérification d’un téléchargement sont décrites dans [SECURITY.md](../../SECURITY.md).

## Contribuer

Les rapports de bugs et les idées sont les bienvenus dans les [Issues](https://github.com/yulunwang/orrery/issues), les modules et les traductions en pull request. Voir [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Licence

[Apache License 2.0](../../LICENSE)
