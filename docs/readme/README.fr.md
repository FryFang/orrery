<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Un PC. Tous les écrans. Et une IA qui s’en occupe.</b></p>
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

Gardez la puissance dans un seul Studio PC et envoyez son image partout : la télé du salon, la tablette du canapé, le portable du télétravail, le téléphone dans votre main. Comme un câble HDMI qui traverse les murs et les villes.

Le Studio PC, c’est votre ordinateur Windows le plus puissant. Son IA s’occupe aussi des appareils auxquels il se connecte, par exemple d’une Google TV devenue lente.

<p align="center"><img src="../../docs/images/screens.fr.svg" alt="Le Studio PC, avec son image sur des écrans à la maison, en télétravail, dans une autre maison et sur un téléphone"></p>

## Ce que vous pouvez en faire

| Exemple | Ce qui se passe |
| --- | --- |
| **Faites de la télé une console de jeux** | Choisissez Steam sur la télé, et les jeux de votre Studio PC s’ouvrent en mode Big Picture. Prenez une manette et jouez. La télé n’a besoin que de Moonlight, une application gratuite. |
| **Faites d’une tablette un moniteur** | Posez-la sur le bureau, sans câble. Un vieux portable convient aussi. |
| **Voyagez léger** | Emportez un portable fin et travaillez avec la carte graphique, les programmes et les fichiers du Studio PC. |
| **Invitez un ami** | La télé chez un ami peut se joindre à vous. Autorisez seulement une manette, et laissez l’accès expirer dimanche. |
| **Demandez ce qui ralentit votre télé** | L’IA du Studio PC vérifie sa mémoire, son stockage et ses applications, puis vous dit d’où cela vient. |
| **[Reprenez la main sur votre Google TV](#grand-ménage-de-votre-google-tv-avec-claude-code)** | L’IA repère les applications préinstallées que vous n’ouvrez jamais et les désactive quand vous dites oui. Vous obtenez un écran d’accueil net, de la mémoire libre et une Android TV avec seulement ce que vous utilisez. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.webp">
  <img src="../../docs/images/home-light.webp" alt="La liste des appareils d’Orrery">
</picture>

## Chez vous ou ailleurs, le même PC

Jusqu’à 4K à 120 images par seconde, avec HDR.

- **Chez vous, par votre réseau local (LAN).** En Wi-Fi ou par câble, et rien ne sort de la maison.
- **Ailleurs, par internet.** Chiffré par Tailscale, sans ouvrir de port sur votre routeur.
- **L’affichage que vous voulez.** Reprenez l’image du PC, dupliquez-la ou ajoutez un écran. À la déconnexion, le bureau du PC est comme avant.
- **Des droits pour chaque écran.** Voir seulement, manette, tactile ou contrôle total, avec une date de fin si vous voulez.
- **Votre téléphone a la main.** Voyez chaque appareil, verrouillez le PC ou utilisez le téléphone comme pavé tactile et clavier.
- **Compatible avec ce que vous avez.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS et Linux.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.webp">
    <img src="../../docs/images/device-light.webp" width="560" alt="La page d’un appareil, avec ses autorisations et son mode d’affichage">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.webp">
    <img src="../../docs/images/touchpad-light.webp" width="213" alt="Le téléphone comme pavé tactile et clavier">
  </picture>
</p>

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

### Quelle rapidité ?

Votre carte graphique a son propre encodeur vidéo, qui compresse chaque image et l’envoie directement à l’écran. À 120 images par seconde, il dispose de 8,3 ms pour chacune. Une image 4K prend environ :

| Carte graphique | Une image 4K | Idéal pour |
| --- | --- | --- |
| Série RTX 40 | 3,4 ms | 4K à 120 images par seconde |
| RTX 3060 | 4–5 ms | 4K à 120 images par seconde |
| GTX 1060 | 7–8 ms | 4K à 60 ou 1440p à 120 |

Dans une même génération, une petite carte compresse presque aussi vite qu’une grande. Le réseau et l’écran ajoutent leur propre délai. Quand un streaming ralentit, Orrery vous dit si cela vient du PC, du réseau ou de l’appareil. Aucun serveur ne stocke ni ne convertit l’image en chemin.

## L’IA du Studio PC s’occupe aussi de vos appareils

Claude Code tourne sur le Studio PC. Parlez-lui sur place ou depuis n’importe quel écran connecté. Avec des modules, elle comprend le système d’un appareil et peut l’ajuster. Android est assez ouvert pour cela, sans root. Chaque changement attend votre oui.

Une autre IA convient aussi, si elle prend en charge le Model Context Protocol (MCP).

### Grand ménage de votre Google TV avec Claude Code

Beaucoup de télés arrivent pleines de choses que vous n’avez jamais demandées : boutiques, démos, applications d’essai. Elles démarrent seules et occupent le peu de mémoire disponible. Connectez la télé et dites une phrase :

> Aide-moi à nettoyer ma télé avec Orrery.

Ou choisissez **Confier à votre IA** dans Orrery.

1. **Elle fait l’inventaire.** Mémoire, stockage et toutes les applications installées.
2. **Elle demande ce que vous utilisez.** Ce que vous utilisez reste. Pour le reste, elle explique à quoi sert chaque application et ce que vous perdriez.
3. **Vous dites oui.** Au plus 10 applications à la fois, chacune avec son nom.
4. **Elle vérifie que tout va bien.** L’écran d’accueil, le clavier et Moonlight doivent fonctionner avant de continuer.

Il reste un écran d’accueil net, de la mémoire libre et les applications que vous avez choisies. Les autres sont désactivées, pas supprimées, et chacune peut revenir.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.webp">
    <img src="../../docs/images/addons-light.webp" width="720" alt="Le rapport d’une télé avec peu de mémoire libre, et le module qui la nettoie">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.webp">
    <img src="../../docs/images/approve-light.webp" width="720" alt="Un changement demandé par l’IA, en attente d’approbation">
  </picture>
</p>

### Modules

| Module | Plateforme | Rôle |
| --- | --- | --- |
| [Rapport sur la télé](../../addons/android-tv/device-insight) | Android TV, Google TV | Lit le matériel, le logiciel, les capacités vidéo et les réglages |
| [Faire le ménage sur une télé](../../addons/android-tv/system-debloat) | Android TV, Google TV | Désactive les applications inutiles et les rétablit |

Pour en créer un, consultez le [protocole des modules](../../sdk/PROTOCOL.md).

## Ce qu’il y a derrière

Vous n’ouvrez qu’Orrery. Il installe les éléments sur le Studio PC, propose leurs mises à jour et vous guide pour chaque appareil.

<p align="center"><img src="../../docs/images/parts.fr.svg" alt="Orrery sur le Studio PC relie le moteur de streaming, votre IA, le réseau local, Tailscale et l’application Moonlight de chaque appareil"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), le moteur de streaming sur le PC
- [Moonlight](https://moonlight-stream.org), l’application sur chaque appareil
- [Tailscale](https://tailscale.com), la connexion à distance

## Installation

Configuration requise : Windows 10 ou 11 (64 bits) et une carte graphique avec encodeur vidéo matériel.

1. Téléchargez `OrrerySetup.exe` (6 Mo) depuis la [dernière version](https://github.com/yulunwang/orrery/releases/latest) et lancez-le. Si SmartScreen s’affiche, choisissez **Informations complémentaires**, puis **Exécuter quand même**.
2. Suivez l’installation. Elle met en place le moteur de streaming et, si vous voulez un accès à distance, Tailscale.
3. Choisissez **Ajouter un appareil** et suivez les étapes pour le vôtre.

> [!TIP]
> Les installations existantes de Sunshine, Apollo et Vibepollo sont prises en charge, et les appareils associés sont conservés.

## Sécurité

Orrery n’a ni compte ni télémétrie. L’exposition réseau, les autorisations et la vérification d’un téléchargement sont décrites dans [SECURITY.md](../../SECURITY.md).

## Contribuer

Les rapports de bugs et les idées sont les bienvenus dans les [Issues](https://github.com/yulunwang/orrery/issues), les modules et les traductions en pull request. Voir [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Licence

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/yulunwang/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Si Orrery vous aide, une étoile sur GitHub aide d’autres à le trouver.</p>
