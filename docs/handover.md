# 引き継ぎメモ

開発を引き継ぐ人に向けて、実装途中の機能、既知の問題、引き継ぎ時に確認することをまとめています。

2026年12月28日時点の内容です。最新の状況は [Issues](https://github.com/traPtitech/trap-collection-server/issues) を確認してください。

## 最初に読むもの

1. [このアプリが扱う概念](domain.md): 用語と権限
2. [アーキテクチャ](architecture.md): パッケージの役割と依存関係
3. [開発ガイド](development.md): 手元で動かす方法
4. [運用ガイド](operation.md): デプロイ、環境変数、依存パッケージの更新

## 実装途中の機能

未実装の API は `501 Not Implemented` を返します。OpenAPI の定義と DB のテーブルは、どちらの機能も作成済みです。

### game creator (ゲームの制作者)

全体の Issue は [#1415](https://github.com/traPtitech/trap-collection-server/issues/1415) です。

| API | 状態 |
| --- | --- |
| `GET /games/{gameID}/creators` | 実装済み |
| `GET /games/{gameID}/creators/jobs` | 実装済み |
| `POST /games/{gameID}/creators` | handler が未実装 |
| `DELETE /games/{gameID}/creators/{creatorID}` | handler が未実装 |
| `PUT /games/{gameID}/creators/{creatorID}/jobs` | handler と、repository の一部が未実装 |
| `POST /games/{gameID}/creators/custom-jobs` | handler が未実装 |

service は6つの API すべてに対応する処理が実装済みです。

repository の次のメソッドは、**何もせずに `nil` を返す**仮実装です。エラーにならないため、handler をつなぐ前に必ず実装してください。

- `DeleteGameCreatorPresetJobsByCreatorID` ([#1682](https://github.com/traPtitech/trap-collection-server/issues/1682))
- `DeleteGameCreatorCustomJobsByCreatorID` ([#1683](https://github.com/traPtitech/trap-collection-server/issues/1683))

### フィードバック

全体の Issue は [#1058](https://github.com/traPtitech/trap-collection-server/issues/1058)、設計は [フィードバック機能 設計書](design/feedback-api-design.md) にまとめています。

domain と `GET /games/{gameID}/feedback-config` は実装済みです。残りの6つの API は repository から handler まで未実装で、メソッドごとに [#1549](https://github.com/traPtitech/trap-collection-server/issues/1549) から [#1571](https://github.com/traPtitech/trap-collection-server/issues/1571) までの Issue に分かれています。

## 既知の問題

### 優先度が高いもの

- **Dependabot が Go モジュールを更新できない**: `mock` ディレクトリの生成コードをコミットしていないため、Dependabot が `go mod tidy` に失敗します。セキュリティ更新の PR も作られていない可能性があるので、直るまでは手動で更新してください。Renovate への乗り換えは [#1521](https://github.com/traPtitech/trap-collection-server/issues/1521) で検討中です。
- **Echo v4 のサポート終了**: v5 への更新が必要です。OpenAPI のコード生成ライブラリとの互換性も確認してください ([#1731](https://github.com/traPtitech/trap-collection-server/issues/1731))。

### その他

- **権限がないときのステータスコード**: OpenAPI では `403` と定義している場面で、実際には `401` を返すことがあります ([#1642](https://github.com/traPtitech/trap-collection-server/issues/1642))。
- **Atlas の Lint**: `atlas.sum` やファイル名の不正な変更を検出できないことがあります。マイグレーションを含む PR では、既存のファイルが変わっていないかを目でも確認してください ([#1539](https://github.com/traPtitech/trap-collection-server/issues/1539))。
- **不安定なテスト**: `src/storage/s3` の `TestImageGetTempURL` は、一時 URL の有効期限が1秒と短く、まれに失敗します。`Request has expired` で落ちた場合は再実行してください。

## 引き継ぎ時に確認すること

コードからは分からない項目です。引き継ぐ人と一緒に確認してください。

- [ ] GitHub の [trap-collection-server-owners](https://github.com/orgs/traPtitech/teams/trap-collection-server-owners) チームに新しい担当者を追加する (全ファイルの CODEOWNERS になっている)
- [ ] 本番と開発環境の admin に新しい担当者を追加する
- [ ] traQ の OAuth クライアント (本番・開発環境) の所有者を確認する
- [ ] オブジェクトストレージのアカウントとアクセスキーの管理者を確認する
- [ ] GitHub Actions の `PAT_TOKEN` の発行者と有効期限を確認する
- [ ] manifest の秘密情報を復号・編集できる人を確認する
- [ ] 部内 wiki の関連ページを更新する
