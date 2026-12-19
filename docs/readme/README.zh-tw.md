<p align="center"><img src="../../docs/images/hero.svg" alt=""></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>一台主機，每一塊螢幕。還有一個替你打理它們的 AI。</b></p>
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

把效能留在一台 Studio PC 上，把畫面送到任何地方：客廳的電視、沙發上的平板、遠端辦公用的筆電、手裡的手機。就像接了一條 HDMI 線，只是這條線能穿過牆，也能穿過城市。

Studio PC 就是你那台最強的 Windows 電腦。上面的 AI 還能照看它連接的裝置，比如讓一台越用越卡的 Google TV 重新變得輕快。

<p align="center"><img src="../../docs/images/screens.zh-tw.svg" alt="Studio PC，畫面出現在家裡、另一個家、手機和遠端辦公用的電腦上"></p>

## 能用來做什麼

| 例子 | 效果 |
| --- | --- |
| **電視就是你的遊戲機** | 在電視上選 Steam，Studio PC 裡的遊戲庫就以大螢幕模式開啟，拿起手把就能玩。電視上只要裝一個免費的 Moonlight。 |
| **平板就是第二台螢幕** | 放在桌邊就能用，不用接線。舊筆電也行。 |
| **輕裝出門** | 帶一台輕薄筆電，用的是 Studio PC 的顯示卡、軟體和檔案。 |
| **叫上朋友** | 朋友家的電視也能連進來。只給手把權限，週日自動到期。 |
| **問一句，就知道電視為什麼卡** | Studio PC 上的 AI 檢查它的記憶體、儲存空間和應用程式，直接告訴你原因。 |
| **[讓 Google TV 重新聽你的](#用-claude-code-幫-google-tv-做一次大掃除)** | AI 找出你從來不開的內建應用程式，等你同意後關掉。桌面清爽，記憶體空出來，這台 Android 電視上只留你要用的。 |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/home-dark.webp">
  <img src="../../docs/images/home-light.webp" alt="Orrery 的裝置清單">
</picture>

## 在家或出門，都是同一台主機

最高 4K 120 幀，支援 HDR。

- **在家，走區域網路**：Wi-Fi 或網路線都行，畫面不出家門。
- **出門，走網際網路**：由 Tailscale 全程加密，路由器不用開任何連接埠。
- **顯示方式隨你選**：接管主機畫面、同步顯示，或者多出一塊螢幕。中斷後，主機的桌面恢復原樣。
- **權限按螢幕給**：只看、手把、觸控或完全控制，還能設到期時間。
- **手機隨時接管**：查看每台裝置，鎖定主機，或者直接當觸控板和鍵盤。
- **你手上的裝置大多能用**：Android TV、Google TV、Apple TV、iOS、Android、Windows、macOS 和 Linux。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/device-dark.webp">
    <img src="../../docs/images/device-light.webp" width="560" alt="裝置頁面：權限和顯示方式">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/touchpad-dark.webp">
    <img src="../../docs/images/touchpad-light.webp" width="213" alt="手機當觸控板和鍵盤">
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

### 有多快

顯示卡裡有專門的影片編碼器，壓縮好每一幀就直接送到螢幕上。120 幀時，每一幀有 8.3 毫秒可用。壓縮一幀 4K 畫面，大約需要：

| 顯示卡 | 壓縮一幀 4K | 適合 |
| --- | --- | --- |
| RTX 40 系列 | 3.4 ms | 4K 120 幀 |
| RTX 3060 | 4–5 ms | 4K 120 幀 |
| GTX 1060 | 7–8 ms | 4K 60 幀或 1440p 120 幀 |

同一代顯示卡，入門型號和旗艦的編碼速度差不多。網路和螢幕還會帶來各自的延遲。串流變慢時，Orrery 會告訴你問題出在主機、網路還是裝置。畫面中途不經過任何儲存或轉換它的伺服器。

## Studio PC 上的 AI，也能照看你的裝置

Claude Code 在 Studio PC 上執行。坐在電腦前，或者從任何一塊連接的螢幕上，都能跟它說話。有了 Add-on，它能看懂裝置的系統，也能動手調整。Android 夠開放，不需要 root。每一處改動，都等你點頭。

也可以換成別的 AI，只要它支援 MCP（Model Context Protocol）。

### 用 Claude Code 幫 Google TV 做一次大掃除

很多電視一買回來就裝滿了你沒要過的東西：商店、展示、試用軟體。它們自己啟動，占著本來就不多的記憶體。連上電視，說一句話：

> 請用 Orrery 幫我清理電視。

也可以在 Orrery 裡點「交給你的 AI」。

1. **先摸清情況**：看記憶體、儲存空間和裝了哪些應用程式。
2. **問你平時用什麼**：你用的，一個不動。其餘的，先講清楚是什麼、關掉會少什麼。
3. **你點頭才動手**：一次最多 10 個，名單列得清清楚楚。
4. **每一輪都檢查**：主畫面、鍵盤和 Moonlight 都正常，才繼續下一輪。

最後留下的，是清爽的桌面、空出來的記憶體，和你自己選的應用程式。其餘的只是關閉，沒有刪除，想要哪個隨時能恢復。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/addons-dark.webp">
    <img src="../../docs/images/addons-light.webp" width="720" alt="一台記憶體所剩不多的電視的報告，以及清理它的 Add-on">
  </picture>
</p>
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/images/approve-dark.webp">
    <img src="../../docs/images/approve-light.webp" width="720" alt="AI 申請的修改，等待批准">
  </picture>
</p>

### Add-on

| Add-on | 平台 | 用途 |
| --- | --- | --- |
| [電視報告](../../addons/android-tv/device-insight) | Android TV、Google TV | 讀取硬體、系統、影片能力和設定 |
| [清理電視](../../addons/android-tv/system-debloat) | Android TV、Google TV | 停用不需要的應用程式，並可恢復 |

開發 Add-on，請參閱 [Add-on 協定](../../sdk/PROTOCOL.md)。

## 背後的結構

你只需要開啟 Orrery。它在 Studio PC 上裝好各個部分，有新版時提供更新，再一步步帶你連上每台裝置。

<p align="center"><img src="../../docs/images/parts.zh-tw.svg" alt="Studio PC 上的 Orrery 把串流引擎、你的 AI、區域網路、Tailscale 和每台裝置上的 Moonlight 串在一起"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo)：主機上的串流引擎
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
