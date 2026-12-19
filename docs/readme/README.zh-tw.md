<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>把所有螢幕連到你的電腦，讓 AI 來管理它們。</b></p>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <b>繁體中文</b> ·
  <a href="README.ja.md">日本語</a> ·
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

Orrery 把電視、手機、平板和其他電腦，從本地或遠端連接到你的 Windows 主機。以這台主機為支撐，AI 可以直接讀取和修改這些裝置的系統。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.png">
  <img src="../../docs/images/home-light.png" alt="Orrery 的裝置清單">
</picture>

## 功能

### 連接本地和遠端螢幕

- **本地、遠端都能連**：在同一網路內直接連線，在其他地方透過 Tailscale 加密連線，不需要設定連接埠轉送。
- **高畫質**：最高 4K 120 幀，支援 HDR。可用於 Android TV、Apple TV、iOS、Android、Windows、macOS 和 Linux。
- **多種顯示方式**：裝置可以取代主機螢幕、鏡像主機螢幕，或作為延伸螢幕。中斷連線後，主機會自動恢復原來的螢幕配置。
- **依裝置設定權限**：僅觀看、手把、觸控或完全控制。
- **隨時管理**：在主機或手機上管理所有裝置，可以一鍵全部中斷並鎖定。內建診斷，能查出串流卡頓的來源。手機還可以當這台電腦的觸控板和鍵盤。

<details>
<summary>各權限的具體範圍</summary>

| 權限 | 觀看和開啟應用程式 | 手把 | 觸控和滑鼠 | 鍵盤 |
| --- | :-: | :-: | :-: | :-: |
| 只看畫面 | ✓ | – | – | – |
| 看畫面和用手把 | ✓ | ✓ | – | – |
| 看畫面和點按 | ✓ | – | ✓ | – |
| 完全控制 | ✓ | ✓ | ✓ | ✓ |

任何權限都不能使用剪貼簿、傳輸檔案或執行伺服器命令。

</details>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.png">
    <img src="../../docs/images/device-light.png" width="720" alt="裝置頁面：權限和顯示方式">
  </picture>
</p>

### 用 AI 控制裝置

主機上的 AI 透過 Add-on 直接存取裝置的系統：讀取裝置狀態，提出修改建議，並負責執行。

- **使用你自己的 AI**：支援 Claude Code，以及任何 MCP（Model Context Protocol）用戶端。
- **每次修改都由你批准**：Orrery 會列出將要執行的具體內容，你同意之前不會做任何更動。
- **可以擴充**：每個 Add-on 都為 AI 增加一項針對某個平台的能力。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.png">
    <img src="../../docs/images/approve-light.png" width="720" alt="AI 申請的修改，等待批准">
  </picture>
</p>

| Add-on | 平台 | 用途 |
| --- | --- | --- |
| [Device insight](../../addons/android-tv/device-insight) | Android TV、Google TV | 讀取硬體、系統、影片能力和設定 |
| [System debloat](../../addons/android-tv/system-debloat) | Android TV、Google TV | 停用不需要的應用程式，並可恢復 |

開發 Add-on，請參閱 [Add-on 協定](../../sdk/PROTOCOL.md)。

## 安裝

系統需求：64 位元 Windows 10 或 11，以及支援硬體視訊編碼的顯示卡。

1. 從[最新版本](https://github.com/yulunwang/orrery/releases/latest)下載 `OrrerySetup.exe`（6 MB） 並執行。如果出現 SmartScreen 提示，選擇**其他資訊**，再選擇**仍要執行**。
2. 依照精靈完成設定。它會安裝串流引擎；需要遠端連線時，還會安裝 Tailscale。
3. 按一下**新增裝置**，依照對應裝置的步驟操作。

> [!TIP]
> 支援現有的 Sunshine、Apollo 和 Vibepollo，已配對的裝置會保留。

## 基於

- [Vibepollo](https://github.com/Nonary/Vibepollo)：主機上的串流引擎
- [Moonlight](https://moonlight-stream.org)：各裝置上的應用程式
- [Tailscale](https://tailscale.com)：遠端連線

## 安全

Orrery 沒有帳號，也沒有遙測。網路暴露範圍、權限和下載驗證方法，請參閱 [SECURITY.md](../../SECURITY.md)。

## 參與貢獻

歡迎在 [Issues](https://github.com/yulunwang/orrery/issues) 回報問題和想法，也歡迎透過 PR 提交 Add-on 和翻譯。請參閱 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 授權條款

[Apache License 2.0](../../LICENSE)
