# T5 當日可買進金額試算

依券商 T5 規則，按交易日記錄客戶的銀行餘額、交割金額、卡住的錢等數字，算出「有 T5」與「沒 T5」的當日可買進金額，並產生可截圖給客戶的卡片（近三個交易日＋明日預測，交割日自動 T+2）。

## 目前版本

**v2.2.1（2026-12-07）**：exe 和手機網頁的標題下方都會顯示版本號；GitHub 上有新版時會出現「有新版本」的連結。

| 版本 | 日期 | 內容 |
|---|---|---|
| v2.2.1 | 2026-12-07 | 客戶卡片：「今日／明日預估」標籤放在日期旁、日期放大；金額框變小；「明日預測」改為「明日預估」；金額很大時自動縮排不超出卡片 |
| v2.2.0 | 2026-12-07 | exe 和網頁加上 T5 圖示；自付款改為 D-1，T5 手續費改為 D-2（排在 D-1 後面，自動計算）；客戶卡片：已過日期灰色、凸顯今日與明日預測；新客戶空白提示；手機版不再左右超出；計算明細和設定收合 |
| v2.1.0 | 2026-12-07 | 刪除改為可復原（「已刪除」區）；exe 每天自動備份到 t5-backups 資料夾（保留 60 天）；可下載／還原備份檔；T5 手續費（萬分之一）獨立一欄；Enter 跳到下一格 |
| v2.0.0 | 2026-12-07 | 改用 Excel 公式：L、M 用前一交易日的 H、I；F 為每日金額、在 T5 循環內累加；每日保存銀行餘額；加入版本號 |
| v1.x | 2026-12-05～07 | 舊版公式（三者取最低）、客戶卡片、GitHub 同步 |

## 下載

直接下載：[T5-buying-power.exe](../../raw/main/T5-buying-power.exe)

（或在檔案列表點 `T5-buying-power.exe`，再按右上角的下載按鈕。）

## 使用方式（Windows）

1. 把 exe 放在固定的資料夾，點兩下開啟；瀏覽器會自動打開操作畫面。
2. 使用期間保持黑色視窗開著，關閉視窗即結束程式。
3. 資料存在 exe 旁的 `t5data.json`（每次存檔前備份為 `t5data.json.bak`，另外每天一份存在 `t5-backups` 資料夾，保留 60 天）。
4. 第一次執行若出現「Windows 已保護您的電腦」，按「其他資訊」→「仍要執行」。

## 手機網頁

https://mia1688.github.io/t5-buying-power/ （需在 repo 的 Settings → Pages 開啟：Branch 選 `main`、資料夾選 `/docs`）

## GitHub 自動同步

電腦 exe 和手機網頁都連到同一個**私人** repo（預設 `Mia1688/t5-data`），資料存在其中的 `data.json`，約 20 秒內自動同步；切回頁面時也會立即同步。

1. 建立金鑰：GitHub → Settings → Developer settings → Personal access tokens → **Fine-grained tokens** → Generate new token
   - Repository access：Only select repositories → 選 `t5-data`
   - Permissions → Repository permissions → **Contents：Read and write**
2. 在電腦和手機的輸入區下方「GitHub 自動同步」，填 repo 名稱與金鑰，按「連線並同步」。
3. 金鑰只存在該裝置的瀏覽器；到期後重新產生並再貼一次。

同一天的紀錄以較新的更新時間為準，刪除也會同步。

## 手動同步（不連 GitHub 時）

輸入區最下方：「匯出同步碼」→ 用 LINE 傳給自己 → 另一邊貼上按「匯入並合併」。

## 計算方式

- T5 可借 = min（T 日交割款、T 日現股買進、T+1 賣出）− 卡住的錢（銀行餘額 ≥ 交割金額時 T5 不啟動，以 0 計）
- 自付 = 交割金額 − T5 可借
- 有 T5 可買進 = 銀行餘額 − 自付
- 沒 T5 可買進 = 銀行餘額 − 交割金額

試算僅供參考，實際以券商系統為準。

## 自行編譯

需要 Go 1.24 以上：`./build.sh`，輸出在 `dist/`，並同時更新 `docs/` 與根目錄的 `T5-buying-power.exe`。

- `web/buying-power.html`：頁面原始檔（手機網頁、exe 共用）
- `docs/index.html`：GitHub Pages 手機網頁，由 build.sh 產生
- `app/`：exe 的本機伺服器（127.0.0.1:18765），`app/index.html` 由 build.sh 產生
