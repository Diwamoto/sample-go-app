# 設計文書

## 概要

単一のGoコードベースから3つの異なるAPIサーバ（パブリック、プライベート、管理者用）を構築するシステムの設計。クリーンアーキテクチャを採用し、ビジネスロジックを共有しながら、各APIサーバが独立したエンドポイントとミドルウェアを持つ構造を実現する。

## アーキテクチャ

### 全体構造

```
project/
├── cmd/
│   ├── public-api/          # パブリックAPIサーバのエントリポイント
│   ├── private-api/         # プライベートAPIサーバのエントリポイント
│   └── admin-api/           # 管理者APIサーバのエントリポイント
├── internal/
│   ├── domain/              # ドメイン層（エンティティ、バリューオブジェクト）
│   ├── usecase/             # ユースケース層（ビジネスロジック）
│   ├── repository/          # リポジトリインターフェース
│   └── infrastructure/      # インフラストラクチャ層
│       ├── database/        # データベース実装
│       └── external/        # 外部API連携
├── pkg/
│   ├── server/              # サーバ共通機能
│   ├── middleware/          # ミドルウェア
│   └── handler/             # HTTPハンドラー
│       ├── public/          # パブリックAPI用ハンドラー
│       ├── private/         # プライベートAPI用ハンドラー
│       └── admin/           # 管理者API用ハンドラー
└── config/                  # 設定ファイル
```

### レイヤー構造

1. **プレゼンテーション層**: HTTPハンドラー、ミドルウェア
2. **ユースケース層**: ビジネスロジック、アプリケーションサービス
3. **ドメイン層**: エンティティ、ドメインサービス
4. **インフラストラクチャ層**: データベース、外部API

## コンポーネントとインターフェース

### サーバファクトリー

```go
type ServerType string

const (
    PublicServer  ServerType = "public"
    PrivateServer ServerType = "private"
    AdminServer   ServerType = "admin"
)

type ServerFactory interface {
    CreateServer(serverType ServerType, config *Config) (Server, error)
}

type Server interface {
    Start() error
    Stop() error
    RegisterRoutes()
    ApplyMiddleware()
}
```

### ハンドラーインターフェース

```go
type HandlerSet interface {
    RegisterRoutes(router *gin.Engine)
}

type PublicHandlerSet interface {
    HandlerSet
    GetUsers() gin.HandlerFunc
    GetPublicInfo() gin.HandlerFunc
}

type PrivateHandlerSet interface {
    HandlerSet
    CreateUser() gin.HandlerFunc
    UpdateUser() gin.HandlerFunc
    GetPrivateData() gin.HandlerFunc
}

type AdminHandlerSet interface {
    HandlerSet
    GetAllUsers() gin.HandlerFunc
    DeleteUser() gin.HandlerFunc
    GetSystemStats() gin.HandlerFunc
}
```

### エンドポイント定義

各APIサーバのエンドポイントは、対応するハンドラーセット内の `RegisterRoutes` メソッドで定義されます：

```go
// pkg/handler/public/handler.go
func (h *PublicHandler) RegisterRoutes(router *gin.Engine) {
    v1 := router.Group("/api/v1")
    {
        v1.GET("/users", h.GetUsers())
        v1.GET("/info", h.GetPublicInfo())
        v1.GET("/health", h.HealthCheck())
    }
}

// pkg/handler/private/handler.go
func (h *PrivateHandler) RegisterRoutes(router *gin.Engine) {
    v1 := router.Group("/api/v1")
    {
        v1.POST("/users", h.CreateUser())
        v1.PUT("/users/:id", h.UpdateUser())
        v1.GET("/users/:id/data", h.GetPrivateData())
        v1.GET("/profile", h.GetProfile())
    }
}

// pkg/handler/admin/handler.go
func (h *AdminHandler) RegisterRoutes(router *gin.Engine) {
    v1 := router.Group("/api/v1")
    {
        v1.GET("/users", h.GetAllUsers())
        v1.DELETE("/users/:id", h.DeleteUser())
        v1.GET("/stats", h.GetSystemStats())
        v1.POST("/maintenance", h.MaintenanceMode())
    }
}
```

### エンドポイント一覧

**パブリックAPI (ポート: 8080)**
- `GET /api/v1/users` - 公開ユーザー一覧取得
- `GET /api/v1/info` - サービス情報取得
- `GET /api/v1/health` - ヘルスチェック

**プライベートAPI (ポート: 8081)**
- `POST /api/v1/users` - ユーザー作成
- `PUT /api/v1/users/:id` - ユーザー更新
- `GET /api/v1/users/:id/data` - プライベートデータ取得
- `GET /api/v1/profile` - プロフィール取得

**管理者API (ポート: 8082)**
- `GET /api/v1/users` - 全ユーザー取得（管理者権限）
- `DELETE /api/v1/users/:id` - ユーザー削除
- `GET /api/v1/stats` - システム統計取得
- `POST /api/v1/maintenance` - メンテナンスモード設定

### ユースケースインターフェース

