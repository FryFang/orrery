<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>PC は家に、デスクトップは旅に。行く先々の画面が、見ちがえる。</b><br>あなたのいる場所が、Studio になる。どの画面の向こうにも、いちばんの PC と AI。</p>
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

Studio PC とは、手持ちの中でいちばんいい PC のこと。ゲームも仕事も、Claude Code のような AI も、すべてそこにあります。リビングのテレビ、ソファのタブレット、リモートワークのノート PC、手元のスマホを開けば、すぐに続きから。

Studio PC には Windows が必要です。遅くなった Google TV の掃除も、その AI に頼めます。

<p align="center"><img src="../../docs/images/screens.ja.svg" alt="Studio PC と、家、リモートワーク、別の家、スマホの画面に映るその画面"></p>

## できること

| 例 | どうなるか |
| --- | --- |
| **PC のゲームをテレビで遊ぶ** | テレビで Steam を選ぶと、ライブラリが Big Picture モードで開きます。あとはゲームパッドを持つだけ。 |
| **タブレットがモニターになる** | 机に置くだけで、ケーブルは不要。古いノート PC でも使えます。 |
| **重いノート PC は家に置いていく** | 薄いノート PC 1 台で、Studio PC のグラフィックスカード、ソフト、ファイルが使えます。 |
| **友だちも遊べる** | 友だちの家のテレビからつながります。ゲームパッドだけを許可して、日曜日までにすることもできます。 |
| **テレビが遅い理由を聞く** | Studio PC の AI がメモリ、ストレージ、アプリを調べて、原因を教えてくれます。 |
| **[いらない最初からのアプリをオフに](#claude-code-で-google-tv-を大掃除)** | Google TV に最初から入っていて一度も開かないアプリを AI が見つけ、あなたが同意したらオフにします。メモリに空きができ、使うアプリだけが残ります。 |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.ja.webp">
  <img src="../../docs/images/home-light.ja.webp" alt="Orrery のデバイス一覧">
</picture>

## 家でも外でも、同じ PC

最大 4K・毎秒 120 フレーム、HDR 対応。

- **家ではローカルネットワーク（LAN）**：Wi-Fi でも有線でも。映像は家の外に出ません。
- **外ではインターネット**：Tailscale が暗号化し、ルーターのポートを開ける必要はありません。
- **表示方法は自由**：PC の画面を引き継ぐ、同じものを映す、画面を 1 つ増やす。切断すると PC のデスクトップは元どおりです。
- **権限は画面ごと**：見るだけ、ゲームパッド、タッチ、フルコントロール。期限も付けられます。
- **スマホから管理できる**：デバイスの確認、PC のロック、タッチパッドとキーボードとしての利用。
- **手持ちのデバイスで使える**：Android TV、Google TV、Apple TV、iOS、Android、Windows、macOS、Linux。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.ja.webp">
    <img src="../../docs/images/device-light.ja.webp" width="560" alt="デバイスのページ：権限と表示モード">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.ja.webp">
    <img src="../../docs/images/touchpad-light.ja.webp" width="213" alt="タッチパッドとキーボードとして使うスマホ">
  </picture>
</p>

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

### どのくらい速い？

グラフィックスカードには専用の映像エンコーダーがあり、各フレームを圧縮してそのまま画面へ送ります。毎秒 120 フレームなら、1 フレームに使えるのは 8.3 ミリ秒。4K の 1 フレームにかかる時間は、およそ次のとおりです。

| グラフィックスカード | 4K の 1 フレーム | 向いている画質 |
| --- | --- | --- |
| RTX 40 シリーズ | 3.4 ms | 4K・毎秒 120 フレーム |
| RTX 3060 | 4–5 ms | 4K・毎秒 120 フレーム |
| GTX 1060 | 7–8 ms | 4K・毎秒 60 フレーム、または 1440p・120 フレーム |

同じ世代なら、手頃なカードも上位のカードも圧縮の速さはほぼ同じです。これにネットワークと画面の遅れが加わります。遅いときは、PC、ネットワーク、デバイスのどこが原因かを Orrery が教えます。途中で映像を保存したり変換したりするサーバーはありません。

## PC の AI に、テレビの手入れも頼める

Claude Code は Studio PC で動きます。その前でも、つないだどの画面からでも使えます。アドオンを入れると、デバイスのシステムを調べて変更できます。Android の root 化は不要です。あなたが承認するまで、何も変わりません。

MCP（Model Context Protocol）に対応していれば、ほかの AI も使えます。

### Claude Code で Google TV を大掃除

多くのテレビには、頼んでもいないものが最初から詰まっています。ストア、デモ、お試しアプリ。勝手に起動して、少ないメモリを占めます。テレビをつないで、ひとこと伝えます。

> Orrery を使ってテレビを片づけるのを手伝って。

Orrery で「AI に任せる」を選んでもかまいません。

1. **テレビの状態を調べる**：メモリ、ストレージ、入っているすべてのアプリ。
2. **使うものをたずねる**：使っているものはそのまま。ほかは、何のアプリか、オフにすると何が使えなくなるかを説明します。
3. **あなたがリストを承認する**：一度に最大 10 個、1 つずつ名前を示します。
4. **問題なく動くか確かめる**：ホーム画面、キーボード、ストリーミングが動くことを確認してから次へ進みます。

最後には、メモリの空きが増え、自分で選んだアプリだけが残ります。ほかのアプリは削除ではなくオフにしただけなので、いつでも戻せます。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.ja.webp">
    <img src="../../docs/images/addons-light.ja.webp" width="720" alt="空きメモリの少ないテレビのレポートと、それを片づけるアドオン">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.ja.webp">
    <img src="../../docs/images/approve-light.ja.webp" width="720" alt="承認を待つ、AI からの変更の申請">
  </picture>
</p>

### アドオン

| アドオン | プラットフォーム | 用途 |
| --- | --- | --- |
| [テレビレポート](../../addons/android-tv/device-insight) | Android TV、Google TV | ハードウェア、ソフトウェア、映像性能、設定を読み取る |
| [テレビを整理](../../addons/android-tv/system-debloat) | Android TV、Google TV | 不要なアプリを無効にし、元に戻す |

アドオンの作り方は[アドオンのプロトコル](../../sdk/PROTOCOL.md)をご覧ください。

## しくみ

開くのは Orrery だけ。Studio PC に必要なものを入れ、更新を知らせ、デバイスごとに手順を案内します。

<p align="center"><img src="../../docs/images/parts.ja.svg" alt="Studio PC の Orrery が、ストリーミングエンジン、あなたの AI、ローカルネットワーク、Tailscale、各デバイスの Moonlight をつなぐ"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo)：PC 側のストリーミングエンジン
- [Moonlight](https://moonlight-stream.org)：各デバイスのアプリ
- [Tailscale](https://tailscale.com)：リモート接続

## インストール

必要なもの：64 ビットの Windows 10 または 11 と、ハードウェア動画エンコードに対応したグラフィックカード。

1. [最新リリース](https://github.com/yulunwang/orrery/releases/latest)から `OrrerySetup.exe`（6 MB） をダウンロードして実行します。SmartScreen が表示されたら、**詳細情報**、**実行** の順に選びます。
2. 画面の案内に沿って設定します。ストリーミングエンジンと、リモート接続を使う場合は Tailscale もインストールされます。
3. **デバイスを追加** を選び、デバイスに合わせた手順に進みます。

> [!TIP]
> 既存の Sunshine、Apollo、Vibepollo にも対応し、ペアリング済みのデバイスはそのまま残ります。

## セキュリティ

Orrery にはアカウントもテレメトリーもありません。ネットワークの公開範囲、権限、ダウンロードの検証方法は [SECURITY.md](../../SECURITY.md) をご覧ください。

## 貢献

不具合の報告やアイデアは [Issues](https://github.com/yulunwang/orrery/issues) へ、アドオンと翻訳はプルリクエストでお寄せください。詳しくは [CONTRIBUTING.md](../../CONTRIBUTING.md) をご覧ください。

## ライセンス

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/yulunwang/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Orrery がお役に立ったら、GitHub のスターがほかの人に届く助けになります。</p>
