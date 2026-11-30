# アーキテクチャ

traP Collection Server の設計方針と、パッケージ・ディレクトリの構成をまとめています。

設計の背景や考え方については、以下の資料も参考になります。

- https://wiki.trap.jp/user/mazrean/memo/%E8%A8%AD%E8%A8%88%E3%81%A8%E3%83%87%E3%82%A3%E3%83%AC%E3%82%AF%E3%83%88%E3%83%AA%E6%A7%8B%E9%80%A0
- https://slides.mazrean.com/ddd/

## 変更時のルール

次の2点を守れば、現在の設計を維持できる構造になっています。

- 実装は常に interface に従います。実装側の都合で interface を変えることはありません。
- interface を変更するのは、パッケージ間の直接的・間接的な依存関係が変わる場合のみです。

## 各パッケージの役割

`src` 配下の各パッケージは、直下に interface を定義し、サブディレクトリに具体的な実装を置く構成です。たとえば `repository` では、直下に interface があり、`repository/gorm2` に GORM を使った実装を置いています。各パッケージの `mock` ディレクトリには、[gomock](https://github.com/uber-go/mock) によるテスト用モックが `task` コマンドで生成されます。

- `domain`: アプリケーション全体で共通するルールとエンティティを定義します。
  - `values`: 値オブジェクトです。必ずコンストラクタ経由で生成します。
- `config`: アプリケーションの設定を扱います。
  - `v1`: 環境変数から設定を読み込む実装です。
- `service`: アプリケーションのビジネスロジックを担います。
  - `v2`: 現在メインで使われている実装です。
  - `v1`: v1 API 時代の実装です。`User` と `UserUtils` が wire の Set に登録されたまま残っていますが、現在は `v2` 側の実装が使われており、実際には利用されていません。
- `auth`: traQ を使った認証と、ユーザー情報の取得を行います。
  - `traQ`: traQ API を使った実装です。
- `cache`: オンメモリキャッシュです。ユーザー情報と座席の状態を保持します。
  - `ristretto`: [ristretto](https://github.com/dgraph-io/ristretto) を使った実装です。
- `repository`: データの永続化を担います。RDBMS を前提とした抽象化になっています。
  - `gorm2`: [GORM2](https://gorm.io/) を使って MySQL (MariaDB) に接続する実装です。
    - `schema`: DB スキーマを定義する構造体です。マイグレーションはここから生成します (詳細は [migration.md](migration.md) を参照)。
    - `migrate`: Atlas 導入前のマイグレーションコードです。新しいコードでは使いません。
- `handler`: HTTP サーバーまわりを扱います。
  - `api.go`: [Echo](https://echo.labstack.com/) サーバーを構築し、ミドルウェアとルーティングを設定します。`/api/metrics` で Prometheus 用のメトリクスも公開しています。
  - `v2`: REST API の実装です。[openapi/v2.yaml](openapi/v2.yaml) から [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) で生成したコード (`v2/openapi`) を使っています。権限チェックは `v2/checker.go` に集約しています。
  - `session`: Cookie によるセッション管理です。
  - `cron`: 定期実行ジョブです。現在は1時間ごとに、終了時刻が未記録のまま開始から3時間以上経ったプレイログを論理削除しています。
- `storage`: ゲームファイル・画像・動画の保存先です。環境変数 `STORAGE` で実装を切り替えます (未指定時は `swift`)。
  - `swift`: [ncw/swift](https://github.com/ncw/swift) (v2) を使い、OpenStack Swift 互換のオブジェクトストレージに保存します。
  - `s3`: [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2) を使い、S3 互換のオブジェクトストレージに保存します。
  - `local`: ローカルのファイルシステムに保存します。開発環境で使います。
- `wire`: [google/wire](https://github.com/google/wire) を使った DI 設定です。各パッケージの依存関係を繋ぎ合わせており、ストレージ実装の切り替えもここ (`storage.go` の `storageSwitch`) で行います。

## パッケージ間の依存関係

### レイヤーごとの依存関係

`handler` → `service` → `repository` / `storage` / `auth` / `cache` の順に依存します。
`service` より下のレイヤーは、interface を定義するパッケージ (二重線の枠) と、それを実装するサブパッケージに分かれています。
上のレイヤーは interface にのみ依存し、具体的な実装には依存しません。

```mermaid
flowchart TB
  subgraph handlerLayer["handler 層"]
    handler["handler<br/>(Echo サーバー)"]
    handlerV2["handler/v2"]
    session["handler/session"]
    cron["handler/cron"]
  end

  subgraph serviceLayer["service 層"]
    service[["service"]]
    serviceV2["service/v2"]
  end

  subgraph infraLayer["永続化・外部連携の層"]
    repository[["repository"]]
    storage[["storage"]]
    auth[["auth"]]
    cache[["cache"]]
    gorm2["repository/gorm2"]
    storageImpl["storage/swift<br/>storage/s3<br/>storage/local"]
    traQ["auth/traQ"]
    ristretto["cache/ristretto"]
  end

  handler --> handlerV2
  handler --> session
  handlerV2 --> session
  handlerV2 --> service
  cron --> service

  serviceV2 -.->|実装| service
  serviceV2 --> repository
  serviceV2 --> storage
  serviceV2 --> auth
  serviceV2 --> cache

  gorm2 -.->|実装| repository
  storageImpl -.->|実装| storage
  traQ -.->|実装| auth
  ristretto -.->|実装| cache

  auth -->|"service.UserInfo 型"| service
  cache -->|"service.UserInfo 型"| service
```

- 実線の矢印は import による依存、点線の矢印は interface の実装を表します。
- `domain` (`domain/values` を含む) と `config` はほぼすべてのパッケージから参照されるため、図では省略しています。`domain` は `src` 内の他パッケージに依存しません。
- `auth` と `cache` の interface は、戻り値に `service.UserInfo` 型を使っているため、例外的に `service` パッケージに依存しています。
- `handler/v2` は [openapi/v2.yaml](openapi/v2.yaml) から生成した `handler/v2/openapi` に依存します。
- `repository/gorm2` は DB スキーマを定義する `repository/gorm2/schema` に依存し、`schema` は `migrations` パッケージ経由で埋め込まれた SQL ファイルを参照します。

### DI による組み立て

各パッケージは具体的な実装を直接生成せず、`wire` が起動時にすべての実装を生成して interface に注入します。

```mermaid
flowchart LR
  main["main.go"] --> wire["wire"]
  wire --> handlerPkgs["handler<br/>handler/v2<br/>handler/session<br/>handler/cron"]
  wire --> serviceV2["service/v2"]
  wire --> implPkgs["repository/gorm2<br/>storage/swift・s3・local<br/>auth/traQ<br/>cache/ristretto"]
  wire --> configV1["config/v1"]
```

ストレージの実装は、環境変数 `STORAGE` に応じて `swift` / `s3` / `local` のいずれか1つだけが生成されます。

## ディレクトリ構成

```txt
.
├── docker # Docker に関する設定
│   ├── base # 開発環境のベース設定
│   ├── dev # 開発環境の設定
│   ├── production # 本番環境の設定
│   ├── tbls # tbls による DB スキーマドキュメント生成用の設定
│   └── test # テスト用の設定 (S3 互換ストレージ)
├── docs # ドキュメント
│   ├── db_schema # DB スキーマドキュメント (tbls で自動生成)
│   ├── design # 機能ごとの設計書
│   └── openapi # OpenAPI スキーマ
├── migrations # DB マイグレーションの SQL ファイル
├── pkg
│   ├── context
│   ├── option # Optional な値を表す型
│   └── random # 暗号的に安全なランダム文字列生成
├── src
│   ├── auth # 認証関連
│   │   ├── mock
│   │   └── traQ
│   ├── cache # キャッシュ関連
│   │   ├── mock
│   │   └── ristretto
│   ├── config # 設定関連
│   │   ├── mock
│   │   └── v1 # 環境変数から読み込む実装
│   ├── domain # ドメインモデル
│   │   └── values # 値オブジェクト
│   ├── handler # HTTP ハンドラ
│   │   ├── cron # 定期実行ジョブ
│   │   ├── session # セッション管理
│   │   └── v2 # ハンドラの実装
│   │       └── openapi # OpenAPI スキーマから生成されたコード
│   ├── repository # データの永続化 (RDB を想定)
│   │   ├── gorm2 # GORM を使った実装
│   │   │   ├── migrate # 古いマイグレーションのコード
│   │   │   └── schema # 新しいマイグレーションのコード
│   │   └── mock
│   ├── service # ビジネスロジック
│   │   ├── mock
│   │   ├── v1
│   │   └── v2
│   ├── storage # ストレージ関連 (ファイルの保存先)
│   │   ├── local # ローカルファイルストレージ
│   │   ├── mock
│   │   ├── s3 # S3 ストレージ
│   │   └── swift # Swift ストレージ
│   └── wire # Dependency Injection
├── task # Taskfile の設定
└── testdata # テスト用ファイル
```