```go
type UserUsecase interface {
    GetUser(id string) (*domain.User, error)
    CreateUser(user *domain.User) error
    UpdateUser(id string, user *domain.User) error
    DeleteUser(id string) error
    GetAllUsers() ([]*domain.User, error)
}

type SystemUsecase interface {
    GetSystemStats() (*domain.SystemStats, error)
    GetPublicInfo() (*domain.PublicInfo, error)
    GetPrivateData(userID string) (*domain.PrivateData, error)
}
```

## データモデル

### ドメインエンティティ

```go
// User エンティティ
type User struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    Role      UserRole  `json:"role"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type UserRole string

const (
    RolePublic  UserRole = "public"
    RolePrivate UserRole = "private"
    RoleAdmin   UserRole = "admin"
)

// SystemStats エンティティ
type SystemStats struct {
    UserCount     int       `json:"user_count"`
    ActiveSessions int      `json:"active_sessions"`
    LastUpdated   time.Time `json:"last_updated"`
}

// PublicInfo エンティティ
type PublicInfo struct {
    ServiceName string `json:"service_name"`
    Version     string `json:"version"`
    Status      string `json:"status"`
}

// PrivateData エンティティ
type PrivateData struct {
    UserID      string                 `json:"user_id"`
    Preferences map[string]interface{} `json:"preferences"`
    Analytics   *AnalyticsData         `json:"analytics"`
}
```

### 設定構造体

```go
type Config struct {
    Server   ServerConfig   `yaml:"server"`
    Database DatabaseConfig `yaml:"database"`
    Auth     AuthConfig     `yaml:"auth"`
}

type ServerConfig struct {
    PublicPort  int `yaml:"public_port"`
    PrivatePort int `yaml:"private_port"`
    AdminPort   int `yaml:"admin_port"`
}

type DatabaseConfig struct {
    Host     string `yaml:"host"`
    Port     int    `yaml:"port"`
    Database string `yaml:"database"`
    // RLS対応：各APIサーバ用のデータベースユーザー設定
    PublicUser     string `yaml:"public_user"`
    PublicPassword string `yaml:"public_password"`
    PrivateUser    string `yaml:"private_user"`
    PrivatePassword string `yaml:"private_password"`
    AdminUser      string `yaml:"admin_user"`
    AdminPassword  string `yaml:"admin_password"`
    // 接続プール設定
    MaxOpenConns int `yaml:"max_open_conns"`
    MaxIdleConns int `yaml:"max_idle_conns"`
}

type AuthConfig struct {
    JWTSecret     string `yaml:"jwt_secret"`
    AdminAPIKey   string `yaml:"admin_api_key"`
    TokenExpiry   int    `yaml:"token_expiry"`
}
```

## エラーハンドリング

### エラー定義

```go
type AppError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

func (e *AppError) Error() string {
    return e.Message
}

// 定義済みエラー
var (
    ErrUserNotFound     = &AppError{Code: "USER_NOT_FOUND", Message: "ユーザーが見つかりません"}
    ErrUnauthorized     = &AppError{Code: "UNAUTHORIZED", Message: "認証が必要です"}
    ErrForbidden        = &AppError{Code: "FORBIDDEN", Message: "アクセス権限がありません"}
    ErrInvalidInput     = &AppError{Code: "INVALID_INPUT", Message: "入力データが無効です"}
    ErrInternalServer   = &AppError{Code: "INTERNAL_SERVER", Message: "内部サーバーエラー"}
)
```

### エラーハンドリングミドルウェア

```go
func ErrorHandlingMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()

        if len(c.Errors) > 0 {
            err := c.Errors.Last().Err

            var appErr *AppError
            if errors.As(err, &appErr) {
                c.JSON(getHTTPStatus(appErr.Code), appErr)
            } else {
                c.JSON(500, ErrInternalServer)
            }
        }
    }
}
```

## テスト戦略

### テストレベル

1. **ユニットテスト**
   - ドメインロジックのテスト
   - ユースケースのテスト
   - ハンドラーのテスト（モック使用）

2. **統合テスト**
   - データベース連携のテスト
   - 外部API連携のテスト
   - ミドルウェアの統合テスト

3. **エンドツーエンドテスト**
   - 各APIサーバの起動テスト
   - エンドポイントのレスポンステスト
   - 認証・認可のテスト

### テスト構造

```go
// テストヘルパー
type TestServer struct {
    server   *gin.Engine
    config   *Config
    cleanup  func()
}

func NewTestServer(serverType ServerType) *TestServer {
    // テスト用サーバーの初期化
}

func (ts *TestServer) Request(method, path string, body interface{}) *httptest.ResponseRecorder {
    // HTTPリクエストのテストヘルパー
}
```

### モック戦略

```go
//go:generate mockgen -source=usecase.go -destination=mocks/usecase_mock.go

type MockUserUsecase struct {
    ctrl     *gomock.Controller
    recorder *MockUserUsecaseMockRecorder
}

