# note CLI — 設計ドキュメント

_作成日: 2026-05-19_

## 概要

Go製のCLIマークダウンメモアプリ。`note` コマンドで起動し、ターミナル内のTUIエディタでメモを作成・管理できる。メモはMarkdownファイルとして `~/.notes/` に保存され、git経由でリモートと同期できる。

---

## アーキテクチャ

```
note/
├── main.go
├── cmd/
│   ├── root.go       # cobra ルート、~/.notes/ 初期化
│   ├── new.go        # note new <name>
│   ├── open.go       # note open <name>
│   ├── list.go       # note list [--tag <tag>]
│   ├── delete.go     # note delete <name>
│   ├── search.go     # note search <query>
│   ├── tag.go        # note tag <name> <tag>
│   ├── export.go     # note export <name> [--format html]
│   ├── archive.go    # note archive <name>
│   └── sync.go       # note sync [push|pull]
├── tui/
│   └── editor.go     # bubbletea TUIエディタ
├── store/
│   └── store.go      # ファイルI/O・Front Matter管理
└── git/
    └── git.go        # go-git ラッパー
```

### 依存ライブラリ

| ライブラリ | 用途 |
|---|---|
| `github.com/spf13/cobra` | CLIコマンド定義 |
| `github.com/charmbracelet/bubbletea` | TUIフレームワーク |
| `github.com/charmbracelet/bubbles` | テキストエリアウィジェット |
| `github.com/charmbracelet/lipgloss` | TUIスタイリング |
| `github.com/go-git/go-git/v5` | git操作 |
| `github.com/yuin/goldmark` | Markdownパース（エクスポート用） |
| `gopkg.in/yaml.v3` | Front Matterパース |

---

## コマンド仕様

| コマンド | 動作 |
|---|---|
| `note new <name>` | `~/.notes/<name>.md` を作成し、TUIエディタを起動 |
| `note open <name>` | 既存メモをTUIエディタで開く |
| `note list` | メモ一覧を表示（`--tag <tag>` でフィルタ可能） |
| `note delete <name>` | メモを削除（確認プロンプトあり） |
| `note search <query>` | メモ内容を全文検索して結果を表示 |
| `note tag <name> <tag>` | メモにタグを追加 |
| `note export <name>` | HTMLファイルとしてエクスポート（デフォルトはカレントディレクトリ） |
| `note archive <name>` | `~/.notes/.archive/<name>.md` に移動 |
| `note sync init <url>` | `~/.notes/` を git init してリモートを設定 |
| `note sync push` | git add + commit + push |
| `note sync pull` | git pull |

---

## データ構造

メモは `~/.notes/<name>.md` として保存。ファイル先頭にYAML Front Matterでメタデータを持つ：

```markdown
---
title: my-note
tags: [go, cli]
created: 2026-05-19T10:00:00Z
updated: 2026-05-19T10:00:00Z
archived: false
---

# メモの内容

ここにMarkdownを書く。
```

- アーカイブされたメモは `~/.notes/.archive/<name>.md` に移動
- `~/.notes/` が存在しない場合は初回起動時に自動作成
- git同期を使う場合は `note sync init <remote-url>` で初期化する

---

## TUIエディタ（bubbletea）

`bubbletea` + `bubbles/textarea` を使ったシンプルなテキストエディタ：

- フルスクリーンのテキスト編集エリア
- ステータスバーにファイル名・保存状態を表示
- キーバインド：
  - `Ctrl+S`：保存
  - `Ctrl+Q`：保存して終了
  - `Esc`：変更を破棄して終了（確認プロンプトあり）

---

## エラーハンドリング

- `~/.notes/` 不在：自動作成
- 存在しないメモを開こうとした場合：エラーメッセージを表示して終了
- `note sync` でgit競合が発生した場合：競合を通知し、手動解決を促す
- `note delete` は確認プロンプトを表示してから削除

---

## テスト方針

- `store` パッケージはインターフェースを経由し、ユニットテスト可能に設計
- `git` パッケージはインターフェースで抽象化し、モック可能にする
- TUIはbubbletea標準の `tea.Program` テスト機能で主要フローを検証
- 統合テストは `os.TempDir()` 上の一時ディレクトリを使用

---

## 非機能要件

- シングルバイナリとして配布可能（`go build`）
- macOS / Linux 対応
- `go install` でインストール可能にする
