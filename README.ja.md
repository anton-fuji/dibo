<h1 align="center"> dibo </h1>
<p align="center">
  <img src="https://github.com/anton-fuji/dibo/blob/main/img/dibo-icon.png" alt="dibo アイコン" width="160">
</p>

<p align="center">
  <a href="./README.md">English</a> · <strong>日本語</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/github/go-mod/go-version/anton-fuji/dibo?filename=go.mod&style=flat-square" alt="Go バージョン">
  <a href="https://github.com/anton-fuji/dibo/releases/latest"><img src="https://img.shields.io/github/v/release/anton-fuji/dibo?style=flat-square" alt="最新リリース"></a>
  <a href="https://github.com/anton-fuji/dibo/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/anton-fuji/dibo/ci.yml?logo=github&style=flat-square" alt="GitHub Actions ステータス"></a>
  <a href="https://goreportcard.com/report/github.com/anton-fuji/dibo"><img src="https://goreportcard.com/badge/github.com/anton-fuji/dibo?style=flat-square" alt="Go Report Card"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/github/license/anton-fuji/dibo?style=flat-square" alt="ライセンス"></a>
</p>

`dibo`（dockerignore boilerplates）は、再利用可能なテンプレートから `.dockerignore` を生成するシンプルな Go 製 CLI ツールです。

