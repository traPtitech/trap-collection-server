# traP Collection Server / Agents Guide

## 1. アーキテクチャ (Big Picture)

- レイヤ順: `handler (REST)` → `service` → `repository` / `storage` / `auth` / `cache` / `domain`。
- 依存注入: `google/wire` (`src/wire/wire.go` → 生成物 `wire_gen.go`)。依存変更時は `task wire` か包括的に `task generate`。
- API: OpenAPI v2 (`docs/openapi/v2.yaml`) → `oapi-codegen` 生成コード `src/handler/v2/openapi`。実装は `src/handler/v2/*` に手書き。
- DB: MySQL (GORM2) リポジトリ具象は `src/repository/gorm2`。Atlas による SQL マイグレーション (`migrations/*.sql`, `atlas.hcl`)。
- ストレージ: 設定により `swift` / `local` / `s3` を `storageSwitch()` で選択 (`wire_gen.go`)。
- キャッシュ: Ristretto (`src/cache/ristretto`)。ユーザ/Seat など service + cache の 2 層。
- ドメイン値: `src/domain/values` (必ずコンストラクタで作る, 直接 struct リテラル禁止)。

## 2. よくある開発フロー (Task Runner)

| 目的                   | コマンド                   | 備考                                             |
| ---------------------- | -------------------------- | ------------------------------------------------ |
| 依存DL +コード 生成    | `task`                     | `download` + `generate` (wire + openapi + mocks) |
| 開発環境起動(v2)       | `task dev`                 | 事前に OAuth の `.env` の設定が必要              |
| テスト                 | `task test`                | Docker 必須 / Table Driven + testify             |
| Lint(diff対象)         | `task lint`                | 古いコードは無理に直さない                       |
| 自動修正試行           | `task lint:fix`            | 可能な範囲で整形                                 |
| 新規マイグレーション   | `task migrate:new -- name` | 空テンプレ生成                                   |
| マイグレーション Lint  | `atlas migrate lint --config file://atlas.ci.hcl --env local` | 順序/競合検証。community edition の Atlas が必要 |
| DB スキーマ Doc の生成 | `task tbls`                | `docs/db_schema` 更新                            |
| 全停止                 | `task down`                | dev + tbls 停止                                  |
| DB データ削除          | `task clean:db`            | 破壊的操作注意                                   |

## 3. 新規エンドポイント追加手順 (標準パターン)

1. `docs/openapi/v2.yaml` にスキーマ/paths/definitions 追加。
2. `task openapi` (または `task generate`) でコード生成。
3. `src/service/v2` にビジネスロジック追加 (権限・集約操作ここに集約)。
4. `src/repository/gorm2` など service から操作するものの実装。
5. `src/handler/v2` に HTTP ハンドラーの実装。
6. 依存が増えたら `src/wire/wire.go` の Set に interface 追加 → `task wire`。
7. Table Driven Test を `*_test.go` に追加。

## 4. 生成/編集ポリシ (Do / Don't)

| Do                                                    | Don't                                             |
| ----------------------------------------------------- | ------------------------------------------------- |
| Interface 契約を先に考え実装は従う                    | 実装都合で interface を破壊的変更                 |
| OpenAPI / SQL / wire Set を更新し再生成               | 生成物 (`wire_gen.go`, `openapi` code) を直接編集 |
| 値オブジェクトはコンストラクタ利用                    | struct リテラル直書き                             |
| Repository では `fmt.Errorf("...: %w", err)` でラップ | 下位エラーそのまま丸投げ                          |

## 5. 権限/Visibility の要点

- Visibility(`public/limited/private`) はゲーム取得系でフィルタ必須。既存 handler/service を参照し同一条件を使い回す。
- Game Role: `owner` は削除/ロール管理まで、`maintainer` は編集/ファイル追加可。
- Admin: 全ゲーム操作 + Edition 作成権限。
- 権限は handler の checker で調べる。

## 6. テストパターン (例)

Table Driven Test を採用する。

```go
testCases := []struct{ 
    name string
    input X
    wantErr bool
  }{
	  {name: "ok", input: X{...}},
  	{name: "invalid id", input: X{...}, wantErr: true},
  }
for _, testCase := range testCases { t.Run(testCase.name, func(t *testing.T) { /* require/assert */ }) }
```

または

```go
testCases := map[string]struct{ 
    input X
    wantErr bool 
  }{
	  "ok": {input: X{...}},
	  "invalid id": {input: X{...}, wantErr: true},
  }
for name, testCase := range testCases { t.Run(name, func(t *testing.T) { /* require/assert */ }) }
```

## 7. 変更の判断基準

| 判断観点           | 質問例                      | 維持方針                                         |
| ------------------ | --------------------------- | ------------------------------------------------ |
| 新規ロジックの所在 | ビジネスルールか I/O 変換か | ルール=service, I/O=handler                      |
| 依存の粒度         | DB/sql 操作が複数集約か     | 再利用/権限境界は service で統合                 |
| トランザクション   | どこで開始/commit すべきか  | service で開始し repository interface に Tx 注入 |

## 8. よくある落とし穴

- wire 再生成忘れ (`task wire` or `task generate`) → ビルドエラー。
- OpenAPI スキーマ未更新で handler 追加 → 生成コード不整合。
- 生成コードを直接編集 → 次回再生成で消滅。
- Visibility / 権限チェック抜け → 認可バグ。既存 service メソッド再利用を優先。
- 古いコードへ過度な lint 適用 → 差分が膨らむ。変更範囲最小化。

## 9. 参照ドキュメント

以下の内容は `docs` 配下にまとめている。作業に関係する項目は必ず参照すること。

| 内容 | ドキュメント |
| --- | --- |
| 設計方針、各パッケージの役割と依存関係、ディレクトリ構成 | [docs/architecture.md](docs/architecture.md) |
| このアプリが扱う概念 (game, edition, game role, visibility など) | [docs/domain.md](docs/domain.md) |
| 開発環境の構築、コード生成、テスト、lint の手順 | [docs/development.md](docs/development.md) |
| DB マイグレーション | [docs/migration.md](docs/migration.md) |
| デプロイ、環境変数、依存パッケージの更新 | [docs/operation.md](docs/operation.md) |
| 実装途中の機能、既知の問題 | [docs/handover.md](docs/handover.md) |
| DB スキーマ (tbls で自動生成) | [docs/db_schema/README.md](docs/db_schema/README.md) |
| 機能ごとの設計書 | [docs/design/](docs/design/) |
