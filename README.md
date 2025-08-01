# Multi-API Server

単一のGoコードベースから3つの異なるAPIサーバ（パブリック、プライベート、管理者用）を構築するシステム。クリーンアーキテクチャを採用し、ビジネスロジックを共有しながら、各APIサーバが独立したエンドポイントとミドルウェアを持つ構造を実現します。

## 概要

このプロジェクトは以下の3つのAPIサーバを提供します：

- **パブリックAPI** (ポート: 8080): 認証不要の公開エンドポイント
- **プライベートAPI** (ポート: 8081): JWT認証が必要なプライベートエンドポイント  
- **管理者API** (ポート: 8082): 管理者権限が必要な管理用エンドポイント

## アーキテクチャ

```
project/
├── cmd/                     # エントリポイント
│   ├── public-api/         # パブリックAPIサーバ
│   ├── private-api/        # プライベートAPIサーバ
│   └── admin-api/          # 管理者APIサーバ
├── internal/               # ビジネスロジック（内部パッケージ）
│   ├── domain/            # ドメイン層
│   ├── usecase/           # ユースケース層
│   ├── repository/        # リポジトリインターフェース
│   └── infrastructure/    # インフラストラクチャ層
├── pkg/                   # 共有パッケージ
│   ├── server/           # サーバ共通機能
│   ├── middleware/       # ミドルウェア
│   └── handler/          # HTTPハンドラー
└── config/               # 設定ファイル
```

## 設定

### 設定ファイル (config.yaml)

プロジェクトルートに `config/config.yaml` ファイルを配置して設定を行います：

```yaml
server:
  public_port: 8080
  private_port: 8081
  admin_port: 8082

database:
  host: localhost
  port: 5432
  database: multi_api_server
  
  # RLS対応：各APIサーバ用のデータベースユーザー設定
  public_user: public_user
  public_password: public_password
  private_user: private_user
  private_password: private_password
  admin_user: admin_user
  admin_password: admin_password
  
  # 接続プール設定
  max_open_conns: 25
  max_idle_conns: 5

auth:
  jwt_secret: your-jwt-secret-key-here
  admin_api_key: your-admin-api-key-here
  token_expiry: 3600  # 1 hour in seconds
```

### 環境変数による設定

環境変数を使用して設定を上書きできます。`config/.env.example` をコピーして `.env` ファイルを作成してください：

```bash
cp config/.env.example .env
```

#### 環境変数一覧

**サーバー設定**
```bash
PUBLIC_PORT=8080          # パブリックAPIサーバのポート
PRIVATE_PORT=8081         # プライベートAPIサーバのポート
ADMIN_PORT=8082           # 管理者APIサーバのポート
```

**データベース設定（共通）**
```bash
DB_HOST=localhost         # データベースホスト
DB_PORT=5432             # データベースポート
DB_NAME=multi_api_server # データベース名
DB_MAX_OPEN_CONNS=25     # 最大接続数
DB_MAX_IDLE_CONNS=5      # アイドル接続数
```

**RLS対応データベースユーザー**

Row Level Security (RLS) に対応するため、各APIサーバは異なるデータベースユーザーを使用します：

```bash
# パブリックAPIサーバ用DBユーザー
DB_PUBLIC_USER=public_user
DB_PUBLIC_PASSWORD=public_password

# プライベートAPIサーバ用DBユーザー
DB_PRIVATE_USER=private_user
DB_PRIVATE_PASSWORD=private_password

# 管理者APIサーバ用DBユーザー
DB_ADMIN_USER=admin_user
DB_ADMIN_PASSWORD=admin_password
```

**認証設定**
```bash
JWT_SECRET=your-jwt-secret-key-here    # JWT署名用秘密鍵
ADMIN_API_KEY=your-admin-api-key-here  # 管理者API用APIキー
TOKEN_EXPIRY=3600                      # トークン有効期限（秒）
```

### セキュリティ設定のベストプラクティス

1. **JWT_SECRET**: 本番環境では強力なランダム文字列を使用
2. **ADMIN_API_KEY**: 管理者API用の強力なAPIキーを設定
3. **データベースパスワード**: 各ユーザーに異なる強力なパスワードを設定
4. **環境変数**: 本番環境では環境変数を使用し、設定ファイルに機密情報を含めない

### 設定の優先順位

設定は以下の優先順位で適用されます：

1. 環境変数（最優先）
2. config.yaml ファイル
3. デフォルト値

## データベースセットアップ

### PostgreSQL RLS設定例

```sql
-- データベースとユーザーの作成
CREATE DATABASE multi_api_server;

-- 各APIサーバ用のユーザーを作成
CREATE USER public_user WITH PASSWORD 'public_password';
CREATE USER private_user WITH PASSWORD 'private_password';
CREATE USER admin_user WITH PASSWORD 'admin_password';

-- 基本的な権限を付与
GRANT CONNECT ON DATABASE multi_api_server TO public_user;
GRANT CONNECT ON DATABASE multi_api_server TO private_user;
GRANT CONNECT ON DATABASE multi_api_server TO admin_user;

-- テーブル作成とRLSポリシーの設定は実装に応じて追加
```

