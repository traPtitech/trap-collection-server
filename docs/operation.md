# 運用ガイド

デプロイとリリースの流れ、環境変数、admin の登録、依存パッケージの更新など、traP Collection Server を運用するうえで必要な情報をまとめています。

## 環境

| 環境 | URL | 使われるイメージ |
| --- | --- | --- |
| 本番 | https://collection.trap.jp | `ghcr.io/traptitech/trap-collection-server:vX.Y.Z` |
| 開発 (dev) | https://collection-dev.trapti.tech | `ghcr.io/traptitech/trap-collection-server:main` |

どちらも `/api` 以下へのリクエストがこのサーバーに、それ以外は管理画面 ([trap-collection-admin](https://github.com/traPtitech/trap-collection-admin)) に振り分けられます。

デプロイ先の設定は [traPtitech/manifest](https://github.com/traPtitech/manifest) で管理しています。

- 本番: [`trap-collection`](https://github.com/traPtitech/manifest/tree/main/trap-collection)
- 開発: [`trap-collection-dev`](https://github.com/traPtitech/manifest/tree/main/trap-collection-dev) (本番の設定にパッチを当てる構成)

## デプロイの流れ

イメージのビルドは GitHub Actions、マニフェストの更新は Renovate、クラスタへの反映は Argo CD が担当します。

```mermaid
flowchart LR
  push["main へのマージ"] --> deploy["Deploy ワークフロー"]
  tag["v* タグの push"] --> release["Release ワークフロー"]
  deploy -->|":main"| ghcr["ghcr.io"]
  release -->|":vX.Y.Z / :latest"| ghcr
  deploy --> renovate["manifest の Renovate を起動"]
  release --> renovate
  renovate --> manifest["manifest のイメージを更新"]
  manifest --> argocd["Argo CD がクラスタへ反映"]
```

### 開発環境

`main` にマージすると [Deploy ワークフロー](../.github/workflows/deploy-ci.yaml) が動き、自動で開発環境まで反映されます。手動の操作は必要ありません。

### 本番環境 (リリース)

1. 開発環境で動作を確認します。
2. [GitHub Releases](https://github.com/traPtitech/trap-collection-server/releases) で、`v2.7.3` のような `v` から始まるタグを `main` に対して作成し、リリースを公開します。
3. タグの push をきっかけに [Release ワークフロー](../.github/workflows/release.yaml) が動き、イメージが公開されます。
4. Renovate が manifest のイメージタグを更新し、本番環境に反映されます。

反映されないときは、次の順に確認してください。

1. このリポジトリの Deploy / Release ワークフローが成功しているか
2. manifest に、イメージを更新する Renovate の PR が作られ、マージされているか
3. Argo CD で同期が成功しているか

### 切り戻し

manifest のイメージタグを以前のバージョンに戻します。

DB マイグレーションはアプリケーションの起動時に自動で適用されますが、イメージを戻しても**ロールバックはされません**。マイグレーションを含むリリースを戻すときは、以前のバージョンが新しいスキーマのままで動くかを先に確認してください。

## 環境変数

[`src/config/v1`](../src/config/v1/) で読み込んでいます。「必須」の変数が設定されていないと、サーバーは起動に失敗します。

### 全般

| 変数 | 必須 | 説明 |
| --- | --- | --- |
| `COLLECTION_ENV` | | `production` または `development`。未設定なら `production`。`development` では SQL のログを出力する |
| `FEATURE_V2` | ✓ | `true` を指定する。それ以外では起動しない |
| `PORT` | ✓ | 待ち受けるアドレス。`:3000` のようにコロンを付ける |
| `SESSION_SECRET` | ✓ | セッション Cookie の署名に使う秘密鍵。変更すると既存のセッションがすべて無効になる |
| `CLIENT_ID` | ✓ | traQ の OAuth クライアント ID |
| `CLIENT_SECRET` | ✓ | traQ の OAuth クライアントシークレット |

`ADMINISTRATORS` と `FEATURE_V1_WRITE` は v1 API 時代の設定で、現在は値を変えても動作に影響しません。admin の設定方法は [admin の登録](#admin-の登録) を参照してください。

### DB

| 変数 | 必須 | 説明 |
| --- | --- | --- |
| `DB_USERNAME` / `DB_PASSWORD` | ✓ | DB のユーザー名とパスワード |
| `DB_HOSTNAME` / `DB_PORT` | ✓ | DB のホスト名とポート番号 |
| `DB_DATABASE` | ✓ | データベース名 |
| `MIGRATION_EMPTY_DB` | ✓ | 空の DB から始める場合は `true`、Atlas の導入前から使っている DB では `false` |
| `MIGRATION_BASELINE` | △ | `MIGRATION_EMPTY_DB` が `false` のときは必須。適用済みとみなすマイグレーションのバージョン。本番と開発環境では、Atlas 導入時点の `20250327121655` を指定している |

### ストレージ

`STORAGE` で保存先を切り替えます。未設定なら `swift` です。本番と開発環境では `s3` を使っています。

| `STORAGE` | 必要な変数 |
| --- | --- |
| `s3` | `S3_ACCESS_KEY_ID`、`S3_SECRET_ACCESS_KEY`、`S3_REGION`、`S3_BUCKET`、`S3_ENDPOINT`。`S3_USE_PATH_STYLE` は任意 (未設定なら `false`) |
| `swift` | `OS_AUTH_URL`、`OS_USERNAME`、`OS_PASSWORD`、`OS_TENANT_ID`、`OS_TENANT_NAME`、`OS_CONTAINER`、`OS_TMP_URL_KEY` |
| `local` | `FILE_PATH` (保存先のディレクトリ) |

### 環境変数を追加・変更するとき

1. `src/config` に interface、`src/config/v1` に実装を追加します。
2. [`docker/dev/compose.yaml`](../docker/dev/compose.yaml) または [`docker/base/compose.yaml`](../docker/base/compose.yaml) に、手元の開発環境用の値を追加します。
3. manifest の `trap-collection` と `trap-collection-dev` の両方に値を追加します。秘密情報は sops で暗号化します (手順は manifest の README を参照)。
4. このページの表を更新します。

必須の変数を増やす場合は、**先に manifest へ追加**してください。順序が逆だと、新しいイメージが起動に失敗します。

## GitHub Actions のシークレット

| 名前 | 用途 |
| --- | --- |
| `PAT_TOKEN` | manifest の Renovate を起動する。失効すると、イメージを公開しても環境に自動で反映されなくなる |
| `CODECOV_TOKEN` | テストのカバレッジを Codecov に送信する |

## admin の登録

admin は DB の `admins` テーブルで管理しています。すでに admin がいる環境では、admin が管理画面または `POST /api/v2/admins` から追加できます。

admin が1人もいない環境では、最初の1人を DB に直接登録します。`user_id` には traQ ID ではなく、ユーザーの UUID を指定してください。UUID は、ログインした状態で `GET /api/v2/users/me` を呼ぶと確認できます。

```sql
INSERT INTO admins (user_id) VALUES ('<ユーザーの UUID>');
```

## 依存パッケージの更新

Dependabot が毎週土曜日に更新 PR を作ります。設定は [`.github/dependabot.yaml`](../.github/dependabot.yaml) にあります。

- CI が通っていて、メジャーバージョンの更新でなければ、基本的にそのままマージできます。
- メジャーバージョンの更新は、リリースノートで破壊的変更を確認してからマージしてください。
- PR をマージするたびに開発環境へデプロイされます。
- Atlas のイメージ (`arigaio/atlas`) は更新時にエラーが出るため、`docker/dev` と `docker/production` では Dependabot の対象から外しています。更新するときは、両方の Dockerfile を手動で変更してください。

### MariaDB や tbls の更新で `tbls` の CI が落ちたとき

DB スキーマのドキュメントには MariaDB のバージョンも記録されるため、更新 PR の `tbls` ジョブが失敗することがあります。PR のブランチで再生成し、差分をコミットしてください。

```bash
task tbls
```

`schema.json` のバージョン表記だけが変わっていれば問題ありません。それ以外にも差分がある場合は、スキーマの解釈が変わっていないかを確認してください。

## 監視

- **メトリクス**: `/api/metrics` で Prometheus 形式のメトリクスを公開しています。リクエストの統計に加え、DB の状態も取得できます。
- **ログ**: リクエストログとエラーログを標準出力・標準エラー出力に出しています。
- **定期実行ジョブ**: 1時間ごとに、開始から3時間以上経っても終了が記録されていないプレイログを論理削除しています。実行時には `DeleteLongLogs` から始まるログが出ます。
