# Go版 mcp_obsidian_server 学習・実装計画

Pythonで実装されている `mcp_obsidian_server` をGo言語で再実装し、Goの基礎から応用までを学ぶためのロードマップです。

## 🎯 目標
- Go言語の基本文法（型、エラーハンドリング、構造体）の習得
- Goによるファイル操作とパス制御の理解
- MCP (Model Context Protocol) SDKを使用したサーバー実装
- シングルバイナリで高速動作するツールへの移行

---

## 🛠 開発環境・使用ライブラリ
- **言語**: Go 1.23+
- **MCP SDK**: `github.com/mark3labs/mcp-go` (PythonのFastMCPに近い使用感)
- **Embedding/AI (将来的に使用)**: `github.com/sashabaranov/go-openai`

---

## 🗺 実装ロードマップ

### フェーズ1：基本のファイル操作 (難易度: ⭐)
まずはObsidian Vaultからファイルを読み書きする基本機能を実装します。
- [ ] **read_memo**: 指定したパスのファイルを読み込む
- [ ] **write_memo**: 指定したパスにファイルを書き込む
- **学習ポイント**:
    - `os` パッケージ（ファイル操作）
    - `path/filepath` パッケージ（クロスプラットフォームなパス結合）
    - Goの基本エラーハンドリング (`if err != nil`)

### フェーズ2：メタデータと文字列操作 (難易度: ⭐⭐)
ファイル一覧の取得や、Markdownテンプレートの生成を実装します。
- [ ] **list_recent_memos**: 最近更新されたファイルTOP10を取得
- [ ] **write_dialogue**: 会話ログを特定のフォーマットで保存
- **学習ポイント**:
    - `time` パッケージ（日時の取得・フォーマット）
    - `os.ReadDir` / `os.Stat`（ディレクトリ走査・メタデータ取得）
    - `sort` パッケージ（スライスのソート）
    - `fmt.Sprintf`（文字列テンプレート）
    - `regexp`（正規表現によるファイル名クレンジング）

### フェーズ3：MCPサーバー統合 (難易度: ⭐⭐⭐)
作成した関数をMCPツールとして登録し、Cursorから利用可能にします。
- [ ] **Server Setup**: `mcp.NewMCPServer` を使用したサーバーの初期化
- [ ] **Tool Registration**: 各ハンドラーの登録
- [ ] **Execution**: Stdioトランスポート経由での実行
- **学習ポイント**:
    - 構造体 (Structs) とインターフェース
    - 関数を引数として渡す（ハンドラーの登録）
    - コンテキスト (`context.Context`) の扱い

### フェーズ4：セマンティック検索（応用） (難易度: ⭐⭐⭐⭐)
現在Python版が備えているベクトル検索機能をGoで再現します。
- [ ] **Embedding取得**: OpenAI APIを使用してベクトルの生成
- [ ] **検索ロジック**: メモリ内での類似度計算、または既存インデックスの読み込み
- **学習ポイント**:
    - HTTPクライアントの使用（OpenAI API呼び出し）
    - スライス操作と数学計算（ベクトル間のコサイン類似度など）

---

## 📝 最初の一歩：`read_memo` のハンドラー例

```go
func readMemoHandler(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
    relPath, ok := args["relative_path"].(string)
    if !ok {
        return mcp.NewToolResultError("relative_pathが必要です"), nil
    }

    vaultPath := os.Getenv("OBSIDIAN_VAULT_PATH")
    fullPath := filepath.Join(vaultPath, relPath)

    content, err := os.ReadFile(fullPath)
    if err != nil {
        return mcp.NewToolResultError(fmt.Sprintf("ファイルの読み取りに失敗: %v", err)), nil
    }

    return mcp.NewToolResultText(string(content)), nil
}
```

## 📅 進捗管理
- [ ] フェーズ1完了
- [ ] フェーズ2完了
- [ ] フェーズ3完了
- [ ] フェーズ4完了
