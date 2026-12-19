<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Um PC. Todas as telas. E uma IA que cuida delas.</b></p>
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

Deixe a potência em um só Studio PC e leve a imagem dele a qualquer lugar: a TV da sala, o tablet no sofá, o notebook do trabalho remoto, o celular na sua mão. Como um cabo HDMI que atravessa paredes e cidades.

O Studio PC é o seu computador Windows mais potente. A IA dele também cuida dos dispositivos a que ele se conecta, como uma Google TV que ficou lenta.

<p align="center"><img src="../../docs/images/screens.pt.svg" alt="O Studio PC, com sua imagem em telas em casa, no trabalho remoto, em outra casa e em um celular"></p>

## O que você pode fazer

| Exemplo | O que acontece |
| --- | --- |
| **Transforme a TV em um videogame** | Escolha Steam na TV, e os jogos do seu Studio PC abrem no modo Big Picture. Pegue um controle e jogue. A TV só precisa do Moonlight, um app gratuito. |
| **Transforme um tablet em monitor** | Coloque na mesa, sem cabo. Um notebook antigo também serve. |
| **Viaje leve** | Leve um notebook fino e trabalhe com a placa de vídeo, os programas e os arquivos do Studio PC. |
| **Convide um amigo** | A TV na casa de um amigo também pode participar. Permita só um controle e deixe o acesso acabar no domingo. |
| **Pergunte o que deixa sua TV lenta** | A IA do Studio PC verifica a memória, o armazenamento e os apps, e diz qual é a causa. |
| **[Faça sua Google TV ser sua de novo](#faxina-na-sua-google-tv-com-o-claude-code)** | A IA encontra os apps de fábrica que você nunca abre e os desativa quando você concorda. Você fica com uma tela inicial limpa, memória livre e uma Android TV só com o que usa. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.webp">
  <img src="../../docs/images/home-light.webp" alt="A lista de dispositivos do Orrery">
</picture>

## Em casa ou fora, o mesmo PC

Até 4K a 120 quadros por segundo, com HDR.

- **Em casa, pela sua rede local (LAN).** Por Wi-Fi ou cabo, e nada sai de casa.
- **Fora, pela internet.** Criptografado pelo Tailscale, sem abrir portas no roteador.
- **A exibição que você quiser.** Assuma a imagem do PC, espelhe ou acrescente mais uma tela. Ao desconectar, a área de trabalho do PC volta a ser como era.
- **Permissões para cada tela.** Só ver, controle, toque ou controle total, com data para acabar, se quiser.
- **Seu celular está no comando.** Veja todos os dispositivos, bloqueie o PC ou use o celular como touchpad e teclado.
- **Funciona com o que você já tem.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS e Linux.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.webp">
    <img src="../../docs/images/device-light.webp" width="560" alt="A página de um dispositivo, com permissões e modo de exibição">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.webp">
    <img src="../../docs/images/touchpad-light.webp" width="213" alt="O celular como touchpad e teclado">
  </picture>
</p>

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

### Qual é a velocidade?

Sua placa de vídeo tem um codificador de vídeo próprio, que comprime cada quadro e o envia direto à tela. A 120 quadros por segundo, ele tem 8,3 ms para cada um. Um quadro em 4K leva cerca de:

| Placa de vídeo | Um quadro em 4K | Boa para |
| --- | --- | --- |
| Série RTX 40 | 3,4 ms | 4K a 120 quadros por segundo |
| RTX 3060 | 4–5 ms | 4K a 120 quadros por segundo |
| GTX 1060 | 7–8 ms | 4K a 60 ou 1440p a 120 |

Dentro de uma geração, uma placa simples comprime quase tão rápido quanto uma top. A rede e a tela têm seu próprio atraso. Quando uma transmissão fica lenta, o Orrery diz se é o PC, a rede ou o dispositivo. Nenhum servidor guarda ou converte a imagem no caminho.

## A IA do Studio PC também cuida dos seus dispositivos

O Claude Code roda no Studio PC. Fale com ele lá ou de qualquer tela conectada. Com complementos, ele entende o sistema de um dispositivo e pode ajustá-lo. O Android é aberto o bastante para isso, sem root. Cada mudança espera o seu sim.

Outra IA também serve, desde que aceite o Model Context Protocol (MCP).

### Faxina na sua Google TV com o Claude Code

Muitas TVs vêm cheias de coisas que você nunca pediu: lojas, demonstrações, apps de teste. Eles iniciam sozinhos e ocupam a pouca memória que existe. Conecte a TV e diga uma frase:

> Ajude-me a limpar minha TV com o Orrery.

Ou escolha **Passar para sua IA** no Orrery.

1. **Ela faz um inventário.** Memória, armazenamento e todos os apps instalados.
2. **Ela pergunta o que você usa.** O que você usa fica. Do resto, ela explica o que cada app faz e o que você perderia.
3. **Você diz sim.** No máximo 10 apps por vez, cada um com seu nome.
4. **Ela confere se está tudo bem.** A tela inicial, o teclado e o Moonlight precisam funcionar antes de continuar.

O que fica é uma tela inicial limpa, memória livre e os apps que você escolheu. Os outros estão desativados, não apagados, e qualquer um pode voltar.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.webp">
    <img src="../../docs/images/addons-light.webp" width="720" alt="O relatório de uma TV com pouca memória livre e o complemento que a limpa">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.webp">
    <img src="../../docs/images/approve-light.webp" width="720" alt="Uma mudança pedida pela IA, aguardando aprovação">
  </picture>
</p>

### Complementos

| Complemento | Plataforma | Finalidade |
| --- | --- | --- |
| [Relatório da TV](../../addons/android-tv/device-insight) | Android TV, Google TV | Lê hardware, software, capacidades de vídeo e configurações |
| [Limpar uma TV](../../addons/android-tv/system-debloat) | Android TV, Google TV | Desativa apps desnecessários e os restaura |

Para criar um, consulte o [protocolo de complementos](../../sdk/PROTOCOL.md).

## O que há por trás

Você só abre o Orrery. Ele instala as partes no Studio PC, oferece as atualizações e orienta você em cada dispositivo.

<p align="center"><img src="../../docs/images/parts.pt.svg" alt="O Orrery no Studio PC une o mecanismo de transmissão, sua IA, a rede local, o Tailscale e o app Moonlight de cada dispositivo"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), o mecanismo de transmissão no PC
- [Moonlight](https://moonlight-stream.org), o app em cada dispositivo
- [Tailscale](https://tailscale.com), a conexão remota

## Instalação

Requisitos: Windows 10 ou 11 (64 bits) e uma placa de vídeo com codificador de vídeo por hardware.

1. Baixe o `OrrerySetup.exe` (6 MB) da [versão mais recente](https://github.com/yulunwang/orrery/releases/latest) e execute-o. Se o SmartScreen aparecer, escolha **Mais informações** e depois **Executar assim mesmo**.
2. Siga a configuração. Ela instala o mecanismo de transmissão e, se você quiser acesso remoto, o Tailscale.
3. Escolha **Adicionar dispositivo** e siga as etapas para o seu.

> [!TIP]
> Instalações existentes do Sunshine, Apollo e Vibepollo são compatíveis, e os dispositivos pareados são mantidos.

## Segurança

O Orrery não tem conta nem telemetria. A exposição na rede, as permissões e como verificar um download estão descritos em [SECURITY.md](../../SECURITY.md).

## Contribuir

Relatos de erros e ideias são bem-vindos nas [Issues](https://github.com/yulunwang/orrery/issues); complementos e traduções, como pull requests. Consulte [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Licença

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/yulunwang/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Se o Orrery ajuda você, uma estrela no GitHub ajuda outras pessoas a encontrá-lo.</p>
