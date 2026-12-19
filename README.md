# todo

TODO 管理アプリです。Go 製の REST API と、React 製の UI（`ui/`）を1つのリポジトリで管理しています。

- 言語: Go 1.25（モジュール名 `todo`）
- ルーター: go-chi/chi
- DB: PostgreSQL（ORM は GORM）
- 設定: viper（YAML + 環境変数）
- API 定義: `openapi.yaml` から oapi-codegen でコードを生成
- UI: Vite + React + TypeScript（`ui/`。詳細は [`ui/README.md`](ui/README.md)）

API と UI は、別々のコンテナイメージ・別々のアプリケーションとしてデプロイする想定です。

---

## 目次

- [API 一覧](#api-一覧)
- [ディレクトリ構成](#ディレクトリ構成)
- [ローカルでの動かし方](#ローカルでの動かし方)
- [設定の仕組み](#設定の仕組み)
- [CI/CD の全体像](#cicd-の全体像)
- [既知の問題・TODO](#既知の問題todo)

---

## API 一覧

詳細は [`openapi.yaml`](openapi.yaml) を参照してください。

| メソッド | パス | 内容 |
|---|---|---|
| GET  | `/health` | ヘルスチェック（DB 疎通を含む） |
| POST | `/todos` | TODO を作成 |
| GET  | `/todos?accountId={id}` | TODO 一覧を取得（`accountId` は任意） |
| GET  | `/todos/{id}` | TODO を ID で取得 |
| PATCH | `/todos/{id}` | TODO を部分更新（`title` / `description` / `dueDate` / `completed` のうち送った項目だけ更新） |
| DELETE | `/todos/{id}` | TODO を削除（成功時は 204 No Content） |
| POST | `/accounts` | アカウント登録 |
| GET  | `/accounts/{id}` | アカウントを ID で取得 |

---

## ディレクトリ構成

```
.
├── api/
│   ├── main.go            エントリーポイント（設定読み込み → DB 接続 → 依存の組み立て → サーバー起動）
│   ├── routes.go          chi ルーターと CombinedServer（各ハンドラーを1つにまとめる）
│   └── handler/           HTTP 層
│       └── openapi.gen.go 自動生成ファイル（手で編集しない）
├── base/
│   ├── model/             ドメインモデル（GORM の構造体）
│   ├── usecase/           ビジネスロジック・バリデーション
│   └── repository/        DB アクセス（GORM）
├── config/                設定ファイルと読み込み処理
├── ui/                    フロントエンド（Vite + React + TypeScript）
├── openapi.yaml           API 定義
├── init.sql               DB の初期スキーマ（account / todo テーブル）
├── Dockerfile             API のイメージ（マルチステージビルド。ui/ は .dockerignore で除外）
├── docker-compose.yml     アプリ + nginx + PostgreSQL をまとめて起動
├── nginx.conf             nginx（:80 → go-app:8080 に転送）
└── .github/workflows/     GitHub Actions（後述）
```

依存の向きは `handler → usecase → repository → model` の一方向です。

---

## ローカルでの動かし方

### 方法 A: docker compose（おすすめ）

アプリ・nginx・PostgreSQL がまとめて起動します。Docker Desktop を起動しておいてください。

```bash
docker compose up -d --build
curl http://localhost/health
```

```
ブラウザ / curl
      │  :80
      ▼
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│ nginx-gateway│────▶│    go-app    │────▶│ postgres-db  │
│  (nginx)     │     │  :8080       │     │  :5432       │
└──────────────┘     └──────────────┘     └──────────────┘
  ホストに :80 を公開   外部には非公開        ホストにも :5432 を公開
                                          （DBeaver などで確認用）
```

- 初回起動時に `init.sql` が実行され、テーブルが作られます
- DB のデータは Docker ボリューム `postgres_data` に保存されます。消したいときは `docker compose down -v`
- `./config` フォルダがコンテナにマウントされるので、設定変更は再起動だけで反映されます

### 方法 B: Go で直接起動

PostgreSQL を別途用意したうえで、リポジトリのルートで実行します（設定ファイルを `./config` の相対パスで探すため）。

```bash
cp config/config.local.yaml.template config/config.local.yaml   # 接続情報を書き換える
go run ./api
curl http://localhost:8080/health
```

### UI の起動

API を起動したうえで、別のターミナルで実行します。

```bash
cd ui
npm install
npm run dev        # http://localhost:5173
```

### テストなど

```bash
go test ./...      # テスト（sqlmock を使うので DB は不要）
go vet ./...       # 静的解析
gofmt -l .         # 未フォーマットのファイルを表示

cd ui && npm run lint && npm run build   # UI の lint と型チェック + ビルド
```

### API を変更するとき

`openapi.yaml` を編集してからコードを再生成します。

```bash
go run github.com/deepmap/oapi-codegen/cmd/oapi-codegen@v1.16.3 \
  -generate types,chi-server -package handler openapi.yaml > api/handler/openapi.gen.go
```

その後、ハンドラーの実装と `api/routes.go` の `CombinedServer` への委譲メソッドを追加します。

---

## 設定の仕組み

設定は次の順で読み込まれ、**後のものが優先**されます。

1. `config/config.yaml` — 全環境共通（ポート、DB 名など）
2. `config/config.{APP_ENV}.yaml` — 環境ごとの上書き。`APP_ENV` が未指定なら `local`。ファイルがなければスキップ
3. 環境変数 — `TODO_` プレフィックス付き

環境変数の名前は、設定キーの `.` を `_` に変えて大文字にし、先頭に `TODO_` を付けたものです。

| 設定キー | 環境変数 |
|---|---|
| `app.env`（どの YAML を読むか） | `TODO_APP_ENV` |
| `api.port` | `TODO_API_PORT` |
| `database.postgres.host` | `TODO_DATABASE_POSTGRES_HOST` |
| `database.postgres.user` | `TODO_DATABASE_POSTGRES_USER` |
| `database.postgres.password` | `TODO_DATABASE_POSTGRES_PASSWORD` |
| `database.postgres.dbname` | `TODO_DATABASE_POSTGRES_DBNAME` |
| `database.postgres.ssl_mode` | `TODO_DATABASE_POSTGRES_SSL_MODE` |

| ファイル | Git 管理 | 用途 |
|---|---|---|
| `config.yaml` | ○ | 共通設定 |
| `config.local.yaml.template` | ○ | ローカル設定のひな形 |
| `config.local.yaml` | ×（.gitignore） | 自分の PC 用の接続情報 |
| `config.production.yaml` | ○ | 本番用（パスワードは書かず、環境変数で渡す） |

---

## CI/CD の全体像

GitHub Actions のワークフローは `.github/workflows/` に3つあります。

```
 ブランチで開発
      │
      ▼
 PR を作成 ──────────────┬──▶ [discord-notification.yml] Discord に通知
      │                  ├──▶ [go.yml: build] ビルド + vet + テスト（GitHub のサーバー上）
      │                  └──▶ [ui.yml: build] UI の lint + ビルド（ui/ に変更があるときだけ）
      ▼
 main にマージ（push）────▶ [go.yml: build] ビルド + vet + テスト（GitHub のサーバー上）
                                  │ 成功したら
                                  ▼
                           [go.yml: deploy] 自分の PC 上で docker compose により再デプロイ
                                  │
                                  ▼
                           http://localhost/health が 200 を返すか確認
```

### 1. `go.yml` — CI/CD（ビルド・テスト・デプロイ）

#### `build` ジョブ

| 項目 | 内容 |
|---|---|
| きっかけ | main への push、main 向けの PR |
| 実行場所 | GitHub のサーバー（`ubuntu-latest`） |
| 内容 | Go 1.25 をセットアップ → `go build -v ./...` → `go vet ./...` → `go test -v ./...` |
| 補足 | テストは sqlmock を使うので DB は起動しません |

#### `deploy` ジョブ

| 項目 | 内容 |
|---|---|
| きっかけ | main への push（＝ PR のマージ）で、**`build` ジョブが成功したときだけ**。PR では実行されません |
| 実行場所 | **セルフホストランナー**（ラベル `self-hosted, linux, x64`）。GitHub のサーバーではなく、自分の PC に入れたランナーで動きます |
| 内容 | ① コードを取得 → ② 旧方式のコンテナ `my-go-app-container` が残っていれば削除 → ③ `docker compose --project-name todo up -d --build` でアプリ・nginx・PostgreSQL を起動／更新 → ④ `http://localhost/health` が 200 を返すまで最大60秒待つ（失敗したらアプリのログを出してジョブを失敗させる） → ⑤ 使わないイメージを削除 |
| 前提 | PC で GitHub Actions のランナーが起動していること（GitHub のリポジトリ設定 → Actions → Runners で状態を確認できます）。PC で Docker（compose v2）が動いていること。PC のポート 80 と 5432 が空いていること |
| 補足 | デプロイが重ならないよう、同時に1つしか実行されません。`.gitignore` に `actions-runner` があるので、ランナーはこのリポジトリのフォルダ内に置いていた可能性があります。ランナーが止まっていると、ジョブは「待機中」のまま進みません |

デプロイ後は、ランナーの PC で `http://localhost/health` にアクセスすると動作を確認できます。DB のデータは Docker ボリューム（`todo_postgres_data`）に残るので、再デプロイしても消えません。

### 2. `ui.yml` — UI の CI（lint・ビルド）

| 項目 | 内容 |
|---|---|
| きっかけ | main への push、main 向けの PR のうち、`ui/` か `ui.yml` 自体に変更があるもの |
| 実行場所 | GitHub のサーバー（`ubuntu-latest`） |
| 内容 | Node.js 24 をセットアップ → `ui/` で `npm ci` → `npm run lint` → `npm run build`（型チェック + ビルド） |
| 補足 | まだデプロイはしません。`go.yml` は `ui/` だけの変更でも動くので、UI の変更のマージでも API の再デプロイが走ります |

### 3. `discord-notification.yml` — PR の Discord 通知

| 項目 | 内容 |
|---|---|
| きっかけ | PR を作成したとき（`opened` のみ。更新時は通知しない） |
| 実行場所 | GitHub のサーバー |
| 内容 | PR 番号・タイトル・作成者・ブランチ・本文・URL を Discord に投稿 |
| 前提 | リポジトリの Secrets に `DISCORD_WEBHOOK`（Discord の Webhook URL）が登録されていること |
| 補足 | 使用する Action（`Ilshidur/action-discord`）は、0.4.0 のコミット SHA に固定しています |

---

## 既知の問題・TODO

- [ ] 過去のコミットに `config/config.production.yaml` のパスワード（`super_secret_password_here`）が残っています。ダミー値なら対応は不要です。本物を使っていた場合は、そのパスワード自体を変更してください
- [ ] ランナーと同じ PC のこのフォルダ（フォルダ名 `todo`）で `docker compose up` すると、デプロイと同じプロジェクト名 `todo` になります。デプロイ済みのコンテナがローカルのコードで置き換わり、DB のボリュームも共有されるので注意してください
