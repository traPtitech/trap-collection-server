# このアプリが扱う概念

traP Collection で扱う主要な概念と用語をまとめています。

## game

ゲーム本体を表します。タイトルと説明が紐づいています。

## game file

ゲームを実行するためのファイルで、実体は zip ファイルです。1つの game につき複数存在します。Windows 向けの exe ファイルを含むもの、macOS 向けのアプリケーションを含むもの、JVM 向けの jar ファイルを含むものがあります。

## game video

ゲームの動画です。1つの game に対して複数あります。

## game image

ゲームの画像です。game video と同じく、1つの game に対して複数あります。

## game version

ゲームのバージョンです。1つの game に複数存在し、各バージョンには1つ以上の game file または URL、1つの game video、1つの game image が含まれます。

## edition

複数の game version をまとめて配布するための単位 (ランチャーのエディション) です。たとえば「x年のコミケ用エディション」「y年の工大祭用エディション」のように使います。以前は Launcher Version と呼ばれており、一部にその名称が残っています。

## product key

ランチャーが edition の情報を取得するための鍵です。admin が edition ごとに発行し、有効化・無効化できます。コード上では `LauncherUser` という名称が使われています。

ランチャーは `POST /editions/authorize` に product key を送り、アクセストークンを受け取ります。アクセストークンの有効期限は24時間で、以降の API では、その edition に含まれる game の情報やファイルを取得できます。product key を無効化すると、発行済みのアクセストークンもすぐに使えなくなります。

## game role

game に対する操作権限です。

- `owner`: game の所有者です。game の編集・削除、game role の変更・削除、game file・game video・game image のアップロード、game version の作成を行えます。
- `maintainer`: game の管理者です。game の編集、game file・game video・game image のアップロード、game version の作成を行えます。game の削除と、game role の変更・削除はできません。

## admin

traP Collection 全体の管理者です。edition と product key の管理に加え、すべての game を owner と同じ権限で操作できます。登録方法は [運用ガイド](operation.md#admin-の登録) を参照してください。

## genre

game のジャンルです。1つの game に複数の genre を設定できます。game への設定は maintainer 以上、genre 自体の名前の変更と削除は admin が行えます。

## play log

ランチャーで game が起動された時刻と終了した時刻の記録です。edition と game version に紐づき、game ごと・edition ごとのプレイ統計に使われます。開始から3時間以上経っても終了が記録されていないものは、定期実行ジョブで論理削除されます。

## seat

工大祭などのイベントで座席を管理するための概念です。ランチャーから現在の座席状況が送信され、空き状況を確認できます。

## game creator

game の制作者に関する情報です。1つの game に複数の game creator が紐づき、各 game creator に複数の game creator job を割り当てられます。権限を管理する game role とは独立した別情報として扱います。

## game creator job

game creator の担当役割です。「プログラマー」「プロジェクトリーダー」「デザイナー」などが該当します。あらかじめ admin が用意してすべてのゲームで共通して使う preset job と、game ごとに名前をつけて作成できる custom job の2種類があります。

## feedback

ランチャーで遊んだ人から、game ごとに設定した質問への回答とコメントを集める機能です。現在は実装の途中です。詳しくは [設計書](design/feedback-api-design.md) と [引き継ぎメモ](handover.md#フィードバック) を参照してください。

## visibility

game の公開状態を表します。`public`、`limited`、`private` の3段階があります。

| 公開状態 | game のタイトル・説明・game creator | game file・game image・game video |
| --- | --- | --- |
| `public` | 誰でも閲覧可能 | 誰でも取得可能 |
| `limited` | 誰でも閲覧可能 | 部員のみ取得可能 |
| `private` | 部員のみ閲覧可能 | 部員のみ取得可能 |

visibility にかかわらず、ランチャーは product key で認証した edition に含まれる game の file・image・video を取得できます。
