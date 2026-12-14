# designing-skills：Agent Skill 設計規範與全自動衛生檢核 CI

[![CI](https://github.com/AcaiHi/designing-skills/actions/workflows/ci.yml/badge.svg)](https://github.com/AcaiHi/designing-skills/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AcaiHi/designing-skills)](https://github.com/AcaiHi/designing-skills/releases)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](src/go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**繁體中文** | [English](README.en.md)

寫好一個 Agent Skill 之後，最常見的兩類痛點是「規範與檢核脫節」：文件教一套規範，但 PR 合入時卻不小心夾帶了開發者的本機絕對路徑、個人中樞目錄、內網或 Tailscale IP、未開源工具名稱、斷裂的相對連結、Emoji 或 AI 署名標記；更別提在準備送出公開 Issue 或 Draft PR 草稿前，總得手動反覆檢查有沒有誤貼 Email、電話號碼或內部主機名稱。

`designing-skills`（前身為 `AcaiHi/skill-ci`）將 **Skill 設計手冊（`SKILL.md` ＋ 15–20 行 `AGENTS.md` 憲章）**、**零外部依賴純 Go CLI（`skill-lint`）** 與 **GitHub Actions Reusable Workflow（`skill-hygiene.yml@v1`）** 收斂為單一權威來源。每個開源 Skill 倉庫只需在 `.github/workflows/ci.yml` 加入 4 行 `uses:`，即可讓本機寫作、草稿去敏與遠端 CI 共用同一把尺。

**目錄**：[快速接入（4 行接上 CI）](#快速接入4-行接上-ci) · [系統架構](#系統架構) · [四大檢核閘道與規則清單](#四大檢核閘道與規則清單) · [單檔草稿去敏與分層設定](#單檔草稿去敏與分層設定) · [Skill 與 AGENTS.md 設計規範](#skill-與-agentsmd-設計規範) · [CLI 指令與結束碼](#cli-指令與結束碼) · [實測品質與基準數據](#實測品質與基準數據) · [版本演進](CHANGELOG.md)

---

## 快速接入（4 行接上 CI）

在任何開源 Skill 倉庫的 `.github/workflows/ci.yml` 加入一個 job 即可啟用完整四道閘道（預設套用 `oss-skill` profile、`strict: true` 與完整 `git log` 檢查）：

```yaml
  hygiene:
    uses: AcaiHi/designing-skills/.github/workflows/skill-hygiene.yml@v1
    with:
      profile: oss-skill
```

### Reusable Workflow 可選參數（`with:`）

| 參數 | 型別 | 預設值 | 說明 |
|---|---|---|---|
| `profile` | string | `oss-skill` | 檢核層級：`basic`（基礎衛生＋Gate 4）或 `oss-skill`（加查雙語文件與架構圖） |
| `strict` | boolean | `true` | 是否將 Warning 升格為 Error 並阻斷 CI |
| `check_git_log` | boolean | `true` | 是否檢核完整 `git log`（搭配 `fetch-depth: 0`） |
| `go_version` | string | `1.24` | 建置 `skill-lint` 使用的 Go 工具鏈版本 |
| `skill_lint_ref` | string | `v1` | 指定檢出的 `AcaiHi/designing-skills` tag、分支或 commit SHA |
| `config_path` | string | `""` | 自訂 `.skill-lint.yml` 路徑（留空時自動讀取倉庫根目錄） |
| `target_dir` | string | `.` | 目標掃描目錄（相對於倉庫根目錄） |

---

## 系統架構

![designing-skills 跨平台技能設計與衛生檢核架構圖](docs/diagrams/architecture-zh.png)

> 本架構流程圖由原生 Go 繪圖工具 `actflow` 依宣告式 YAML 編譯產生（[查看純向量 SVG](docs/diagrams/architecture-zh.svg) · [YAML 流程定義](docs/diagrams/architecture-zh.yaml)）。

---

## 四大檢核閘道與規則清單

### Gate 1：本機專屬、隱私零洩漏與 `--pii` 去敏（Error）

| 規則 ID | 對象 | 檢核內容與放行邊界 |
|---|---|---|
| `no-personal-hub` | 所有文字檔 | 攔截個人中央中樞目錄參考，確保公開倉庫不假設特定個人目錄布局 |
| `no-local-abs-path` | 所有文字檔 | 攔截真實本機絕對路徑（Windows `C:\Users\<real>`、macOS `/Users/<real>`、WSL `/mnt/<drive>/Users/<real>` 與個人磁碟專案目錄）；自動跳過 `.git/` 與 `git worktree` `.git` 指標檔，並放行 `<user>`、`<your-name>`、`/path/to/`、`t.TempDir()` 與一般 URL |
| `no-private-ip` | 所有文字檔 | 攔截私有與敏感網段（Tailscale/CGNAT `100.64.x.x`–`100.127.x.x`、`163.18.x.x`、`192.168.x.x`、`10.x.x.x`）；放行 `127.0.0.1`、`0.0.0.0` 與 RFC 5737 文件範例網段 |
| `no-private-skill-ref` | 所有文字檔 | 攔截未開源私有技能或內部專案詞彙（支援倉庫 `.skill-lint.yml` 與環境變數 `SKILL_LINT_CONFIG` 的 `banned_terms` 擴充） |
| `no-pii-email` | `--pii` 啟用時 | 攔截真實 Email 位址；明確放行 SSH Git 遠端字串（`git@<host>:<owner>/<repo>.git`、`ssh://git@...`）、`@example.com` / `@example.org` / `@example.net`、`user@localhost` 與 `*.noreply.github.com` |
| `no-pii-phone` | `--pii` 啟用時 | 攔截台灣手機（`09xx-xxx-xxx`）、台灣市話（支援單連字號 `02-xxxxxxxx` 與雙連字號 `02-xxxx-xxxx`）及國際電話（`+886-...`、`+1-...`），具非文數字邊界錨點，不誤報 Git SHA、SemVer、日期或 Issue 編號 |

### Gate 2：跨平台 `PATH` 契約（Error）

| 規則 ID | 對象 | 檢核內容與放行邊界 |
|---|---|---|
| `no-path-boilerplate` | `SKILL.md` | 禁止在 `SKILL.md` 使用 PowerShell 變數呼叫樣板（如 `& $EXE`、`& $CLI`）或硬寫特定引擎技能目錄尋找執行檔，強制走純 `PATH` 命令契約 |
| `no-hardcoded-engine-dir` | 非測試 `*.go` | 攔截非測試 Go 原始碼硬編碼特定 Agent 引擎隱藏目錄；若確實為引擎適配器，須於該行加上 `// skill-lint:allow:no-hardcoded-engine-dir` |
| `no-cross-skill-python` | 非測試 `*.go` | 攔截 Go 原始碼跨目錄硬呼叫其他技能的舊 Python 腳本，強制改依賴獨立 `PATH` CLI |

### Gate 3：作品集品質紅線（Error）

| 規則 ID | 對象 | 檢核內容與放行邊界 |
|---|---|---|
| `no-emoji` | 所有文字檔 | 全庫文字檔零 Emoji（精準判定 Unicode Emoji 區段，不誤傷繁體中文、箭頭 `→`、框線 `├─` 與數學符號 `≤ ± ∑`） |
| `no-mermaid` | `*.md` | 禁止 Markdown 出現 Mermaid 程式碼區塊，統一改用預先編譯之純向量 SVG / PNG |
| `no-co-authored-by` | Git 歷史 | 當 `--git-log` 啟用（或位於 Git 倉庫／`git worktree` 且未停用）時，掃描 commit 訊息禁止 `Co-Authored-By:` 或 AI 署名標記 |
| `no-tracked-binaries` | Git 追蹤檔 | 禁止追蹤 `.exe`、`.dll`、`.so`、`.dylib`、`.pyc` 或 `__pycache__/`（非 Git 目錄自動排除 `.git` 與 `bin/`） |
| `skill-frontmatter` | `SKILL.md` | 驗證 `SKILL.md` 開頭為合法 YAML frontmatter 且具非空 `name` 與 `description` |
| `oss-skill-docs` | 倉庫根目錄 | 僅 `--profile oss-skill` 啟用：驗證 `README.md`、`README.en.md`、`CHANGELOG.md`、`LICENSE`、`docs/diagrams/architecture-zh.png` 與 `docs/diagrams/architecture-en.png` 皆存在且非空 |

### Gate 4：Skill 結構與連結深度契約（Error）

只要掃描目錄存在 `SKILL.md` 即自動啟用（不含 `SKILL.md` 的一般程式庫不觸發）：

| 規則 ID | 對象 | 檢核內容與放行邊界 |
|---|---|---|
| `skill-structure-limits` | `SKILL.md` | 驗證（1）`SKILL.md` 內文（結束 `---` 之後）`< 500` 行；（2）`name <= 64` 字元、符合 `^[a-z0-9-]+$`、不含保留詞（`anthropic`、`claude`），不強制要求 `name` 與目錄名稱相同；（3）`description <= 1024` 字元且不含 XML/HTML 標籤 |
| `skill-links` | `SKILL.md` 與一層 `.md` | （1）檢查 `SKILL.md` 內所有相對 Markdown 連結皆使用 `/`（禁止 `\`）且目標存在於 Skill 根目錄內（跳過 fenced code block、行內反引號範例與 `templates/`）；（2）直接由 `SKILL.md` 連結的非根目錄 `.md` 參考檔不得再鏈向其他非一層 `.md` 檔（阻擋 `A -> B -> C` 巢狀參考；排除 `README.md`、`README.en.md`、`CHANGELOG.md`、`templates/` 與程式碼區塊） |

---

## 單檔草稿去敏與分層設定

### `.skill-lint.yml` 探索與 `SKILL_LINT_CONFIG` 疊加順序

1. **顯式 `--config <path>`**：僅載入該單一檔案（忽略自動探索與 `SKILL_LINT_CONFIG`）；找不到或語法錯誤時回傳結束碼 `2`。
2. **自動探索（未指定 `--config` 時）**：
   - 目錄模式：讀取 `<root>/.skill-lint.yml`（不存在時使用空預設設定）。
   - `--file <path>` 模式：自檔案所在目錄向上層搜尋 `.skill-lint.yml`，直到遇見 `.git` 根目錄或檔案系統根目錄為止。
3. **本機私有 `banned_terms` 疊加（`SKILL_LINT_CONFIG`）**：當 `--config` 未指定且環境變數 `SKILL_LINT_CONFIG` 非空時，驗證該檔案（無效則回傳結束碼 `2`）並**僅合併其 `banned_terms`**，絕不覆寫倉庫既有的 `profile`、`ignore_paths`、`allow_rules` 或 `allow_paths`。CI 環境不設該變數，確保遠端行為完全可重現。

### 行內白名單與設定檔範例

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

行內審查放行註解支援 `// skill-lint:allow:<rule-id>` 或 `<!-- skill-lint:allow:<rule-id> -->`。

---

## Skill 與 `AGENTS.md` 設計規範

- **[SKILL.md](SKILL.md)**：跨平台中立的 Skill 設計手冊（不硬編碼個人引擎路徑、不依賴舊版 Python `lint_skill.py`），涵蓋範圍定義、評估驅動設計、Frontmatter、`PATH` 契約、漸進式揭露、`skill-lint` 自動驗證與 Fresh Eval 流程。
- **[AGENTS.md](AGENTS.md)**（與 [templates/AGENTS.template.md](templates/AGENTS.template.md)）：每個倉庫根目錄維持 **15–20 行** 的極簡憲章，明定 `Mission & Scope`、`Non-Goals (Out of Scope)` 與 `Engineering & Hygiene Red Lines`，供前線修正與夜間審查對齊初衷、防止範圍膨脹。
- **[reference/checklist.md](reference/checklist.md)** 與 **[reference/patterns.md](reference/patterns.md)**：自動化與人工審查清單、描述寫法、自由度控制與漸進式拆分模式。

---

## CLI 指令與結束碼

### 安裝或從原始碼編譯

可從 [GitHub Releases](https://github.com/AcaiHi/designing-skills/releases) 下載對應平台執行檔並放進 `PATH`，或直接由原始碼編譯：

```bash
cd src
go build -ldflags "-s -w -X main.version=v1.1.0" -o ../bin/skill-lint .
```

### 常用指令

```bash
# 查看版本
skill-lint --version

# 檢查開源 Skill 作品集（完整四道閘道＋嚴格模式＋Git 歷史）
skill-lint check . --profile oss-skill --git-log --strict

# 檢查單一草稿或檔案並啟用嚴格 PII 去敏（Email、電話、banned_terms）
skill-lint check --file draft.md --pii

# 輸出結構化 JSON 報告供自動化工具消費
skill-lint check . --profile oss-skill --json

# 在本機預覽 GitHub Actions PR 行內標註格式
skill-lint check . --profile basic --github-annotations
```

### 結束碼契約

| 結束碼 | 意義 |
|---|---|
| `0` | 無 Error（若未加 `--strict` 可含 Warning） |
| `1` | 存在至少一項 Error（或於 `--strict` 模式下存在 Warning），阻斷 CI 或草稿送出 |
| `2` | 命令列參數錯誤、設定檔（含 `SKILL_LINT_CONFIG`）語法或路徑錯誤、目標檔案不可讀 |

---

## 實測品質與基準數據

### 競態測試與語句覆蓋率（`go test -race -cover`）

所有測試於隔離的 `t.TempDir()` 與真實暫存 `git init` / `git worktree add` 沙盒實地執行，零外部網路與帳號依賴：

| 模組 | 測試範圍 | `-race` 狀態 | 語句覆蓋率 |
|---|---|---|---|
| `src/`（零外部依賴 Go 1.24） | 26 項頂層單元與整合測試（Gate 1–4 邊界正反測試、`--file`/`--pii` 與 `SKILL_LINT_CONFIG` 疊加、`git worktree` `.git` 指標檔回歸測試、Unicode Emoji 精度、GHA Annotation） | PASS | **86.9%** |

### Go 微基準測試與二進位大小

實測環境：Intel Core i7-14700F, Windows amd64, Go 1.24（可於 `src/` 執行 `go test -run=NONE -bench=Benchmark -benchmem -count=3 .` 重現）：

| 基準 / 產物項目 | 測試負載說明 | 實測數值（3 次均值） | 記憶體 / 備註 |
|---|---|---|---|
| `BenchmarkFindEmojiRune` | 繁體中文＋箭頭＋數學符號行掃描 | **0.48 us/op** | `0 B/op`（0 allocs） |
| `BenchmarkScanTextFile` | 200 行 `SKILL.md` 全閘道掃描 | **4.53 ms/op** | `68 KB/op`（403 allocs） |
| `BenchmarkScanTextFilePII` | 100 行草稿 `--file --pii` 去敏掃描 | **6.94 ms/op** | `29 KB/op`（301 allocs） |
| `BenchmarkRunRepo50Files` | 50 檔完整 `oss-skill` 倉庫掃描 | **45.4 ms/op** | `388 KB/op`（3,029 allocs） |
| `skill-lint`（`-ldflags "-s -w"`） | 跨平台單一執行檔（Windows / Linux / macOS arm64 / macOS amd64） | **2.47 / 2.35 / 2.30 / 2.35 MB** | 零外部依賴（純 Go stdlib） |

---

## 授權

本專案採用 [MIT License](LICENSE) 授權。
