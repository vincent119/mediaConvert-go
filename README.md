# MediaConvert Go

這個 Go 命令列工具會掃描 Amazon S3 上的影片與多語系 WebVTT 字幕，逐集向 AWS MediaConvert 提交轉檔任務，將 HLS 串流檔案寫入目的 S3 儲存桶。

已有執行檔的使用者可以從[執行前準備](#執行前準備)開始。需要自行建置時，請先看[安裝與編譯](#安裝與編譯)。

> **執行前請確認帳號、區域與目的儲存桶。** UAT 和正式環境都會提交實際任務並產生費用。`-d` 會額外印出設定和任務 JSON，仍會提交任務。

## 轉檔流程

```mermaid
flowchart TD
    A[讀取參數與 YAML 設定] --> B[使用本機 AWS 設定連線]
    B --> C[列出影片並比對字幕資料夾]
    C --> D[查詢或建立 MediaConvert 佇列]
    D --> E[逐集提交任務並記錄 Job ID]
    E --> F[命令列工具結束]
    E --> G[MediaConvert 在背景轉檔]
    G --> H[將 HLS 寫入目的 S3 儲存桶]
```

## 執行前準備

1. 在目前的終端機載入團隊的本機 AWS 腳本，設定認證、Profile 與 Region。程式使用 AWS SDK 載入本機設定，請勿依賴 `base.yaml` 的 `MediaConvert.Region` 切換區域。
2. 若已安裝 AWS CLI，可用下列指令確認登入身分和設定來源。切換 `-e` 只會選擇 YAML 中的儲存桶，不會切換 AWS 帳號。
3. 從包含 `config/` 的目錄執行。若只拿到執行檔，請一併取得下列兩份設定檔並保留相對路徑。

```bash
aws sts get-caller-identity
aws configure list
```

| 設定檔 | 執行前確認 |
| --- | --- |
| [config/base.yaml](config/base.yaml) | 檢查 `AwsConfig` 下所選環境的 `S3BucketSource`、`S3BucketDestination`，以及 `Languages` 的語系與資料夾對應 |
| [config/hls_config.yaml](config/hls_config.yaml) | 檢查 `MediaConvertConf.Role` 和第一個輸出群組的影片規格、音訊編碼及 HLS 分段設定 |

執行身分需能列出來源 S3 物件、查詢 MediaConvert 端點與佇列、提交任務，並能透過 `iam:PassRole` 傳遞指定的服務角色。若需建立 `MyMediaConvertQueue`，還需要建立佇列的權限。MediaConvert 服務角色需能讀取影片和字幕，並寫入目的儲存桶。

## S3 來源目錄

以下範例包含兩集影片、英文與繁體中文字幕。劇目目錄對應 `-p`，影片子目錄對應 `-m`，字幕目錄和影片目錄位於同一層。

```text
s3://<來源儲存桶>/
└── 2025-03-06_001/B012-龙王令之万古龙帝/
    ├── 中文视频-无字幕版/
    │   ├── 1.mp4
    │   └── 2.mp4
    ├── eng/
    │   ├── eng_1.vtt
    │   └── eng_2.vtt
    └── zh-Hant/
        ├── zh-Hant_1.vtt
        └── zh-Hant_2.vtt
```

- 影片從 `1.mp4` 起連續編號，不補零。程式以列出的物件數推算集數，請移除影片目錄中的其他檔案、子目錄及空白資料夾標記。若只有 `1.mp4` 和 `3.mp4`，程式會提交第 1、2 集，漏掉第 3 集。
- 至少要有一個符合 `Languages` 設定的字幕目錄。每個偵測到的語系都要備齊每一集的字幕，程式不會逐檔確認字幕是否存在。
- 字幕路徑固定為 `<s3FolderName>/<語系鍵>_<集數>.vtt`。目前修改 YAML 的 `filePattern` 不會改變檔名規則。
- 影片和語系清單都只讀取 S3 第一頁。若清單跨頁，後續項目會遺漏。

## 使用方式

| 參數 | 必填 | 預設值 | 說明 |
| --- | --- | --- | --- |
| `-e`、`--env` | 否 | `uat` | 選擇 `uat` 或 `prod` |
| `-p`、`--S3-prefix` | 是 | 無 | 劇目相對路徑，不含儲存桶名稱 |
| `-m`、`--media-prefix` | 是 | 無 | 劇目下的影片子目錄 |
| `-i`、`--theater-id` | 是 | 無 | 用於輸出路徑的劇目 ID |
| `-d`、`--debug` | 否 | `false` | 印出除錯資訊，包含任務 JSON |

`-p` 和 `-m` 的開頭與結尾都不要加 `/`，避免組出含重複斜線的 S3 路徑。

### UAT 範例

確認來源目錄和劇目 ID 後，使用以下指令提交。若直接從原始碼執行，將 `./mediaConvert` 換成 `go run ./cmd` 即可，兩種方式擇一。

```bash
./mediaConvert -e uat \
  -p "2025-03-06_001/B012-龙王令之万古龙帝" \
  -m "中文视频-无字幕版" \
  -i 99999
```

- **正式環境**：確認本機 AWS 身分、區域、服務角色及正式儲存桶後，將範例中的 `-e uat` 改為 `-e prod`，並換成正式劇目的路徑與 ID。
- **除錯**：在指令末尾加上 `-d`。分享日誌前請遮蔽帳號、角色 ARN 和內部路徑。若只想查看參數，執行 `./mediaConvert --help` 即可。目前顯示說明後會回傳狀態碼 `2`。

## 確認轉檔結果

記下每集的 Job ID，前往相同 AWS 帳號與區域的 MediaConvert 主控台查詢。**程式結束只代表提交流程結束。** 請等各任務狀態為 `COMPLETE`，再檢查輸出檔案。

輸出路徑為 `s3://<目的儲存桶>/hls/<劇目 ID>/<集數>/`。上例會產生以下目錄。

```text
s3://<目的儲存桶>/hls/99999/
├── 1/
└── 2/
```

若中途提交失敗，程式會停止，先前已提交的任務仍會繼續。重新執行會從第 1 集開始，請先核對已提交的 Job ID，避免重複計費。

## 安裝與編譯

依 [go.mod](go.mod) 使用 Go 1.24.0 以上版本。macOS 可透過 Homebrew 執行 `brew install go`。在專案根目錄執行 `go version` 確認版本，再依目標平台選擇指令。

```bash
# macOS，Apple Silicon
GOOS=darwin GOARCH=arm64 go build -o ./mediaConvert ./cmd

# Linux，AMD64
GOOS=linux GOARCH=amd64 go build -o ./mediaConvert-linux-amd64 ./cmd
```

Linux 使用者請將範例中的 `./mediaConvert` 換成 `./mediaConvert-linux-amd64`。專案已提供 `go.mod` 和 `go.sum`，一般建置不需執行 `init.sh`，該腳本會刪除並重建這兩個檔案。

## 常見問題

| 狀況 | 處理方式 |
| --- | --- |
| 找不到 YAML 設定檔 | 執行 `pwd` 和 `ls config/`，確認工作目錄下有兩份設定檔 |
| 找不到語言資料夾 | 檢查 `-p` 是否指向劇目目錄，並比對字幕資料夾名稱及大小寫 |
| 任務狀態為 `ERROR` | 依 Job ID 查看錯誤訊息，核對該集影片、各語系字幕路徑與服務角色權限 |
| macOS 顯示 `operation not permitted` | 用 `xattr ./mediaConvert` 檢查隔離屬性。若來源無法確認，請從可信任的原始碼重新編譯 |

## 專案結構

| 路徑 | 用途 |
| --- | --- |
| [cmd/main.go](cmd/main.go) | 串接資料檢查、佇列管理與逐集提交流程 |
| [internal/configs](internal/configs) | 解析 CLI 參數與 YAML |
| [internal/awsSDK](internal/awsSDK) | 載入 AWS 設定、查詢 S3、建立 MediaConvert 任務 |
| [internal/lib](internal/lib) | 處理 S3 路徑與檔名排序 |
