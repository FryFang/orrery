<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>모든 화면을 PC에 연결하고, AI로 관리하세요.</b></p>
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

Orrery는 TV, 휴대폰, 태블릿, 다른 컴퓨터를 로컬 또는 원격으로 한 대의 Windows PC에 연결합니다. 이 PC를 기반으로 AI가 연결된 기기의 시스템을 직접 읽고 변경할 수 있습니다.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.png">
  <img src="../../docs/images/home-light.png" alt="Orrery의 기기 목록">
</picture>

## 기능

### 로컬 및 원격 화면 연결

- **로컬과 원격 모두.** 같은 네트워크에서는 직접, 다른 곳에서는 Tailscale의 암호화된 연결로 접속합니다. 포트 포워딩은 필요 없습니다.
- **고화질.** 최대 4K, 초당 120프레임, HDR을 지원합니다. Android TV, Apple TV, iOS, Android, Windows, macOS, Linux에서 쓸 수 있습니다.
- **표시 방식.** 기기가 PC 화면을 대신하거나, 복제하거나, 확장할 수 있습니다. 연결을 끊으면 PC의 화면 구성이 원래대로 돌아옵니다.
- **기기별 권한.** 보기 전용, 게임패드, 터치, 전체 제어.
- **원격 관리.** PC나 휴대폰에서 관리하고, 모든 기기를 한 번에 끊고 잠글 수 있습니다. 내장 진단으로 스트리밍이 느려진 원인도 확인할 수 있습니다. 휴대폰을 PC의 터치패드와 키보드로도 쓸 수 있습니다.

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

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.png">
    <img src="../../docs/images/device-light.png" width="720" alt="기기 페이지: 권한과 표시 방식">
  </picture>
</p>

### AI로 기기 제어

PC의 AI가 애드온을 통해 기기의 시스템에 직접 접근합니다. 기기 상태를 읽고, 변경을 제안하고, 실행합니다.

- **쓰던 AI 그대로.** Claude Code와 모든 MCP(Model Context Protocol) 클라이언트를 지원합니다.
- **모든 변경은 승인 후에.** Orrery가 실행할 내용을 그대로 보여 줍니다. 동의하기 전에는 아무것도 바뀌지 않습니다.
- **확장 가능.** 애드온마다 특정 플랫폼을 위한 기능을 AI에 더합니다.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.png">
    <img src="../../docs/images/approve-light.png" width="720" alt="승인을 기다리는 AI의 변경 요청">
  </picture>
</p>

| 애드온 | 플랫폼 | 용도 |
| --- | --- | --- |
| [Device insight](../../addons/android-tv/device-insight) | Android TV, Google TV | 하드웨어, 소프트웨어, 영상 성능, 설정 읽기 |
| [System debloat](../../addons/android-tv/system-debloat) | Android TV, Google TV | 필요 없는 앱을 끄고 다시 켜기 |

애드온을 만들려면 [애드온 프로토콜](../../sdk/PROTOCOL.md)을 참고하세요.

## 설치

요구 사항: 64비트 Windows 10 또는 11, 하드웨어 동영상 인코더가 있는 그래픽 카드.

1. [최신 릴리스](https://github.com/yulunwang/orrery/releases/latest)에서 `OrrerySetup.exe` (6 MB)를 내려받아 실행합니다. SmartScreen이 나타나면 **추가 정보**, **실행** 순서로 선택합니다.
2. 안내에 따라 설정합니다. 스트리밍 엔진이 설치되고, 원격 연결을 원하면 Tailscale도 설치됩니다.
3. **기기 추가** 버튼을 누르고 기기에 맞는 단계를 따릅니다.

> [!TIP]
> 기존에 설치된 Sunshine, Apollo, Vibepollo를 지원하며, 페어링된 기기는 그대로 유지됩니다.

## 기반 소프트웨어

- [Vibepollo](https://github.com/Nonary/Vibepollo): PC의 스트리밍 엔진
- [Moonlight](https://moonlight-stream.org): 각 기기의 앱
- [Tailscale](https://tailscale.com): 원격 연결

## 보안

Orrery에는 계정도 원격 분석도 없습니다. 네트워크 노출 범위, 권한, 다운로드 검증 방법은 [SECURITY.md](../../SECURITY.md)를 참고하세요.

## 기여

버그 신고와 아이디어는 [Issues](https://github.com/yulunwang/orrery/issues)에, 애드온과 번역은 풀 리퀘스트로 보내 주세요. [CONTRIBUTING.md](../../CONTRIBUTING.md)를 참고하세요.

## 라이선스

[Apache License 2.0](../../LICENSE)