// 各ユースケースのモック実装
```

## 実装詳細

### サーバー起動フロー

1. **設定読み込み**: YAML設定ファイルまたは環境変数から設定を読み込み
2. **依存性注入**: DIコンテナを使用してサービス層を初期化
3. **サーバー作成**: ServerFactoryを使用して指定されたタイプのサーバーを作成
4. **ルート登録**: 各サーバータイプに応じたエンドポイントを登録
5. **ミドルウェア適用**: サーバータイプに応じたミドルウェアを適用
6. **サーバー起動**: 指定されたポートでHTTPサーバーを起動

### 環境変数による設定

RLS対応のため、各APIサーバは以下の環境変数からデータベース認証情報を読み込みます：

```go
// 環境変数の読み込み例
func loadConfigFromEnv() *Config {
    return &Config{
        Database: DatabaseConfig{
            Host:     getEnv("DB_HOST", "localhost"),
            Port:     getEnvAsInt("DB_PORT", 5432),
            Database: getEnv("DB_NAME", "myapp"),

            // RLS対応：各サーバー用のDB認証情報
            PublicUser:      getEnv("DB_PUBLIC_USER", "public_user"),
            PublicPassword:  getEnv("DB_PUBLIC_PASSWORD", ""),
            PrivateUser:     getEnv("DB_PRIVATE_USER", "private_user"),
            PrivatePassword: getEnv("DB_PRIVATE_PASSWORD", ""),
            AdminUser:       getEnv("DB_ADMIN_USER", "admin_user"),
            AdminPassword:   getEnv("DB_ADMIN_PASSWORD", ""),

            MaxOpenConns: getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
            MaxIdleConns: getEnvAsInt("DB_MAX_IDLE_CONNS", 5),
        },
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
    if value := os.Getenv(key); value != "" {
        if intValue, err := strconv.Atoi(value); err == nil {
            return intValue
        }
    }
    return defaultValue
}
```

### 環境変数一覧

**データベース接続（共通）**
- `DB_HOST`: データベースホスト
- `DB_PORT`: データベースポート
- `DB_NAME`: データベース名
- `DB_MAX_OPEN_CONNS`: 最大接続数
- `DB_MAX_IDLE_CONNS`: アイドル接続数

**RLS対応データベースユーザー**
- `DB_PUBLIC_USER`: パブリックAPIサーバ用DBユーザー
- `DB_PUBLIC_PASSWORD`: パブリックAPIサーバ用DBパスワード
- `DB_PRIVATE_USER`: プライベートAPIサーバ用DBユーザー
- `DB_PRIVATE_PASSWORD`: プライベートAPIサーバ用DBパスワード
- `DB_ADMIN_USER`: 管理者APIサーバ用DBユーザー
- `DB_ADMIN_PASSWORD`: 管理者APIサーバ用DBパスワード

### ミドルウェア適用戦略

```go
func (s *PublicServer) ApplyMiddleware() {
    s.engine.Use(gin.Logger())
    s.engine.Use(gin.Recovery())
    s.engine.Use(CORSMiddleware())
    s.engine.Use(RateLimitMiddleware())
}

func (s *PrivateServer) ApplyMiddleware() {
    s.engine.Use(gin.Logger())
    s.engine.Use(gin.Recovery())
    s.engine.Use(AuthMiddleware())
    s.engine.Use(UserContextMiddleware())
}

func (s *AdminServer) ApplyMiddleware() {
    s.engine.Use(gin.Logger())
    s.engine.Use(gin.Recovery())
    s.engine.Use(AdminAuthMiddleware())
    s.engine.Use(AuditLogMiddleware())
}
```

### 依存性注入

```go
type Container struct {
    userRepo    repository.UserRepository
    userUsecase usecase.UserUsecase
    sysUsecase  usecase.SystemUsecase
}

func NewContainer(config *Config, serverType ServerType) *Container {
    // RLS対応：サーバータイプに応じたデータベース接続
    dbConfig := getDatabaseConfigForServerType(config.Database, serverType)

    // リポジトリの初期化（サーバータイプ別のDB接続）
    userRepo := infrastructure.NewUserRepository(dbConfig)

    // ユースケースの初期化
    userUsecase := usecase.NewUserUsecase(userRepo)
    sysUsecase := usecase.NewSystemUsecase(userRepo)

    return &Container{
        userRepo:    userRepo,
        userUsecase: userUsecase,
        sysUsecase:  sysUsecase,
    }
}

// RLS対応：サーバータイプに応じたデータベース設定を取得
func getDatabaseConfigForServerType(dbConfig DatabaseConfig, serverType ServerType) DatabaseConfig {
    config := dbConfig

    switch serverType {
    case PublicServer:
        config.Username = dbConfig.PublicUser
        config.Password = dbConfig.PublicPassword
    case PrivateServer:
        config.Username = dbConfig.PrivateUser
        config.Password = dbConfig.PrivatePassword
    case AdminServer:
        config.Username = dbConfig.AdminUser
        config.Password = dbConfig.AdminPassword
    }

    return config
}
```

この設計により、単一のコードベースから3つの異なるAPIサーバを効率的に構築し、各サーバが独立した機能とセキュリティレベルを持つことができます。