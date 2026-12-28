# trap-collection-server

[![codecov](https://codecov.io/gh/traPtitech/trap-collection-server/branch/main/graph/badge.svg)](https://codecov.io/gh/traPtitech/trap-collection-server)
[![](https://github.com/traPtitech/trap-collection-server/workflows/Release/badge.svg)](https://github.com/traPtitech/trap-collection-server/actions)
[![OpenAPI(v1)](https://img.shields.io/badge/OpenAPI(v1)-docs-brightgreen)](https://apis.trap.jp/?urls.primaryName=traP%20Collection%20v1%20API)
[![OpenAPI(v2)](https://img.shields.io/badge/OpenAPI(v2)-docs-brightgreen)](https://apis.trap.jp/?urls.primaryName=traP%20Collection%20v2%20API)
[![go report](https://goreportcard.com/badge/traPtitech/trap-collection-server)](https://goreportcard.com/report/traPtitech/trap-collection-server)
[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/traPtitech/trap-collection-server)

traP のゲームランチャー「traP Collection」のサーバーサイド実装です。

## クイックスタート

あらかじめ [Go](https://go.dev/)、[Docker](https://www.docker.com/)、[Task](https://taskfile.dev/)、[Atlas](https://atlasgo.io/)、[golangci-lint](https://golangci-lint.run/) をインストールしたうえで、次のコマンドを実行します。

```bash
# 依存関係のインストールとコード生成
task

# 開発環境の起動 (事前に docker/dev/.env へ traQ の OAuth クライアントを設定)
task dev

# テストの実行 (Docker が必要)
task test

# lint の実行 (main ブランチとの差分のみ)
task lint
```

`task dev` を実行すると、各サービスが次の URL で起動します。

- API サーバー: http://localhost:3000
- 管理画面: http://localhost:8080
- [Adminer](https://www.adminer.org/): http://localhost:8081

OAuth クライアントの設定方法をはじめとした詳しい手順は、[開発ガイド](docs/development.md) にまとめています。

## ドキュメント

| ドキュメント | 内容 |
| --- | --- |
| [開発ガイド](docs/development.md) | 開発環境の構築、コード生成、テスト、lint の手順 |
| [アーキテクチャ](docs/architecture.md) | 設計方針、各パッケージの役割と依存関係、ディレクトリ構成 |
| [このアプリが扱う概念](docs/domain.md) | game・edition・visibility などの用語と概念 |
| [運用ガイド](docs/operation.md) | デプロイとリリース、環境変数、admin の登録、依存パッケージの更新 |
| [マイグレーション](docs/migration.md) | Atlas を使った DB マイグレーションの手順 |
| [DB スキーマ](docs/db_schema/README.md) | tbls で自動生成された DB スキーマ定義 |
| [API スキーマ](docs/openapi/v2.yaml) | OpenAPI スキーマ ([traP API ドキュメント](https://apis.trap.jp/?urls.primaryName=traP%20Collection%20v2%20API) でも閲覧可能) |
| [設計書](docs/design/) | 機能ごとの設計書 |
| [引き継ぎメモ](docs/handover.md) | 実装途中の機能、既知の問題、引き継ぎ時に確認すること |
| [AGENTS.md](AGENTS.md) | AI エージェント向けの開発ガイド |

このほか、部内 wiki にも解説があります。また、[DeepWiki](https://deepwiki.com/traPtitech/trap-collection-server) では AI が生成したドキュメントの閲覧や AI への質問ができます。ただし、最新のコードが反映されているとは限らないため注意してください。