## 開発環境のセットアップ

1. **依存関係のインストール**
```bash
go mod download
```

2. **設定ファイルの準備**
```bash
cp config/.env.example .env
# .env ファイルを編集して適切な値を設定
```

3. **データベースの準備**
```bash
# PostgreSQLを起動し、上記のSQL文を実行
```

4. **ビルド**
```bash
# 全てのAPIサーバをビルド
go build -o bin/public-api ./cmd/public-api
go build -o bin/private-api ./cmd/private-api
go build -o bin/admin-api ./cmd/admin-api
```

## 使用方法

### APIサーバーの起動

各APIサーバーは独立して起動できます：

#### パブリックAPIサーバーの起動

```bash
# バイナリから起動
./bin/public-api

# または go run で起動
go run ./cmd/public-api

# 環境変数でポートを指定
PUBLIC_PORT=8080 go run ./cmd/public-api
```

#### プライベートAPIサーバーの起動

```bash
# バイナリから起動
./bin/private-api

# または go run で起動
go run ./cmd/private-api

# 環境変数でポートを指定
PRIVATE_PORT=8081 go run ./cmd/private-api
```

#### 管理者APIサーバーの起動

```bash
# バイナリから起動
./bin/admin-api

# または go run で起動
go run ./cmd/admin-api

# 環境変数でポートを指定
ADMIN_PORT=8082 go run ./cmd/admin-api
```

#### 全サーバーの同時起動

開発環境では複数のターミナルで各サーバーを起動するか、以下のようなスクリプトを使用できます：

```bash
#!/bin/bash
# start-all.sh

# バックグラウンドで各サーバーを起動
./bin/public-api &
./bin/private-api &
./bin/admin-api &

echo "All servers started"
echo "Public API: http://localhost:8080"
echo "Private API: http://localhost:8081"
echo "Admin API: http://localhost:8082"

# Ctrl+Cで全サーバーを停止
trap 'kill $(jobs -p)' EXIT
wait
```

### APIエンドポイント一覧

#### パブリックAPI (ポート: 8080)

認証不要で利用できる公開エンドポイント：

| メソッド | エンドポイント | 説明 | 認証 |
|---------|---------------|------|------|
| GET | `/api/v1/users` | 公開ユーザー一覧取得 | 不要 |
| GET | `/api/v1/info` | サービス情報取得 | 不要 |
| GET | `/api/v1/health` | ヘルスチェック | 不要 |

**サンプルリクエスト:**

```bash
# ユーザー一覧取得
curl -X GET http://localhost:8080/api/v1/users

# サービス情報取得
curl -X GET http://localhost:8080/api/v1/info

# ヘルスチェック
curl -X GET http://localhost:8080/api/v1/health
```

**レスポンス例:**

```json
// GET /api/v1/users
{
  "users": [
    {
      "id": "1",
      "name": "John Doe",
      "email": "john@example.com",
      "role": "public",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}

// GET /api/v1/info
{
  "service_name": "Multi-API Server",
  "version": "1.0.0",
  "status": "running"
}

// GET /api/v1/health
{
  "status": "ok",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### プライベートAPI (ポート: 8081)

JWT認証が必要なプライベートエンドポイント：

| メソッド | エンドポイント | 説明 | 認証 |
|---------|---------------|------|------|
| POST | `/api/v1/users` | ユーザー作成 | JWT |
| PUT | `/api/v1/users/:id` | ユーザー更新 | JWT |
| GET | `/api/v1/users/:id/data` | プライベートデータ取得 | JWT |
| GET | `/api/v1/profile` | プロフィール取得 | JWT |

**サンプルリクエスト:**

```bash
# JWT トークンを取得（実装に応じて）
TOKEN="your-jwt-token-here"

# ユーザー作成
curl -X POST http://localhost:8081/api/v1/users \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe",
    "email": "jane@example.com",
    "role": "private"
  }'

# ユーザー更新
curl -X PUT http://localhost:8081/api/v1/users/1 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Smith",
    "email": "jane.smith@example.com"
  }'

# プライベートデータ取得
curl -X GET http://localhost:8081/api/v1/users/1/data \
  -H "Authorization: Bearer $TOKEN"

# プロフィール取得
curl -X GET http://localhost:8081/api/v1/profile \
  -H "Authorization: Bearer $TOKEN"
```

**レスポンス例:**

```json
// POST /api/v1/users
{
  "id": "2",
  "name": "Jane Doe",
  "email": "jane@example.com",
  "role": "private",
  "created_at": "2024-01-01T00:00:00Z"
}

