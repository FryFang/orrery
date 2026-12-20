<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>電腦在家，桌面隨行。所到之屏，煥然一新。</b><br>人在哪裡，Studio 就在哪裡。每個螢幕背後，都是你最強的電腦和 AI。</p>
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

Studio PC 就是你最好的那台電腦，遊戲、工作、檔案，還有 Claude Code 這樣的 AI，都在上面。客廳的電視、沙發上的平板、遠端辦公的筆電、手裡的手機，打開就能接著用。

Studio PC 需要是 Windows 電腦。Google TV 用久了變慢，也可以讓電腦上的 AI 幫忙清理。

<p align="center"><img src="../../docs/images/screens.zh-tw.svg" alt="Studio PC，畫面出現在家裡、另一個家、手機和遠端辦公用的電腦上"></p>

## 能用來做什麼

| 例子 | 效果 |
| --- | --- |
| **在電視上玩電腦裡的遊戲** | 在電視上選 Steam，遊戲庫就會以大螢幕模式開啟，拿起手把就能玩。 |
| **平板當第二台螢幕** | 放在桌邊就能用，不用接線。舊筆電也行。 |
| **出門不用背重筆電** | 帶台輕薄筆電就行，顯示卡、軟體、檔案都用家裡 Studio PC 上的。 |
| **讓朋友也來玩** | 朋友在自己家的電視上就能連進來。可以只讓對方用手把，再設成週日到期。 |
| **電視變慢，先問問 AI** | Studio PC 上的 AI 會查電視的記憶體、儲存空間和應用程式，告訴你慢在哪裡。 |
| **[關掉電視內建的那堆應用程式](#用-claude-code-幫-google-tv-做一次大掃除)** | AI 會找出 Google TV 上那些你從來不開的內建應用程式，你同意了它才關。記憶體空出來，只剩你要用的。 |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.zh-tw.webp">
  <img src="../../docs/images/home-light.zh-tw.webp" alt="Orrery 的裝置清單">
</picture>

## 在家、在外面，用的都是同一台電腦

最高 4K 120 幀，支援 HDR。

- **在家，走區域網路**：Wi-Fi 或網路線都行，畫面不出家門。
- **在外面，走網際網路**：由 Tailscale 加密，不用在路由器上開連接埠。
- **三種顯示方式**：只用這個螢幕、和電腦一樣，或者多一個螢幕。中斷連線後，電腦的螢幕會恢復原樣。
- **每台裝置單獨設權限**：只看畫面、用手把、能點按，或者完全控制，還能設到期時間。
- **用手機就能管**：看有哪些裝置連著，鎖定電腦，或者把手機當觸控板和鍵盤。
- **你手上的裝置大多能用**：Android TV、Google TV、Apple TV、iOS、Android、Windows、macOS 和 Linux。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.zh-tw.webp">
    <img src="../../docs/images/device-light.zh-tw.webp" width="560" alt="裝置頁面：權限和顯示方式">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.zh-tw.webp">
    <img src="../../docs/images/touchpad-light.zh-tw.webp" width="213" alt="手機當觸控板和鍵盤">
  </picture>
</p>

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

### 速度怎麼樣

顯示卡裡有專門壓縮影片的硬體，每一幀壓好就直接傳給螢幕。要跑 120 幀，每幀最多只有 8.3 毫秒。壓一幀 4K 畫面大約要：

| 顯示卡 | 壓縮一幀 4K | 適合 |
| --- | --- | --- |
| RTX 40 系列 | 3.4 ms | 4K 120 幀 |
| RTX 3060 | 4–5 ms | 4K 120 幀 |
| GTX 1060 | 7–8 ms | 4K 60 幀或 1440p 120 幀 |

同一代的顯示卡，入門和高階在這件事上差不多快。網路和螢幕也會有一點延遲。要是卡了，Orrery 會告訴你是電腦、網路還是裝置的問題。畫面傳輸途中不會被任何伺服器儲存或轉碼。

## 電腦上的 AI，也能幫你整理電視

Claude Code 裝在 Studio PC 上，坐在電腦前能用，在任何一個連著的螢幕上也能用。裝了 Add-on，它就能查看裝置的系統，也能動手改。Android 裝置不用 root。每次改動都要你先批准。

也可以換成別的 AI，只要它支援 MCP（Model Context Protocol）。

### 用 Claude Code 幫 Google TV 做一次大掃除

很多電視買回來就帶著一堆你沒要過的東西：各種商店、展示程式、試用軟體。它們會自己啟動，把本來就不大的記憶體占滿。連上電視，跟 AI 說一句：

> 請用 Orrery 幫我清理電視。

也可以在 Orrery 裡點「交給你的 AI」。

1. **先看看電視的情況**：記憶體和儲存空間還剩多少，裝了哪些應用程式。
2. **問你平時用什麼**：你在用的都留著。其他的，它會告訴你是做什麼的，關了會少什麼。
3. **你批准了才關**：一次最多 10 個，每個都寫明名稱。
4. **關完檢查一遍**：主畫面、鍵盤和串流都正常，才會接著關下一批。

最後電視上只剩你自己選的應用程式，記憶體也寬裕了。其他的只是關掉，沒有刪，想用哪個隨時能開回來。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.zh-tw.webp">
    <img src="../../docs/images/addons-light.zh-tw.webp" width="720" alt="一台記憶體所剩不多的電視的報告，以及清理它的 Add-on">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.zh-tw.webp">
    <img src="../../docs/images/approve-light.zh-tw.webp" width="720" alt="AI 申請的修改，等待批准">
  </picture>
</p>

### Add-on

| Add-on | 平台 | 用途 |
| --- | --- | --- |
| [電視報告](../../addons/android-tv/device-insight) | Android TV、Google TV | 讀取硬體、系統、影片能力和設定 |
| [清理電視](../../addons/android-tv/system-debloat) | Android TV、Google TV | 停用不需要的應用程式，並可恢復 |

開發 Add-on，請參閱 [Add-on 協定](../../sdk/PROTOCOL.md)。

## 它是怎麼運作的

平時只用打開 Orrery。要用到的軟體，它會在 Studio PC 上裝好，有新版會提醒你，新增裝置時也會一步步教你。

<p align="center"><img src="../../docs/images/parts.zh-tw.svg" alt="Studio PC 上的 Orrery 把串流引擎、你的 AI、區域網路、Tailscale 和每台裝置上的 Moonlight 串在一起"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo)：Studio PC 上的串流引擎
- [Moonlight](https://moonlight-stream.org)：各裝置上的應用程式
- [Tailscale](https://tailscale.com)：遠端連線

## 安裝

系統需求：64 位元 Windows 10 或 11，以及支援硬體視訊編碼的顯示卡。

1. 從[最新版本](https://github.com/yulunwang/orrery/releases/latest)下載 `OrrerySetup.exe`（6 MB） 並執行。如果出現 SmartScreen 提示，選擇**其他資訊**，再選擇**仍要執行**。
2. 依照精靈完成設定。它會安裝串流引擎；需要遠端連線時，還會安裝 Tailscale。
3. 按一下**新增裝置**，依照對應裝置的步驟操作。

> [!TIP]
> 支援現有的 Sunshine、Apollo 和 Vibepollo，已配對的裝置會保留。

## 安全

Orrery 沒有帳號，也沒有遙測。網路暴露範圍、權限和下載驗證方法，請參閱 [SECURITY.md](../../SECURITY.md)。

## 參與貢獻

歡迎在 [Issues](https://github.com/yulunwang/orrery/issues) 回報問題和想法，也歡迎透過 PR 提交 Add-on 和翻譯。請參閱 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 授權條款

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/yulunwang/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>如果 Orrery 幫到了你，點個星標能讓更多人找到它。</p>
