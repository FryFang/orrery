<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>すべての画面を PC につなぎ、AI が管理する。</b></p>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <b>日本語</b> ·
  <a href="README.ko.md">한국어</a> ·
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

Orrery は、テレビ、スマホ、タブレット、ほかのパソコンを、ローカルまたはリモートで 1 台の Windows PC につなぎます。その PC を基盤に、AI が接続先デバイスのシステムを直接読み取り、変更できます。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.png">
  <img src="../../docs/images/home-light.png" alt="Orrery のデバイス一覧">
</picture>

## 機能

### ローカルとリモートの画面を接続

- **ローカルでもリモートでも**：同じネットワークでは直接、それ以外の場所では Tailscale の暗号化接続でつながります。ポート転送は不要です。
- **高画質**：最大 4K、毎秒 120 フレーム、HDR 対応。Android TV、Apple TV、iOS、Android、Windows、macOS、Linux で使えます。
- **表示モード**：デバイスを PC の画面の代わり、複製、拡張のいずれかとして使えます。切断後、PC の画面構成は元に戻ります。
- **デバイスごとの権限**：表示のみ、ゲームパッド、タッチ、フルコントロール。
- **どこからでも管理**：PC でもスマホでも管理でき、すべてのデバイスを一度に切断してロックできます。遅延の原因を調べる診断機能も内蔵しています。スマホを PC のタッチパッドとキーボードとしても使えます。

<details>
<summary>権限の詳細</summary>

| 権限 | 表示とアプリの起動 | ゲームパッド | タッチとマウス | キーボード |
| --- | :-: | :-: | :-: | :-: |
| 画面だけ | ✓ | – | – | – |
| 画面とゲームパッド | ✓ | ✓ | – | – |
| 画面とタップ | ✓ | – | ✓ | – |
| すべて操作 | ✓ | ✓ | ✓ | ✓ |

どの権限でも、クリップボード、ファイル転送、サーバーコマンドは使えません。

</details>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.png">
    <img src="../../docs/images/device-light.png" width="720" alt="デバイスのページ：権限と表示モード">
  </picture>
</p>

### AI でデバイスを制御

PC 上の AI は、アドオンを通じてデバイスのシステムに直接アクセスします。状態を読み取り、変更を提案し、実行します。

- **お使いの AI で**：Claude Code のほか、MCP（Model Context Protocol）対応のクライアントで動作します。
- **変更は必ず承認制**：Orrery は実行する内容をそのまま表示します。承認するまで何も変わりません。
- **拡張可能**：アドオンごとに、各プラットフォーム向けの機能を AI に追加します。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.png">
    <img src="../../docs/images/approve-light.png" width="720" alt="承認を待つ、AI からの変更の申請">
  </picture>
</p>

| アドオン | プラットフォーム | 用途 |
| --- | --- | --- |
| [Device insight](../../addons/android-tv/device-insight) | Android TV、Google TV | ハードウェア、ソフトウェア、映像性能、設定を読み取る |
| [System debloat](../../addons/android-tv/system-debloat) | Android TV、Google TV | 不要なアプリを無効にし、元に戻す |

アドオンの作り方は[アドオンのプロトコル](../../sdk/PROTOCOL.md)をご覧ください。

## インストール

必要なもの：64 ビットの Windows 10 または 11 と、ハードウェア動画エンコードに対応したグラフィックカード。

1. [最新リリース](https://github.com/yulunwang/orrery/releases/latest)から `OrrerySetup.exe`（6 MB） をダウンロードして実行します。SmartScreen が表示されたら、**詳細情報**、**実行** の順に選びます。
2. 画面の案内に沿って設定します。ストリーミングエンジンと、リモート接続を使う場合は Tailscale もインストールされます。
3. **デバイスを追加** を選び、デバイスに合わせた手順に進みます。

> [!TIP]
> 既存の Sunshine、Apollo、Vibepollo にも対応し、ペアリング済みのデバイスはそのまま残ります。

## 使用しているソフトウェア

- [Vibepollo](https://github.com/Nonary/Vibepollo)：PC 側のストリーミングエンジン
- [Moonlight](https://moonlight-stream.org)：各デバイスのアプリ
- [Tailscale](https://tailscale.com)：リモート接続

## セキュリティ

Orrery にはアカウントもテレメトリーもありません。ネットワークの公開範囲、権限、ダウンロードの検証方法は [SECURITY.md](../../SECURITY.md) をご覧ください。

## 貢献

不具合の報告やアイデアは [Issues](https://github.com/yulunwang/orrery/issues) へ、アドオンと翻訳はプルリクエストでお寄せください。詳しくは [CONTRIBUTING.md](../../CONTRIBUTING.md) をご覧ください。

## ライセンス

[Apache License 2.0](../../LICENSE)
