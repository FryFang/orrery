<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>머무는 PC, 따라나서는 데스크톱. 닿는 화면마다, 새것처럼.</b><br>내가 있는 곳이 곧 Studio. 모든 화면 뒤에는, 가장 좋은 PC와 AI.</p>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <b>한국어</b> ·
  <a href="README.de.md">Deutsch</a> ·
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

Studio PC는 가진 것 중 가장 좋은 컴퓨터입니다. 게임도, 일도, Claude Code 같은 AI도 모두 그곳에 있습니다. 거실 TV, 소파 위의 태블릿, 원격 근무용 노트북, 손에 든 휴대폰을 켜기만 하면 하던 곳에서 이어집니다.

Studio PC에는 Windows가 필요합니다. 느려진 Google TV 정리도 이 PC의 AI에게 맡길 수 있습니다.

<p align="center"><img src="../../docs/images/screens.ko.svg" alt="Studio PC와, 집, 원격 근무, 다른 집, 휴대폰 화면에 나오는 그 화면"></p>

## 할 수 있는 일

| 예 | 결과 |
| --- | --- |
| **PC 게임을 TV에서** | TV에서 Steam을 고르면 라이브러리가 Big Picture 모드로 열립니다. 게임패드만 들면 됩니다. |
| **태블릿이 모니터가 됩니다** | 책상에 올려 두면 끝, 케이블은 필요 없습니다. 오래된 노트북도 됩니다. |
| **무거운 노트북은 집에 두고** | 얇은 노트북 하나로 Studio PC의 그래픽 카드, 프로그램, 파일을 씁니다. |
| **친구도 함께** | 친구 집 TV에서 연결할 수 있습니다. 게임패드만 허용하고 일요일까지만 쓰게 할 수도 있습니다. |
| **TV가 왜 느린지 묻기** | Studio PC의 AI가 메모리, 저장 공간, 앱을 살펴보고 원인을 알려 줍니다. |
| **[필요 없는 기본 앱 끄기](#claude-code로-google-tv-대청소)** | Google TV에 처음부터 들어 있지만 열지 않는 앱을 AI가 찾아내고, 동의하면 끕니다. 메모리에 여유가 생기고 쓰는 앱만 남습니다. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.ko.webp">
  <img src="../../docs/images/home-light.ko.webp" alt="Orrery의 기기 목록">
</picture>

## 집에서도 밖에서도, 같은 PC

최대 4K, 초당 120프레임, HDR 지원.

- **집에서는 로컬 네트워크(LAN)로.** Wi-Fi든 유선이든, 화면은 집 밖으로 나가지 않습니다.
- **밖에서는 인터넷으로.** Tailscale이 암호화하며, 공유기의 포트를 열 필요가 없습니다.
- **원하는 화면 방식.** PC 화면을 넘겨받거나, 똑같이 보거나, 화면을 하나 더할 수 있습니다. 연결을 끊으면 PC의 바탕 화면은 원래대로입니다.
- **권한은 화면마다.** 보기만, 게임패드, 터치, 전체 제어. 끝나는 날도 정할 수 있습니다.
- **휴대폰으로 관리하기.** 모든 기기를 보고, PC를 잠그고, 터치패드와 키보드로도 씁니다.
- **가진 기기에서 작동합니다.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS, Linux.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.ko.webp">
    <img src="../../docs/images/device-light.ko.webp" width="560" alt="기기 페이지: 권한과 표시 방식">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.ko.webp">
    <img src="../../docs/images/touchpad-light.ko.webp" width="213" alt="터치패드와 키보드로 쓰는 휴대폰">
  </picture>
</p>

<details>
<summary>권한 자세히 보기</summary>

| 권한 | 보기와 앱 실행 | 게임패드 | 터치와 마우스 | 키보드 |
| --- | :-: | :-: | :-: | :-: |
| 화면만 | ✓ | – | – | – |
| 화면과 게임패드 | ✓ | ✓ | – | – |
| 화면과 터치 | ✓ | – | ✓ | – |
| 전체 제어 | ✓ | ✓ | ✓ | ✓ |

어떤 권한으로도 클립보드, 파일 전송, 서버 명령은 사용할 수 없습니다.

</details>

### 얼마나 빠른가요?

그래픽 카드에는 전용 영상 인코더가 있어 각 프레임을 압축해 화면으로 바로 보냅니다. 초당 120프레임이면 한 프레임에 8.3밀리초를 쓸 수 있습니다. 4K 한 프레임에 걸리는 시간은 대략 이렇습니다.

| 그래픽 카드 | 4K 한 프레임 | 알맞은 화질 |
| --- | --- | --- |
| RTX 40 시리즈 | 3.4 ms | 4K 120프레임 |
| RTX 3060 | 4–5 ms | 4K 120프레임 |
| GTX 1060 | 7–8 ms | 4K 60프레임 또는 1440p 120프레임 |

같은 세대라면 보급형도 최상위 카드와 압축 속도가 비슷합니다. 여기에 네트워크와 화면의 지연이 더해집니다. 스트리밍이 느리면 PC, 네트워크, 기기 중 어디가 문제인지 Orrery가 알려 줍니다. 중간에 화면을 저장하거나 변환하는 서버는 없습니다.

## PC의 AI에게 TV 정리도 맡길 수 있습니다

Claude Code는 Studio PC에서 실행됩니다. 그 앞에서도, 연결된 어느 화면에서도 쓸 수 있습니다. 애드온을 설치하면 기기의 시스템을 살펴보고 바꿀 수 있습니다. Android 기기를 루팅할 필요는 없습니다. 승인하기 전에는 아무것도 바뀌지 않습니다.

MCP(Model Context Protocol)를 지원한다면 다른 AI도 쓸 수 있습니다.

### Claude Code로 Google TV 대청소

많은 TV는 부탁한 적 없는 것들로 가득 차서 옵니다. 스토어, 데모, 체험판 앱. 저절로 실행되어 얼마 없는 메모리를 차지합니다. TV를 연결하고 한마디만 하세요.

> Orrery로 내 TV를 정리하는 걸 도와줘.

Orrery에서 ‘AI에게 맡기기’를 골라도 됩니다.

1. **TV 상태를 살펴봅니다.** 메모리, 저장 공간, 설치된 모든 앱.
2. **무엇을 쓰는지 묻습니다.** 쓰는 것은 그대로 둡니다. 나머지는 어떤 앱인지, 끄면 무엇이 안 되는지 설명합니다.
3. **목록을 승인합니다.** 한 번에 최대 10개, 하나하나 이름을 보여 줍니다.
4. **모두 잘 작동하는지 확인합니다.** 홈 화면, 키보드, 스트리밍이 제대로 작동해야 다음으로 넘어갑니다.

마지막에는 메모리에 여유가 생기고 직접 고른 앱만 남습니다. 나머지는 삭제가 아니라 꺼 둔 것이라 언제든 되돌릴 수 있습니다.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.ko.webp">
    <img src="../../docs/images/addons-light.ko.webp" width="720" alt="남은 메모리가 적은 TV의 보고서와 이를 정리하는 애드온">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.ko.webp">
    <img src="../../docs/images/approve-light.ko.webp" width="720" alt="승인을 기다리는 AI의 변경 요청">
  </picture>
</p>

### 애드온

| 애드온 | 플랫폼 | 용도 |
| --- | --- | --- |
| [TV 보고서](../../addons/android-tv/device-insight) | Android TV, Google TV | 하드웨어, 소프트웨어, 영상 성능, 설정 읽기 |
| [TV 정리](../../addons/android-tv/system-debloat) | Android TV, Google TV | 필요 없는 앱을 끄고 다시 켜기 |

애드온을 만들려면 [애드온 프로토콜](../../sdk/PROTOCOL.md)을 참고하세요.

## 작동 방식

Orrery만 열면 됩니다. Studio PC에 필요한 것을 설치하고, 업데이트를 알려 주고, 기기마다 차근차근 안내합니다.

<p align="center"><img src="../../docs/images/parts.ko.svg" alt="Studio PC의 Orrery가 스트리밍 엔진, 내 AI, 로컬 네트워크, Tailscale, 각 기기의 Moonlight를 잇는다"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo): PC의 스트리밍 엔진
- [Moonlight](https://moonlight-stream.org): 각 기기의 앱
- [Tailscale](https://tailscale.com): 원격 연결

## 설치

요구 사항: 64비트 Windows 10 또는 11, 하드웨어 동영상 인코더가 있는 그래픽 카드.

1. [최신 릴리스](https://github.com/yulunwang/orrery/releases/latest)에서 `OrrerySetup.exe` (6 MB)를 내려받아 실행합니다. SmartScreen이 나타나면 **추가 정보**, **실행** 순서로 선택합니다.
2. 안내에 따라 설정합니다. 스트리밍 엔진이 설치되고, 원격 연결을 원하면 Tailscale도 설치됩니다.
3. **기기 추가** 버튼을 누르고 기기에 맞는 단계를 따릅니다.

> [!TIP]
> 기존에 설치된 Sunshine, Apollo, Vibepollo를 지원하며, 페어링된 기기는 그대로 유지됩니다.

## 보안

Orrery에는 계정도 원격 분석도 없습니다. 네트워크 노출 범위, 권한, 다운로드 검증 방법은 [SECURITY.md](../../SECURITY.md)를 참고하세요.

## 기여

버그 신고와 아이디어는 [Issues](https://github.com/yulunwang/orrery/issues)에, 애드온과 번역은 풀 리퀘스트로 보내 주세요. [CONTRIBUTING.md](../../CONTRIBUTING.md)를 참고하세요.

## 라이선스

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/yulunwang/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Orrery가 도움이 되었다면, GitHub의 별 하나가 다른 사람들이 찾는 데 힘이 됩니다.</p>
