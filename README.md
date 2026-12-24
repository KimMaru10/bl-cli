# bl-cli

> Backlog をターミナルから操作する CLI ツール

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**bl** は [Nulab Backlog](https://backlog.com/) の課題管理をコマンドラインから行うための CLI ツールです。  
GitHub CLI (`gh`) にインスパイアされた直感的なコマンド体系で、ブラウザを開かずに課題の作成・更新・コメントができます。

## デモ

```bash
# 課題を作成
$ bl issue create --summary "ログイン機能の実装" --type "タスク" --priority "中"
PROJ-123

# ブランチ名から課題を自動推測して操作
$ git checkout -b feature/PROJ-123-add-login
$ bl issue edit --status "処理中"
✔ PROJ-123 のステータスを「処理中」に変更しました

# コメントを追加
$ bl issue comment --body "実装完了しました。レビューお願いします"
✔ PROJ-123 にコメントを追加しました

# ブラウザで課題を確認
$ bl issue view --web
```

## 特徴

- **gh ライクな操作感** — `bl issue list`、`bl issue create` など、GitHub CLI に慣れていればすぐ使える
- **ブランチ名から課題キーを自動推測** — `feature/PROJ-123-xxx` ブランチにいれば、課題キーの入力を省略できる
- **インタラクティブ UI** — プロジェクトや担当者をリストから選択。課題キーを覚えていなくても操作可能
- **`--web` でブラウザ連携** — ターミナルからワンコマンドで Backlog の Web UI を開ける
- **複数スペース対応** — 複数の Backlog スペースをエイリアスで一元管理。ワンコマンドで切り替え
- **npm で導入** — `npm install -g` の 1 コマンドで使える

## インストール

```bash
npm install -g @kimmaru10/bl-cli
```

対応環境は macOS / Linux（amd64 / arm64）です。

## セットアップ

```bash
# Backlog の API キーとスペース URL を設定
bl auth login
```

API キーは Backlog の「個人設定 > API」から発行できます。

```bash
# デフォルトプロジェクトを設定（インタラクティブに選択）
bl project set
```

### 複数スペースの管理

複数の Backlog スペースを登録して切り替えることができます。

```bash
# 2 つ目のスペースを追加
bl auth login

# スペースを切り替え（インタラクティブに選択）
bl auth switch

# スペースを切り替え（エイリアス指定、非対話）
bl auth switch myteam

# 現在の認証状態を確認
bl auth status
```

## 使い方

### 課題の一覧

```bash
# 自分に割り当てられた未完了の課題
bl issue list

# ステータスで絞り込み
bl issue list --status "処理中"

# マイルストーンで絞り込み
bl issue list --milestone "v1.0"

# キーワード検索（件名・説明・コメント）
bl issue list --keyword "ヘッダー"

# 子課題の一覧
bl issue list --parent PROJ-100
```

### 課題の詳細

```bash
# 課題キーを指定して表示
bl issue view PROJ-123

# ブランチ名から自動推測
bl issue view

# ブラウザで開く
bl issue view --web
```

開始日・カテゴリ・親課題・カスタム属性・添付ファイルも表示します。

### 添付ファイル

```bash
# 一覧
bl issue attachment PROJ-123

# 全件ダウンロード / ID を指定してダウンロード
bl issue attachment PROJ-123 --download --output ./files
bl issue attachment PROJ-123 --download --id 12345
```

### ドキュメント・Wiki・共有ファイル

```bash
# ドキュメント
bl doc tree                       # ツリー（ID 付き）
bl doc list --keyword "仕様"       # 一覧・検索
bl doc view <documentId>          # 本文を表示
bl doc attachment <documentId>    # 添付ファイルをダウンロード

# Wiki
bl wiki list --keyword "手順"
bl wiki view <wikiId>

# 共有ファイル
bl file list /仕様書/
bl file download <fileId> --output ./files
```

### Backlog Git

```bash
bl repo list
bl pr list --repo my-repo
bl pr view 12 --repo my-repo
```

### プロジェクトの設定値

```bash
# ステータス・課題種別・カテゴリ・マイルストーンの ID と名前
bl project meta
```

### 課題の作成

```bash
# インタラクティブに作成（種別・優先度・担当者をリストから選択）
bl issue create

# オプション指定で作成
bl issue create --summary "バグ修正" --type "バグ" --priority "高" --assignee "yamada"

# 長い説明はファイルから（- で標準入力）。カテゴリーは名前で、複数ならフラグを繰り返す
bl issue create --summary "画面改修" --type "タスク" --priority "中" \
  --description-file body.md --category "画面" --category "仕様"
```

### 課題の更新

```bash
# ステータス変更
bl issue edit PROJ-123 --status "処理中"

# 期日変更
bl issue edit PROJ-123 --due-date "2026-03-31"

# 担当者変更
bl issue edit PROJ-123 --assignee "yamada"

# 説明（本文）を更新。文字列なら --description / -d、ファイルなら --description-file
bl issue edit PROJ-123 --description "新しい説明"
bl issue edit PROJ-123 --description-file body.md

# カテゴリーを設定（指定したものに置き換わる。全解除には未対応）
bl issue edit PROJ-123 --category "画面" --category "仕様"

# タイトル・種別を変更
bl issue edit PROJ-123 --summary "新しいタイトル" --type "バグ"

# コメントと一緒に、ステータス・完了理由・実績時間・添付ファイルをまとめて更新（添付は1回に1ファイル）
bl issue edit PROJ-123 --comment "対応しました" --status "完了" --resolution "対応済み" \
  --estimated-hours 2 --actual-hours 2.5 --attach ./result.png

# ブランチ名から推測して更新
bl issue edit --status "完了"
```

### コメント

```bash
# インラインでコメント追加
bl issue comment PROJ-123 --body "対応しました"

# 相手を呼びかけてコメント（先頭に「@山田 太郎 さま」と空行が入り、本人に通知が届く）
bl issue comment PROJ-123 --mention "山田 太郎" --body "ご確認をお願いいたします。"

# 複数人・敬称の変更（--honorific "" で敬称なし）。bl issue edit --comment でも使える
bl issue comment PROJ-123 --mention "山田 太郎" --mention "鈴木" --honorific "様" --body "…"

# エディタを起動してコメント入力
bl issue comment PROJ-123

# コメント一覧
bl issue comment list PROJ-123
```

### ブランチ名からの課題キー自動推測

git ブランチ名に課題キーが含まれている場合、自動的に抽出します。

```
feature/PROJ-123-add-login    → PROJ-123
fix/PROJ-456-bugfix           → PROJ-456
hotfix/PROJ-789               → PROJ-789
```

ブランチにいる状態で課題キーを省略すると、自動推測が働きます。

```bash
$ git checkout feature/PROJ-123-add-login
$ bl issue view              # PROJ-123 の詳細を表示
$ bl issue edit --status "処理中"  # PROJ-123 を更新
$ bl issue comment --body "完了"   # PROJ-123 にコメント
```

## 設定

設定ファイルは `~/.config/bl/config.yaml` に保存されます。

```yaml
current_space: myteam
spaces:
  myteam:
    space_url: https://myteam.backlog.com
    api_key: XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX
    default_project: MYPROJ
  other-team:
    space_url: https://other-team.backlog.com
    api_key: YYYYYYYYYYYYYYYYYYYYYYYYYYYYYYYYYYYYYYYY
    default_project: OTHER
```

## コマンド一覧

| コマンド | 説明 |
|---------|------|
| `bl auth login` | 認証情報を設定 |
| `bl auth logout` | 認証情報を削除 |
| `bl auth status` | 認証状態を確認 |
| `bl auth switch` | スペースを切り替え |
| `bl project list` | プロジェクト一覧 |
| `bl project set` | デフォルトプロジェクトを設定 |
| `bl project current` | 現在のデフォルトプロジェクトを表示 |
| `bl project meta` | ステータス・課題種別・カテゴリ・マイルストーンの一覧 |
| `bl issue list` | 課題一覧 |
| `bl issue view` | 課題の詳細を表示 |
| `bl issue create` | 課題を作成 |
| `bl issue edit` | 課題を更新 |
| `bl issue comment` | コメントを追加 |
| `bl issue comment list` | コメント一覧 |
| `bl issue attachment` | 添付ファイルの一覧・ダウンロード |
| `bl doc tree` / `list` / `view` / `attachment` | ドキュメントの参照 |
| `bl wiki list` / `view` | Wiki の参照 |
| `bl file list` / `download` | 共有ファイルの参照 |
| `bl repo list` | Backlog Git リポジトリ一覧 |
| `bl pr list` / `view` | Backlog Git プルリクエストの参照 |
| `bl mcp` | MCP サーバーを起動 |
| `bl mcp setup` | Claude Desktop に MCP サーバーを登録 |

## Claude Desktop 連携（MCP）

Claude Desktop から Backlog を操作できます。CLI の機能は、下記の「MCP との違い」を除いてすべて MCP でも使えます。

```bash
# Claude Desktop に自動登録
bl mcp setup
```

セットアップ後、Claude Desktop を再起動すると以下のツールが使えるようになります：

| ツール | 機能 |
|--------|------|
| `auth_status` | スペースごとの認証状態（API キーは返しません） |
| `auth_switch` | スペースを切り替え |
| `project_list` | プロジェクト一覧 |
| `project_current` / `project_set` | デフォルトプロジェクトの表示・設定 |
| `project_meta` | ステータス・課題種別・カテゴリ・マイルストーンの一覧 |
| `issue_list` | 課題一覧（ステータス・担当者・マイルストーン・親課題・キーワードで絞り込み） |
| `issue_view` | 課題詳細（カスタム属性・親課題・添付ファイル一覧を含む） |
| `issue_create` | 課題作成 |
| `issue_edit` | 課題更新 |
| `issue_attachment_download` | 課題の添付ファイルを保存 |
| `issue_key_from_branch` | git ブランチ名から課題キーを推測 |
| `comment_add` / `comment_list` | コメントの追加・一覧 |
| `doc_tree` / `doc_list` / `doc_view` | ドキュメントのツリー・一覧・本文 |
| `doc_attachment_download` | ドキュメントの添付ファイルを保存 |
| `wiki_list` / `wiki_view` | Wiki の一覧・本文 |
| `file_list` / `file_download` | 共有ファイルの一覧・保存 |
| `repo_list` | Backlog Git リポジトリ一覧 |
| `pr_list` / `pr_view` | Backlog Git プルリクエストの一覧・詳細 |

Claude Desktop で「Backlog の課題一覧を見せて」「仕様のドキュメントを読んで」のように話しかけると、自動的にツールが呼ばれます。

`issue_list` と `issue_view` は `web` を指定するとブラウザで開きます。

### MCP との違い

| 項目 | MCP での扱い |
|------|-------------|
| `bl auth login` | 使えません。API キーが AI とのやり取りを通らないよう、ターミナルで実行してください |
| `bl auth logout` | 使えません。Backlog 上の文章に仕込まれた指示で認証情報を消されないよう、ターミナルで実行してください |
| スペースとデフォルトプロジェクトの変更 | `auth_switch` と `project_set` は MCP サーバーの起動中だけ有効で、CLI の設定は変わりません。起動時の値はターミナルの `bl auth switch` と `bl project set` で変更します |
| `bl mcp` / `bl mcp setup` | MCP からは使えません |
| ダウンロードの保存先 | `~/Downloads/bl` に固定です（`--output` に相当する指定はありません） |
| 課題キーの省略 | できません。`issue_key_from_branch` で確認してから指定します（MCP サーバーの作業フォルダが git リポジトリの場合のみ使えます。Claude Desktop では多くの場合使えません） |
| 絞り込み条件の名前 | 一致しないとエラーになります |
| 担当者と期日の解除 | `issue_edit` の `unassign` と `clear_due_date` で行います |

## 開発

開発に参加する場合は [CONTRIBUTING.md](CONTRIBUTING.md) を参照してください。

## ライセンス

[MIT](LICENSE)
