# 開発ガイド

開発環境の立ち上げからコード生成、テスト、lint の実行まで、日々の開発で使う手順をまとめています。

## 開発に必要なツール

以下のツールをインストールしてください。

- Go (最新版)
- Docker
- [Task](https://taskfile.dev/) (タスクランナー)
- [Atlas](https://atlasgo.io/) (DB マイグレーションツール。詳細は [migration.md](migration.md) を参照)
- [golangci-lint](https://golangci-lint.run/) (静的解析ツール)

ツールの準備が済んだら、最初に次のコマンドを実行します。Go の依存パッケージの取得とコード生成がまとめて走ります。

```bash
task
```

`src/service/mock` などのディレクトリにファイルが生成されていれば準備完了です。

## コード生成

以下のファイルやディレクトリは自動生成されるため、直接編集しないでください。変更が必要なときは、生成元のファイルを編集したうえで再生成します。

| 生成物 | 生成元 | 再生成コマンド |
| --- | --- | --- |
| `src/wire/wire_gen.go` | `src/wire/*.go` | `task wire` |
| `src/handler/v2/openapi` | [openapi/v2.yaml](openapi/v2.yaml) | `task openapi` |
| 各 `mock` ディレクトリ | 各パッケージの interface | `task generate` |

`task generate` を実行すると、内部で `go generate ./...` が走り、上記のすべてを一括で再生成できます。

## 開発環境の起動

まず、[traQ BOT Console](https://bot-console.trap.jp/docs/client/create) の手順に沿って traQ の OAuth クライアントを作成します。リダイレクト先 URL には `http://localhost:8080/callback`、スコープには「読み取り」を指定してください。

次に、取得した認証情報を `docker/dev/.env` に記載します。

```.env
CLIENT_ID={{traQのClientのClientID}}
CLIENT_SECRET={{traQのClientのClientSecret}}
```

設定が済んだら、次のコマンドで開発環境を起動します。

```bash
task dev
```

起動後は、以下の URL から各サービスにアクセスできます。

- API サーバー: http://localhost:3000
- 管理画面 (Web UI): http://localhost:8080
- [Adminer](https://www.adminer.org/): http://localhost:8081

開発環境でアップロードしたファイルは、ローカルの `cache` ディレクトリに保存されます。

開発環境を停止するときは、次のコマンドを使います。

```bash
task down
```

### 管理画面の更新

管理画面は、イメージのビルド時に [trap-collection-admin](https://github.com/traPtitech/trap-collection-admin) の最新リリースを取得して配信する仕組みです。新しいバージョンを取り込みたい場合は、次のコマンドでイメージを再ビルドしてください。

```bash
task update-frontend
```

### DB のデータ削除

次のコマンドで DB のデータを削除できます。

```bash
task clean:db
```

## テストの実行

GitHub Actions と同じテストをローカルで実行できます。DB に関わるテストには Docker が必要です。

```bash
task test
```

実行中、いったん出力が止まってからテストのログが流れ始めるまで、20秒ほど間が空く点に注意してください。

`task test` はすべてのテストを一括実行します。開発中に特定のテスト関数だけを回したい場合は、コマンドで対象を指定する手もありますが、エディタの機能を使うほうが手軽です。たとえば VS Code なら、テスト関数の上に表示される「run test」ボタンやコマンドパレットから個別に実行できます。

## lint の実行

静的解析には golangci-lint を使っています。既存の古いコードには現在のルールに沿っていない箇所もありますが、そこまで遡って修正する必要はありません。新しく書くコードだけルールに従えば十分です。

`main` ブランチとの差分 (自分が変更した範囲) を対象に、次のコマンドで静的解析を実行できます。

```bash
task lint
```

自動修正できる項目をまとめて直すコマンドもあります。

```bash
task lint:fix
```

GitHub Actions でも同様に `main` ブランチとの差分を検査しています。ただし CI のログにはすべてのエラーが出力されるため、自分の PR に含まれる箇所だけを確認・修正してください。

## DB スキーマドキュメントの再生成

DB スキーマのドキュメントは [tbls](https://github.com/k1LoW/tbls) で生成しており、[db_schema](db_schema/README.md) から参照できます。再生成するときは次のコマンドを実行します。

```bash
task tbls
```

## API スキーマ

API スキーマは OpenAPI で定義しており、[openapi/v2.yaml](openapi/v2.yaml) に記述されています。`src/handler/v2/openapi` 以下のコードはこの定義から生成されます。仕様をブラウザで確認したい場合は、[traP API ドキュメント](https://apis.trap.jp/?urls.primaryName=traP%20Collection%20v2%20API) を参照してください。