[**gibo**](https://github.com/simonwhitaker/gibo) に着想を得ていますが、Docker に特化しています。複数のテンプレートを組み合わせて、プロジェクトに合った `.dockerignore` をすばやく作成できます。

## クイックスタート

```sh
go install github.com/anton-fuji/dibo@latest
cd /path/to/your/project
dibo init -i
```

キーワードを入力すると候補が絞られます。Tab でテンプレートを選び、Enter で `.dockerignore` を生成します。Homebrew と Nix を使う場合は [インストール](#インストール)、コマンド入力中に Tab で補完する場合は [シェル補完](#シェル補完) を参照してください。

# 特徴
🚀 高速でシンプル — 1つのコマンドで `.dockerignore` を生成
<br>
📦 組み込みテンプレート — よく使われる言語やフレームワークに対応
<br>
🔧 柔軟 — 必要なテンプレートを組み合わせて利用可能
<br>
🔒 Secrets テンプレート — 認証情報、鍵、`.env` ファイルをイメージから除外
<br>
🔠 大文字・小文字を区別しない — `dibo init go` と `dibo init Go` は同じように動作
<br>
🛡️ 安全なデフォルト — 明示的に指定しない限り既存の `.dockerignore` を上書きしない
<br>
⌨️ シェル補完 — bash / zsh / fish / powershell
<br>
💡 組み込みの対話選択 — 入力しながら候補を絞り込み、複数選択

# インストール
### Go を使う
```sh
go install github.com/anton-fuji/dibo@latest
```

### Homebrew を使う
```sh
brew install anton-fuji/tap/dibo
```

Homebrew は公開済みのバイナリをインストールします。Go のインストールは不要です。

Homebrew 6 以降では、サードパーティ tap の利用に明示的な信頼設定が必要です。上記の完全修飾コマンドは `dibo` Formula のみを信頼します。

### Nix（Flakes）を使う
Nix Flakes を使って `dibo` を直接実行したり、インストールしたりできます。

#### インストールせずに実行
```sh
nix run github:anton-fuji/dibo -- list
```

#### プロファイルにインストール
```sh
nix profile install github:anton-fuji/dibo
```

#### 一時的なシェルで使う
```sh
nix shell github:anton-fuji/dibo
```

# 使い方
テンプレート名は **大文字・小文字を区別しません**。`go`、`Go`、`GO` はすべて同じテンプレートとして解決されます。

## `.dockerignore` を生成
プロジェクト用の `.dockerignore` を生成します。テンプレートは、除外の例外指定が効くように、指定した順序で合成します。
```sh
# 単一テンプレート
dibo init Go

# 複数テンプレート
dibo init Go Node

# Secrets を除外
dibo init Go Secrets

# プロジェクトを自動検出して確認後に生成
dibo init

# モノレポ内のプロジェクトも自動検出
dibo init --recursive
```

テンプレートを指定しない場合、`init` はプロジェクト種別と検出根拠、推奨テンプレートを表示し、確認後にファイルを生成します。
`--recursive` を付けると、検出したプロジェクトの場所に合わせて除外ルールを追加します。たとえば `apps/web` で Node を検出すると `apps/web/node_modules/` を除外します。検出時には `node_modules`、`vendor`、`target`、`dist` などをスキップします。
`Secrets` テンプレートは全階層に適用され、`.env.example` と `.env.sample` は例外として残します。

指定したテンプレート名に誤りがあると、`init` はファイルの作成・変更前に終了します。`--force` と `--append` でも同様です。

デフォルトでは、`init` は既存の `.dockerignore` を上書きしません。動作を変更するにはフラグを使用します。

| フラグ | 説明 |
| --- | --- |
| `-f`, `--force` | 既存のファイルを上書きする |
| `-a`, `--append` | ファイル末尾に追加する |
| `-o`, `--output <path>` | 別のパスに出力する（デフォルト: `.dockerignore`） |

```sh
dibo init Go --force
dibo init Node --append
dibo init Go -o build/.dockerignore
```

### Tab でテンプレート名を補完

`dibo init py` と入力して Tab を押すと Python を補完できます。`dibo init Go ` に続けて Tab を押すと、残りのテンプレートが候補に出ます。有効にする手順は [シェル補完](#シェル補完) を参照してください。

### インタラクティブ選択

`dibo init -i` を実行し、テンプレート名やキーワードを入力します。たとえば `js` で Node、`creds` で Secrets が見つかります。上下キーで移動し、Tab で複数のテンプレートを選択できます。Enter で選択を確定し、選択していない場合はカーソル位置の候補を使います。Esc でキャンセルできます。

パイプで入力する場合は、テンプレート名やメニューの番号をカンマで区切って渡せます。

```sh
printf '%s\n' 'Common,Go,Secrets' | dibo init -i
```

## プロジェクトを検出

ディレクトリ内のファイルを調べ、検出に使った根拠と推奨するテンプレートの組み合わせを表示します。`--write` を付けると、そのディレクトリにファイルを生成します。`--recursive` を付けると、モノレポ内の配下プロジェクトも検出します。

```sh
dibo detect
# Detected: Go
# Detection evidence:
#   Go: go.mod
# Recommended templates: Common, Go, Secrets
# Create it with: dibo init Common Go Secrets

dibo detect ./api
# Create it with: dibo init Common Go Secrets --output api/.dockerignore

dibo detect ./api --write
dibo detect --recursive
```

`detect` は C/C++、Go、Node.js、Python、Ruby、Rust、Java/Kotlin、PHP、.NET、Elixir、Dart/Flutter、Swift、Scala のプロジェクトを検出します。検出した言語のテンプレートに加えて、`Common` と `Secrets` も推奨します。

## `.dockerignore` をチェック

`check` は、ビルドコンテキストのルートと検出した各プロジェクトのディレクトリで、シークレットの代表パスを調べます。ビルド成果物もプロジェクトごとの相対パスで確認します。対象がひとつでも含まれる場合、終了コードは 0 以外になります。個別のパスは `dibo explain` で確認できます。

```sh
dibo check
dibo check ./api
dibo check --file docker/.dockerignore
```

## パスの判定理由を表示

指定したパスが除外されるか、どの行が最後に判定を変えたかを表示します。まだ存在しないパスも指定できます。

```sh
dibo explain .env config/.env.example
dibo explain --context ./api --file docker/build.Dockerfile.dockerignore .env
```

パスと相対指定の `--file` は、ビルドコンテキストを基準に解決します。通常はコンテキスト直下の `.dockerignore` を読みます。Dockerfile 固有のファイルを調べる場合は `--file` で指定してください。

## テンプレートを表示
指定したテンプレートの内容を標準出力に表示します。
```sh
dibo dump <template> [<template>...]
```

## シェル補完
`dibo` は Bash、Zsh、Fish、PowerShell の補完に対応しています。Homebrew と Nix のパッケージには、Bash、Zsh、Fish の補完スクリプトが含まれます。手動で設定する場合は `dibo completion --help` を参照してください。
```sh
# zsh（現在のシェル）
source <(dibo completion zsh)

# bash（永続化）
dibo completion bash > /etc/bash_completion.d/dibo
```
詳しくは `dibo completion --help` を実行してください。

## よくある使い方
Go プロジェクト向けの `.dockerignore` を生成する場合:
```sh
dibo init Go
```

## テンプレート一覧

| テンプレート | 説明 |
| --- | --- |
| `Common` | 共通の除外設定（VCS ディレクトリ、OS の不要ファイル、エディタのファイル、ログなど） |
| `Secrets` | 認証情報、鍵、証明書、`.env` ファイル |
| `C` | C / C++ プロジェクト |
| `Dart` | Dart / Flutter プロジェクト |
| `Elixir` | Elixir プロジェクト |
| `Go` | Go プロジェクト |
| `Node` | Node.js / JavaScript |
| `Python` | Python |
| `Ruby` | Ruby / Rails |
| `Rust` | Rust |
| `Java` | Java / Kotlin |
| `PHP` | PHP |
| `Scala` | Scala プロジェクト |
| `Swift` | Swift プロジェクト |
| `dotNet` | .NET |

## 開発タスク

リポジトリの構成、テンプレートの変更手順、ローカルでの確認方法は [貢献ガイド](./CONTRIBUTING.md) を参照してください。タスクランナーには [just](https://just.systems/) を使用しています。

```sh
nix develop
just check    # フォーマット、lint、テスト、ビルド
just run detect
```

## リリース

Release Please は `main` へのマージ後に実行されます。リリース対象の変更がある場合に Release PR を作成し、生成されるリリースはすべてパッチバージョンを上げます。ドキュメントやメンテナンスのみの変更ではリリースを作成しません。Release PR をマージするとバージョンタグが作成され、GoReleaser が GitHub Release と Homebrew Formula を公開します。

GitHub Actions の secret `HOMEBREW_TAP_GITHUB_TOKEN` には、このリポジトリと `anton-fuji/homebrew-tap` の両方への書き込み権限が必要です。

# ライセンス
[MIT](https://github.com/anton-fuji/dibo/blob/main/LICENSE)
