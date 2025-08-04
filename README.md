# go-protoc

`github.com/golang/protobuf`を使用したgRPC APIサーバーのサンプル実装

## プロジェクト構成

```
go-protoc/
├── README.md
├── go.mod
├── tools.go                      # コード生成ツール管理
├── api/
│   └── protos/
│       ├── service.proto         # Protocol Buffers定義
│       ├── service.pb.go         # 生成されたProtoBufコード
│       └── service_grpc.pb.go    # 生成されたgRPCコード
├── internal/
│   └── server/
│       ├── user_service.go           # gRPCサーバー実装
│       └── user_service_test.go      # テストコード
└── cmd/
    └── server/
        └── main.go               # サーバーエントリーポイント
```

## 技術スタック

- **Go**: 1.24.5
- **Protocol Buffers**: `github.com/golang/protobuf` v1.5.4
- **gRPC**: `google.golang.org/grpc` v1.74.2
- **grpc-gateway**: `github.com/grpc-ecosystem/grpc-gateway` v1.16.0

## セットアップ

### 1. 依存関係のインストール

```bash
go mod tidy
```

### 2. Protocol Buffers用ツールのインストール

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 3. Protocol Buffersからコード生成

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       api/protos/service.proto
```

## 使い方

### サーバー起動

```bash
go run cmd/server/main.go
```

サーバーは`:50051`ポートで起動します。

### API仕様

#### UserService

| メソッド | 説明 |
|----------|------|
| `ListUsers` | ユーザー一覧取得 |
| `GetUser` | ユーザー詳細取得 |
| `CreateUser` | ユーザー作成 |
| `UpdateUser` | ユーザー更新 |
| `DeleteUser` | ユーザー削除 |

#### User モデル

```protobuf
message User {
  string user_id = 1;
  string name = 2;
  string email = 3;
  int64 created_at = 4;
  int64 updated_at = 5;
}
```

### grpcurlでのテスト

```bash
# ユーザー作成
grpcurl -plaintext -d '{
  "user": {
    "user_id": "user001",
    "name": "田中太郎",
    "email": "tanaka@example.com"
  }
}' localhost:50051 satoshi0ta.go_protoc.UserService/CreateUser

# ユーザー取得
grpcurl -plaintext -d '{
  "user_id": "user001"
}' localhost:50051 satoshi0ta.go_protoc.UserService/GetUser

# ユーザー一覧取得
grpcurl -plaintext -d '{}' localhost:50051 satoshi0ta.go_protoc.UserService/ListUsers
```

### テスト実行

```bash
go test ./...
```

## 実装状況

現在はスケルトンコードの状態で、各メソッドは`Unimplemented`エラーを返します。
実際のデータベース実装は以下のTODOコメントを参考に実装してください：

- `TODO: データベース接続やリポジトリを追加`
- `TODO: データベース接続の初期化`
- `TODO: データベースからユーザー一覧を取得`
- `TODO: データベースからユーザーを取得`
- `TODO: データベースにユーザーを作成`
- `TODO: データベースでユーザーを更新`
- `TODO: データベースからユーザーを削除`

## 開発

### Protocol Buffersファイルの編集

`api/protos/service.proto`を編集後、以下のコマンドでコードを再生成：

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       api/protos/service.proto
```

### サーバー実装の拡張

`internal/server/user_service.go`のTODOコメントを実装して、実際のデータベース操作を追加してください。