---
name: collection-unit-tests
description: traP Collection Server の Go ユニットテストを追加・修正・レビューするときに使う。特に handler、service、repository の契約に沿ったケース設計、mock、実 DB、並列実行、assertion の方針を扱う。
---

# traP Collection Server のユニットテスト

## テストの単位とケース設計

- 原則として、公開メソッドごとにトップレベルの `Test...` 関数を1つ設ける。正常系と異常系は同じ関数のサブテストにまとめる。
- Table Driven Test のテーブルは `map[string]テストケース型` とし、`t.Run(name, ...)` で実行する。キーには入力条件と期待結果が伝わる名前を付け、ケースの実行順に依存するフィクスチャは避ける。
- 対象の interface と、HTTP エンドポイントに対応する `docs/openapi/v2.yaml` の定義から期待結果を洗い出す。正常系に加え、対象レイヤーが扱う入力不正、未認証・権限不足、対象なし、依存先のエラーなど、契約に該当する異常系を用意する。
- 並び順が契約に含まれる場合は順序も検証する。順不同の集合には `assert.ElementsMatch` や `gomock.InAnyOrder` を使う。

## 準備・実行・検証

- 各ケースを準備、対象メソッドの実行、assertion の3段階に分け、空行などで区切る。実行段階で呼び出すアプリケーションのメソッドはテスト対象に絞る。準備と後処理ではコンストラクタ、既存のテストヘルパー、GORM などを使って状態を直接作る。例えば削除テスト用の行は GORM の `Create` で挿入する。
- 1つのテスト関数でしか使わない処理は原則としてその関数内に置く。テストヘルパーを作るときは冒頭で `t.Helper()` を呼ぶ。
- テスト対象の戻り値、エラー、出力、状態変化には `assert` を使う。準備・後処理や、検証を安全に進めるための前提操作の失敗には `require` を使う。例えばフィクスチャの挿入や確認用の DB クエリには `require.NoError` を使う。
- エラーの同一性が契約なら `assert.ErrorIs` を使う。型変換、ポインタ参照、スライスの添字アクセスを続ける場合は、前提になる `assert.ErrorAs`、`assert.NotNil`、`assert.Len` などの結果が偽ならそこでケースを終了する。独立した検証は続けられる。

## 並列実行・コンテキスト・後処理

- 可能な限り `t.Parallel()` を使う。共有する可変状態がないテスト関数とサブテストは原則として並列にする。repository や storage では、ケースの読み取り・書き込み・後処理が互いに干渉する可能性があるため、無理に並列にしなくてよい。
- 対象の呼び出しには原則として、実行するケースの `t.Context()` を使う。リソースの後処理は確保後すぐに `t.Cleanup` に登録する。`t.Context()` はクリーンアップ開始前にキャンセルされるため、DB 操作など、後処理に生きたコンテキストが必要な場合は専用のコンテキストを用意する。

## レイヤーごとの方針

### Handler

- service などの依存を gomock で置き換える。v2 では `src/handler/v2/test_util.go` の `setupTestRequest` と、必要に応じてリクエストボディやセッションのヘルパーを再利用する。
- 全ケースで HTTP ステータスコードを確認する。Echo ハンドラーを直接呼ぶ場合、成功時は `httptest.ResponseRecorder`、返された `*echo.HTTPError` は型と `Code` を検証する。ルーターやエラーハンドラーを通してレスポンスを生成する場合は recorder のステータスを検証する。契約に含まれるレスポンスボディやヘッダーも確認する。

### Service

- repository、storage などの依存を gomock で置き換える。モックの期待はケース内で登録し、`gomock.NewController(t)` にはそのケースの `t` を渡して自動クリーンアップを利用する。
- handler と service の mock では、ID、公開範囲、ロック種別など、処理の結果に関わる引数を検証する。読みやすさを保てる範囲で具体値や matcher を使う。`context.Context` の伝播自体が契約でない場合は `gomock.Any()` を使ってよい。異常系で後続処理を呼ぶべきでない場合は、その呼び出しの期待を登録しない。
- モックが必要な interface を変更したら、対応する `//go:generate` か `task generate` で再生成する。

### Repository

- 実 DB を使う。`src/repository/gorm2/db_test.go` の `TestMain` が dockertest で MariaDB コンテナを起動する。既存の `testDB` と GORM を使い、fixture を直接投入し、更新系では必要に応じて保存後の行や関連を直接照会して確認する。
- 共通 DB では、ケース固有の ID などで投入・検証・削除の対象を絞る。全件取得が契約のケースやテーブル全体を掃除するケースは、他のテストの行が読み取りや削除の範囲に入らないことを確認する。

## 実行とレビュー

- 変更箇所は `go test ./src/handler/v2 -run '^Test対象名$'` のように対象パッケージ・関数を絞って確認できる。全体は `task test` を使う。repository や storage/s3 のパッケージは絞って実行する場合も `TestMain` が動くため Docker が必要。
- レビューでは、まず契約に対するケースの不足、assertion の抜け、独立して実行できるかを確認する。指摘には該当するケース、見逃す挙動や不安定になる条件、修正案を添える。
