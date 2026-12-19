<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Conecte todas as suas telas ao seu PC. Deixe a IA gerenciá-las.</b></p>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.fr.md">Français</a> ·
  <b>Português</b>
</p>
<p align="center">
  <a href="https://github.com/yulunwang/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/yulunwang/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/yulunwang/orrery/actions/workflows/ci.yml"><img src="https://github.com/yulunwang/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

O Orrery conecta suas TVs, celulares, tablets e computadores a um PC com Windows, na rede local ou remotamente. Com esse PC como base, uma IA pode ler e alterar diretamente os sistemas dos dispositivos conectados.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.png">
  <img src="../../docs/images/home-light.png" alt="A lista de dispositivos do Orrery">
</picture>

## Recursos

### Conecte telas locais e remotas

- **Local ou remoto.** Na mesma rede, o dispositivo se conecta diretamente; de qualquer outro lugar, por uma conexão criptografada do Tailscale. Sem redirecionar portas.
- **Alta qualidade.** Até 4K a 120 quadros por segundo, com HDR, em Android TV, Apple TV, iOS, Android, Windows, macOS e Linux.
- **Modos de exibição.** Um dispositivo pode substituir, espelhar ou estender as telas do PC. Depois, o PC volta à configuração original.
- **Permissões por dispositivo.** Somente ver, controle de jogo, toque ou controle total.
- **Gerenciamento remoto.** Controle o Orrery pelo PC ou pelo celular, e desconecte e bloqueie todos os dispositivos de uma vez. Um diagnóstico integrado mostra de onde vem uma transmissão lenta. O celular também pode ser o touchpad e o teclado do PC.

<details>
<summary>As permissões em detalhe</summary>

| Permissão | Ver e abrir apps | Controle de jogo | Toque e mouse | Teclado |
| --- | :-: | :-: | :-: | :-: |
| Só ver | ✓ | – | – | – |
| Ver e usar um controle | ✓ | ✓ | – | – |
| Ver e tocar | ✓ | – | ✓ | – |
| Controle total | ✓ | ✓ | ✓ | ✓ |

Nenhuma permissão dá acesso à área de transferência, à transferência de arquivos ou a comandos do servidor.

</details>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.png">
    <img src="../../docs/images/device-light.png" width="720" alt="A página de um dispositivo, com permissões e modo de exibição">
  </picture>
</p>

### Controle dispositivos com IA

Por meio de complementos, a IA do seu PC acessa diretamente os sistemas dos seus dispositivos. Ela lê o estado de um dispositivo, sugere mudanças e as executa.

- **Com a sua IA.** Claude Code ou qualquer cliente do Model Context Protocol (MCP).
- **Você aprova cada mudança.** O Orrery mostra exatamente o que será executado. Nada muda sem a sua aprovação.
- **Extensível.** Cada complemento dá à IA novas capacidades para uma plataforma.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.png">
    <img src="../../docs/images/approve-light.png" width="720" alt="Uma mudança pedida pela IA, aguardando aprovação">
  </picture>
</p>

| Complemento | Plataforma | Finalidade |
| --- | --- | --- |
| [Device insight](../../addons/android-tv/device-insight) | Android TV, Google TV | Lê hardware, software, capacidades de vídeo e configurações |
| [System debloat](../../addons/android-tv/system-debloat) | Android TV, Google TV | Desativa apps desnecessários e os restaura |

Para criar um, consulte o [protocolo de complementos](../../sdk/PROTOCOL.md).

## Instalação

Requisitos: Windows 10 ou 11 (64 bits) e uma placa de vídeo com codificador de vídeo por hardware.

1. Baixe o `OrrerySetup.exe` (6 MB) da [versão mais recente](https://github.com/yulunwang/orrery/releases/latest) e execute-o. Se o SmartScreen aparecer, escolha **Mais informações** e depois **Executar assim mesmo**.
2. Siga a configuração. Ela instala o mecanismo de transmissão e, se você quiser acesso remoto, o Tailscale.
3. Escolha **Adicionar dispositivo** e siga as etapas para o seu.

> [!TIP]
> Instalações existentes do Sunshine, Apollo e Vibepollo são compatíveis, e os dispositivos pareados são mantidos.

## Baseado em

- [Vibepollo](https://github.com/Nonary/Vibepollo), o mecanismo de transmissão no PC
- [Moonlight](https://moonlight-stream.org), o app em cada dispositivo
- [Tailscale](https://tailscale.com), a conexão remota

## Segurança

O Orrery não tem conta nem telemetria. A exposição na rede, as permissões e como verificar um download estão descritos em [SECURITY.md](../../SECURITY.md).

## Contribuir

Relatos de erros e ideias são bem-vindos nas [Issues](https://github.com/yulunwang/orrery/issues); complementos e traduções, como pull requests. Consulte [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Licença

[Apache License 2.0](../../LICENSE)
