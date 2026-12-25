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

## game role

game に対する操作権限です。

- `owner`: game の所有者です。game の編集・削除、game role の変更・削除、game file・game video・game image のアップロード、game version の作成を行えます。
- `maintainer`: game の管理者です。game と game role の削除を除き、owner と同じ操作 (game の編集、game role の変更、game file・game video・game image のアップロード、game version の作成) を行えます。

## admin

traP Collection 全体の管理者です。edition の作成に加え、すべての game を操作できます。

## seat

工大祭などのイベントで座席を管理するための概念です。ランチャーから現在の座席状況が送信され、空き状況を確認できます。

## game creator

game の制作者に関する情報です。1つの game に複数の game creator が紐づき、各 game creator に複数の game creator job を割り当てられます。権限を管理する game role とは独立した別情報として扱います。

## game creator job

game creator の担当役割です。「プログラマー」「プロジェクトリーダー」「デザイナー」などが該当します。あらかじめ admin が用意してすべてのゲームで共通して使う preset job と、game ごとに名前をつけて作成できる custom job の2種類があります。

## visibility

game の公開状態を表します。`public`、`limited`、`private` の3段階があります。

| 公開状態 | game file | game のタイトル・説明・game image・game video |
| --- | --- | --- |
| `public` | 誰でもダウンロード可能 | 誰でも閲覧可能 |
| `limited` | 部員のみダウンロード可能 | 誰でも閲覧可能 |
| `private` | 部員のみダウンロード可能 | 部員のみ閲覧可能 |
