# DB マイグレーション

DB マイグレーションには [Atlas](https://atlasgo.io/) を使っており、DB スキーマを宣言的に管理できます。

## Atlas のインストール

手元で開発するには Atlas のインストールが必要です。公式ドキュメントの手順に沿って導入してください。

https://atlasgo.io/getting-started#installation

## 関連ファイル・ディレクトリ

- [`migrations/*.sql`](../migrations/): マイグレーション用の SQL ファイル本体です。ファイル名にタイムスタンプがついており、その順に実行されます。
- [`migrations/atlas.sum`](../migrations/atlas.sum): マイグレーションファイルのハッシュ値を記録するファイルです。通常は自動更新されますが、SQL ファイルを手動で編集した場合は `atlas migrate hash` で更新してください。
- [`atlas.hcl`](../atlas.hcl): DB 接続情報やマイグレーション設定を記述した Atlas の設定ファイルです。
- [`src/repository/gorm2/schema/*.go`](../src/repository/gorm2/schema/): DB スキーマを定義する Go の構造体を置いています。

## マイグレーションの書き方

Atlas には Declarative Workflows と Versioned Workflows の2種類のワークフローがあり、traP Collection では Versioned Workflows を採用しています。公式ドキュメントなどを調べるときは、Declarative Workflows の手順と混同しないよう注意してください。

DB スキーマは GORM の構造体で定義します。変更時は次の手順で進めてください。

### スキーマの定義

[`src/repository/gorm2/schema`](../src/repository/gorm2/schema/) 内の構造体を編集します。既存テーブルの変更なら対応する構造体を書き換え、新規テーブルの追加なら新しい構造体を作成してください。`gorm` タグがついた構造体がスキーマとして認識されます。

### マイグレーションファイルの生成

次のコマンドでマイグレーション用の SQL ファイルを生成します (`<migration_name>` には `add_users_table` のような名前を指定します)。

```bash
task migrate:new -- <migration_name>
```

実行すると、[`migrations`](../migrations/) ディレクトリに SQL ファイルが作成されます。

データの INSERT を追加したい場合など、生成された SQL ファイルを手動で編集しても構いません。手動で変更したあとは、`atlas.sum` を更新するため次のコマンドを実行してください。

```bash
atlas migrate hash
```

### マイグレーションの実行

マイグレーションはアプリケーション起動時に自動で走るため、手動でコマンドを実行する必要はありません。

この仕組みは [`src/repository/gorm2/db.go`](../src/repository/gorm2/db.go) に実装されています。`migrations` ディレクトリの SQL ファイルを `embed` パッケージでバイナリに埋め込み、起動時に Atlas のライブラリ経由で適用する構成です。

## マイグレーションの削除

開発中に作成したマイグレーションを取り消して書き直したい場合は、次のコマンドを実行します。

```bash
task migrate:down
```

適用済みの最新1件がロールバックされ、マイグレーションファイルも1つ削除されます。削除されるのは**更新日時が最も新しい** SQL ファイルです。ブランチを切り替えた直後などは意図しないファイルが消えることがあるため、実行後に `git status` で確認してください。ファイルは残したままロールバックだけしたい場合は、次のコマンドを使います。

```bash
task migrate:down:down-only
```

## マイグレーションの Lint

Atlas の Lint 機能でマイグレーションファイルを検査できます。なお、通常の Atlas CLI (free plan) では Lint 機能を使えないため、手元で実行したい場合は community edition をインストールしてください (GitHub Actions の CI でも community edition を使っています)。

手元で Lint を実行するコマンドは次のとおりです。

```bash
atlas migrate lint --config file://atlas.ci.hcl --env local
```

`origin/main` との差分をもとにマイグレーションの妥当性をチェックします。error が出た場合はマイグレーションファイルを修正してください。warning はそのままでも問題ありませんが、直したほうがよいケースもあるため必要に応じて対応してください。

出力メッセージの意味が分からない場合は、公式ドキュメントを参照してください。

https://atlasgo.io/lint/analyzers

Lint は GitHub Actions でも実行されます。手元の `origin/main` が古かったり (`git fetch` で更新できます)、Atlas のバージョンが異なったりすると、ローカルで通っても CI でエラーになることがあります。

## 以前のマイグレーションからの移行

Atlas 導入以前は [gormigrate](https://github.com/go-gormigrate/gormigrate) を使っており、当時のコードは [`src/repository/gorm2/migrate`](../src/repository/gorm2/migrate/) に残っています。

[`gorm2`](../src/repository/gorm2/) パッケージからの参照はすでに [`schema`](../src/repository/gorm2/schema/) パッケージへ移行済みです (`migrate` 側の構造体も `schema` パッケージへの型エイリアスになっています)。`migrate` パッケージ自体は今後も残しておく予定ですが、これから新しく書くコードでは `schema` パッケージを使ってください。