// GET /api/v1/users/1/data
{
  "user_id": "1",
  "preferences": {
    "theme": "dark",
    "language": "ja"
  },
  "analytics": {
    "page_views": 150,
    "session_time": 3600
  }
}
```

#### 管理者API (ポート: 8082)

管理者権限が必要な管理用エンドポイント：

| メソッド | エンドポイント | 説明 | 認証 |
|---------|---------------|------|------|
| GET | `/api/v1/users` | 全ユーザー取得 | Admin API Key |
| DELETE | `/api/v1/users/:id` | ユーザー削除 | Admin API Key |
| GET | `/api/v1/stats` | システム統計取得 | Admin API Key |
| POST | `/api/v1/maintenance` | メンテナンスモード設定 | Admin API Key |

**サンプルリクエスト:**

```bash
# 管理者APIキー
API_KEY="your-admin-api-key-here"

# 全ユーザー取得
curl -X GET http://localhost:8082/api/v1/users \
  -H "X-API-Key: $API_KEY"

# ユーザー削除
curl -X DELETE http://localhost:8082/api/v1/users/1 \
  -H "X-API-Key: $API_KEY"

# システム統計取得
curl -X GET http://localhost:8082/api/v1/stats \
  -H "X-API-Key: $API_KEY"

# メンテナンスモード設定
curl -X POST http://localhost:8082/api/v1/maintenance \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": true,
    "message": "System maintenance in progress"
  }'
```

**レスポンス例:**

```json
// GET /api/v1/users (管理者)
{
  "users": [
    {
      "id": "1",
      "name": "John Doe",
      "email": "john@example.com",
      "role": "public",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    },
    {
      "id": "2",
      "name": "Jane Doe",
      "email": "jane@example.com",
      "role": "private",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 2
}

// GET /api/v1/stats
{
  "user_count": 150,
  "active_sessions": 25,
  "last_updated": "2024-01-01T00:00:00Z"
}
```

### エラーレスポンス

全てのAPIで共通のエラーレスポンス形式を使用します：

```json
{
  "code": "ERROR_CODE",
  "message": "エラーメッセージ",
  "details": "詳細情報（オプション）"
}
```

**一般的なエラーコード:**

- `USER_NOT_FOUND`: ユーザーが見つかりません (404)
- `UNAUTHORIZED`: 認証が必要です (401)
- `FORBIDDEN`: アクセス権限がありません (403)
- `INVALID_INPUT`: 入力データが無効です (400)
- `INTERNAL_SERVER`: 内部サーバーエラー (500)

### 認証

#### JWT認証（プライベートAPI）

1. 認証エンドポイントでJWTトークンを取得
2. `Authorization: Bearer <token>` ヘッダーでリクエスト

#### APIキー認証（管理者API）

1. 設定ファイルまたは環境変数で管理者APIキーを設定
2. `X-API-Key: <api-key>` ヘッダーでリクエスト

### ログとモニタリング

各APIサーバーは以下の情報をログ出力します：

- リクエスト/レスポンスログ
- エラーログ
- パフォーマンスメトリクス
- セキュリティイベント（管理者APIのみ）

### トラブルシューティング

#### よくある問題

1. **ポートが既に使用されている**
```bash
# ポート使用状況の確認
lsof -i :8080
lsof -i :8081
lsof -i :8082

# 環境変数でポートを変更
PUBLIC_PORT=8090 go run ./cmd/public-api
```

2. **データベース接続エラー**
```bash
# データベース接続の確認
psql -h localhost -p 5432 -U public_user -d multi_api_server

# 環境変数の確認
echo $DB_HOST $DB_PORT $DB_NAME
```

3. **認証エラー**
```bash
# JWTトークンの確認
echo $JWT_SECRET

# 管理者APIキーの確認
echo $ADMIN_API_KEY
```

## 拡張方法

### 新しいエンドポイントの追加

1. **ハンドラーの実装**: `pkg/handler/{server-type}/` にハンドラーを追加
2. **ルートの登録**: `RegisterRoutes` メソッドでエンドポイントを登録
3. **ユースケースの実装**: 必要に応じて `internal/usecase/` にビジネスロジックを追加

### 新しいミドルウェアの追加

1. **ミドルウェアの実装**: `pkg/middleware/` にミドルウェアを追加
2. **適用**: 各サーバーの `ApplyMiddleware` メソッドで適用

### 新しいAPIサーバータイプの追加

1. **エントリポイント**: `cmd/` に新しいサーバー用のディレクトリを作成
2. **ハンドラー**: `pkg/handler/` に新しいハンドラーセットを実装
3. **サーバーファクトリー**: `pkg/server/` でサーバータイプを追加

## 要件

このプロジェクトは以下の要件を満たします：

- **要件 6.1**: サンプルアプリケーションを通じて実装方法を理解できる
- **要件 6.2**: 各APIサーバーの起動方法とエンドポイント一覧を説明
- **要件 6.4**: ドキュメントで使用方法と拡張方法を説明

## ライセンス

このプロジェクトはMITライセンスの下で公開されています。