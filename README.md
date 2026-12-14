# skill-ci：開源 Agent Skill 可攜性與衛生檢核 CI 系統

[![CI](https://github.com/AcaiHi/skill-ci/actions/workflows/ci.yml/badge.svg)](https://github.com/AcaiHi/skill-ci/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AcaiHi/skill-ci)](https://github.com/AcaiHi/skill-ci/releases)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](src/go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**繁體中文** | [English](README.en.md)

維護跨平台開源 Agent Skill 倉庫時，最容易在不知不覺間滲入「只在本機生效」的隱性假設：開發者的本機絕對路徑、個人中樞目錄名稱、內網或 Tailscale IP、尚未開源的私有工具詞彙、Windows PowerShell 專屬執行檔變數樣板、硬編碼引擎目錄，或是誤提交的編譯執行檔、Emoji 與 AI 署名標記。

`skill-ci` 將這些防線收斂為**零外部依賴純 Go CLI（`skill-lint`）＋ GitHub Actions Reusable Workflow（`skill-hygiene.yml`）**。各開源 Skill 倉庫只需在 `.github/workflows/ci.yml` 加入 4 行 `uses:`，即可讓本機開發與遠端 CI 共用完全一致的三道衛生閘道，違規時直接在 PR Files Changed 頁面標示 `::error` 行內紅線。

**目錄**：[快速接入（4 行接上 CI）](#快速接入4-行接上-ci) · [系統架構](#系統架構) · [三大檢核閘道與規則清單](#三大檢核閘道與規則清單) · [行內白名單與設定檔](#行內白名單與設定檔) · [CLI 指令與結束碼](#cli-指令與結束碼) · [實測品質與基準數據](#實測品質與基準數據) · [版本演進](CHANGELOG.md)

---

## 快速接入（4 行接上 CI）

在任何開源 Skill 倉庫的 `.github/workflows/ci.yml` 加入一個 job 即可啟用完整三道閘道（預設套用 `oss-skill` profile、`strict: true` 與完整 `git log` 檢查）：

```yaml
  hygiene:
    uses: AcaiHi/skill-ci/.github/workflows/skill-hygiene.yml@v1
    with:
      profile: oss-skill
```

### Reusable Workflow 可選參數（`with:`）

| 參數 | 型別 | 預設值 | 說明 |
|---|---|---|---|
| `profile` | string | `oss-skill` | 檢核層級：`basic`（基礎衛生）或 `oss-skill`（加查雙語文件與架構圖） |
| `strict` | boolean | `true` | 是否將 Warning 升格為 Error 並阻斷 CI |
| `check_git_log` | boolean | `true` | 是否檢核完整 `git log`（搭配 `fetch-depth: 0`） |
| `go_version` | string | `1.24` | 建置 `skill-lint` 使用的 Go 工具鏈版本 |
| `skill_lint_ref` | string | `v1` | 指定檢出的 `AcaiHi/skill-ci` tag、分支或 commit SHA |
| `config_path` | string | `""` | 自訂 `.skill-lint.yml` 路徑（留空時自動讀取倉庫根目錄） |
| `target_dir` | string | `.` | 目標掃描目錄（相對於倉庫根目錄） |

---

## 系統架構

![skill-ci 跨平台技能衛生檢核架構圖](docs/diagrams/architecture-zh.png)

> 本架構流程圖由原生 Go 繪圖工具 `actflow` 依宣告式 YAML 編譯產生（[查看純向量 SVG](docs/diagrams/architecture-zh.svg) · [YAML 流程定義](docs/diagrams/architecture-zh.yaml)）。

---

## 三大檢核閘道與規則清單

### Gate 1：本機專屬與隱私零洩漏（Error）

| 規則 ID | 對象 | 檢核內容與放行邊界 |
|---|---|---|
| `no-personal-hub` | 所有文字檔 | 攔截個人中央中樞目錄參考，確保公開倉庫不假設特定個人目錄布局 |
| `no-local-abs-path` | 所有文字檔 | 攔截真實本機絕對路徑（Windows `C:\Users\<real>`、macOS `/Users/<real>`、WSL `/mnt/<drive>/Users/<real>` 與個人專案磁碟目錄）；明確放行 `<user>`、`<your-name>`、`/path/to/`、`t.TempDir()` 與一般 URL |
| `no-private-ip` | 所有文字檔 | 攔截私有與敏感網段（Tailscale/CGNAT `100.64.x.x`–`100.127.x.x`、`163.18.x.x`、`192.168.x.x`、`10.x.x.x`）；明確放行 `127.0.0.1`、`0.0.0.0` 與 RFC 5737 文件範例網段（`192.0.2.x`、`198.51.100.x`、`203.0.113.x`） |
| `no-private-skill-ref` | 所有文字檔 | 攔截未開源私有技能或內部專案專用詞彙（內建黑名單，並支援 `.skill-lint.yml` 的 `banned_terms` 擴充） |

### Gate 2：跨平台 `PATH` 契約（Error）

| 規則 ID | 對象 | 檢核內容與放行邊界 |
|---|---|---|
| `no-path-boilerplate` | `SKILL.md` | 禁止在 `SKILL.md` 使用 PowerShell 變數呼叫執行檔樣板（如 `& $EXE`、`& $CLI`）或硬寫特定引擎技能目錄尋找自身執行檔，強制走純 `PATH` 命令契約 |
| `no-hardcoded-engine-dir` | 非測試 `*.go` | 攔截非測試 Go 原始碼中硬編碼特定 Agent 引擎隱藏目錄；若確實屬於引擎適配器，須於該行加上 `// skill-lint:allow:no-hardcoded-engine-dir` 顯式審查放行 |
| `no-cross-skill-python` | 非測試 `*.go` | 攔截 Go 原始碼跨目錄硬呼叫其他技能的舊 Python 腳本，強制改依賴獨立 `PATH` CLI |

### Gate 3：作品集品質紅線（Error）

| 規則 ID | 對象 | 檢核內容與放行邊界 |
|---|---|---|
| `no-emoji` | 所有文字檔 | 全庫文字檔零 Emoji（精準判定 Unicode Emoji 區段，不誤傷繁體中文、箭頭 `→`、框線 `├─` 與數學符號 `≤ ± ∑`） |
| `no-mermaid` | `*.md` | 禁止 Markdown 出現 Mermaid 程式碼區塊，統一改用預先編譯之純向量 SVG / PNG |
| `no-co-authored-by` | Git 歷史 | 當 `--git-log` 啟用（或位於 Git 倉庫且未停用）時，掃描所有 commit 訊息禁止 `Co-Authored-By:` 或 AI 署名標記 |
| `no-tracked-binaries` | Git 追蹤檔 | 禁止追蹤 `.exe`、`.dll`、`.so`、`.dylib`、`.pyc` 或 `__pycache__/`（非 Git 目錄自動排除 `.git/` 與 `bin/`） |
| `skill-frontmatter` | `SKILL.md` | 若倉庫存在 `SKILL.md`，驗證開頭為合法 YAML frontmatter 且具非空 `name` 與 `description`（絕不誤報 `README.md` 或 `CHANGELOG.md`） |
| `oss-skill-docs` | 倉庫根目錄 | 僅 `--profile oss-skill` 啟用：驗證 `README.md`、`README.en.md`、`CHANGELOG.md`、`LICENSE`、`docs/diagrams/architecture-zh.png` 與 `docs/diagrams/architecture-en.png` 皆存在且非空 |

---

## 行內白名單與設定檔

### 行內顯式白名單

當特定檔案確實需要討論規則或撰寫引擎適配器時，可在該行尾端以任意註解格式標記：

```go
// 放行單一規則
dir := filepath.Join(home, ".claude", "skills") // skill-lint:allow:no-hardcoded-engine-dir

// 放行多個規則（逗號分隔）
// skill-lint:allow:no-personal-hub,no-hardcoded-engine-dir

// 放行該行全部行級規則
// skill-lint:allow
```

### `.skill-lint.yml` 選用設定檔

置於倉庫根目錄（或以 `--config <path>` 指定），採用零依賴極簡 YAML 子集：

```yaml
profile: oss-skill
ignore_paths:
  - testdata/
  - "*.generated.md"
banned_terms:
  - internal-codename
allow_rules:
  - no-private-ip
allow_paths:
  no-hardcoded-engine-dir:
    - src/adapter.go
```

---

## CLI 指令與結束碼

### 安裝或從原始碼編譯

可從 [GitHub Releases](https://github.com/AcaiHi/skill-ci/releases) 下載對應平台執行檔並放進 `PATH`，或直接由原始碼編譯：

```bash
cd src
go build -ldflags "-s -w -X main.version=v1.0.0" -o ../bin/skill-lint .
```

### 常用指令

```bash
# 查看版本
skill-lint --version

# 檢查一般倉庫（預設 basic profile，位於 git repo 自動檢查 commit 歷史）
skill-lint check .

# 檢查開源 Skill 作品集（完整三道閘道＋嚴格模式）
skill-lint check . --profile oss-skill --git-log --strict

# 輸出結構化 JSON 報告供自動化腳本彙整
skill-lint check . --profile oss-skill --json

# 在本機模擬 GitHub Actions PR 行內標註格式
skill-lint check . --profile basic --github-annotations
```

### 結束碼契約

| 結束碼 | 意義 |
|---|---|
| `0` | 無 Error（若未加 `--strict` 可含 Warning） |
| `1` | 存在至少一項 Error（或於 `--strict` 模式下存在 Warning），阻斷 CI |
| `2` | 命令列參數錯誤、設定檔語法錯誤或目標目錄不存在 |

---

## 實測品質與基準數據

### 競態測試與語句覆蓋率（`go test -race -cover`）

所有測試以 `t.TempDir()` 與隔離暫存 Git 倉庫實地執行，零外部網路與帳號依賴：

| 模組 | 測試範圍 | `-race` 狀態 | 語句覆蓋率 |
|---|---|---|---|
| `src/`（零外部依賴 Go 1.24） | 17 項頂層單元與整合測試（Gate 1–3 邊界正反測試、Unicode Emoji 精度、YAML 設定解析、真實 Git log / tracked binaries、CLI 結束碼與 GHA Annotation） | PASS | **87.3%** |

### Go 微基準測試與二進位大小

實測環境：Intel Core i7-14700F, Windows amd64, Go 1.24（可於 `src/` 執行 `go test -run=NONE -bench=Benchmark -benchmem -count=3 .` 重現）：

| 基準 / 產物項目 | 測試負載說明 | 實測數值 | 記憶體 / 備註 |
|---|---|---|---|
| `BenchmarkFindEmojiRune` | 繁體中文＋箭頭＋數學符號行掃描 | **0.48 us/op**（均值） | `0 B/op`（0 allocs） |
| `BenchmarkScanTextFile` | 200 行 `SKILL.md` 全三道閘道掃描 | **4.71 ms/op**（均值） | `68 KB/op`（403 allocs） |
| `BenchmarkRunRepo50Files` | 50 檔完整 `oss-skill` 倉庫掃描 | **46.8 ms/op**（均值） | `391 KB/op`（3,024 allocs） |
| `skill-lint`（`-ldflags "-s -w"`） | 跨平台單一執行檔（Windows / Linux / macOS arm64 / macOS amd64） | **2.41 / 2.29 / 2.26 / 2.29 MB** | 零外部依賴（純 Go stdlib） |

---

## 授權

本專案採用 [MIT License](LICENSE) 授權。
