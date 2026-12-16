<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-16 12:37:29 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration24-overview.md`、`261216-backlog-iteration24-discussion.md`、`261216-backlog-iteration24-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261216 残課題対策 24 最終仕様

ファイル名: `261216-backlog-iteration24-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の CLI の改善と保守の課題を、2 つのフェーズで対処します ([LADR-002](261216-backlog-iteration24-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))。

| フェーズ | 課題 | 内容 | 主な変更対象 |
| --- | --- | --- | --- |
| 1 | `BL-055` | `call` の `--pretty` と `--field KEY` | `internal/cli/` |
| 1 | `BL-056` | `session` での `tools/list` の保持 | `internal/session/`、`internal/cli/` |
| 1 | `BL-057` | シェルの補完 (`completion`) | `cmd/backscratcher/`、`internal/cli/` |
| 2 | `BL-054` | バイナリの大きさの内訳の測定 (`make size`) と判断の文書化 | `Makefile`、`docs/ja/development.md`・`docs/en/` |
| 2 | `BL-062` | 1,000 行を超える 3 つのファイルの分割 | `internal/tools/search.go`、`internal/tools/files.go`、`internal/bridge/transfer.go` |

Table: 対象課題

決定の根拠は [LADR-005](261216-backlog-iteration24-lightadr.md#ladr-005-bl-055-call-の出力の整形)〜[LADR-009](261216-backlog-iteration24-lightadr.md#ladr-009-bl-062-大きな実装ファイルの分割の範囲) です。既定の動作は変えません。

## フェーズの境界

- フェーズ 1 は `internal/cli/`、`internal/session/`、`cmd/backscratcher/` を変えます。フェーズ 2 の分割は `internal/tools/` と `internal/bridge/transfer.go` だけを対象にし、フェーズ 1 のファイルに触れません。
- `Makefile` は両フェーズが変える可能性があります。フェーズ 2 は `size` のターゲットを加えるだけにします。

## フェーズ 1: CLI の改善

### call の出力の整形 (BL-055)

- `--pretty`: 結果を字下げ (空白 2 つ) した JSON で出します。HTML のエスケープはしません (`tools --schema` と同じ)。
- `--field KEY`: 結果の最上位のキー KEY の値だけを出します。値が文字列なら引用符なしでそのまま出し、末尾に改行がなければ 1 つ加えます。ほかの型は JSON で出します (`--pretty` と併用すると字下げ)。
- 構造化された結果がなく、テキストの結果だけの場合、`--field` は使えません (使い方の誤り、終了コード 2 ではなく、結果を受け取った後のため 1 とし、理由を標準エラーに出します)。キーがない場合も同じく 1 で、ある最上位のキーを示します。
- ツールがエラーを返した場合は、今と同じく内容を標準エラーに出し、`--field` は使いません。
- `--json` で渡す引数の扱い、進捗とログの出力は変えません。

### tools/list の保持 (BL-056)

- `session` は、接続先から取得した `tools/list` の結果を保持し、`call` (と `tools`) の問い合わせに保持した結果で答えます。最初の問い合わせで取得します。
- `notifications/tools/list_changed` を受けたとき、再接続したとき (`--reconnect`) に捨て、次の問い合わせで取得し直します。
- `call` と `tools` はいつもセッション (`--session NAME`、環境変数 `BACKSCRATCHER_SESSION`、どちらもなければ `default`) を通すため、すべての呼び出しが保持の対象です。
- 保持した結果を使ったかどうかは、セッションのログ (詳細) に記録します。結果の内容と `call` の出力は変えません。

### シェルの補完 (BL-057)

- `backscratcher completion bash|zsh|fish|powershell` で、そのシェルの補完のスクリプトを標準出力に出します。シェルの指定がないか不明なものは使い方の誤り (終了コード 2) です。
- 補完のスクリプトは、隠したサブコマンド (`backscratcher __complete ...`) を呼んで候補を得ます。候補を出す処理はすべて Go の側に置き、スクリプトは薄くします。
- 候補: サブコマンドとオプション (各サブコマンドの `FlagSet` から)、`call` と `tools` のツールの名前、`call` のツールの引数のキー (`KEY=`)。
- ツールの名前とキーは、`call` と同じ規則で選ぶセッション (コマンド ラインの `--session NAME`、環境変数 `BACKSCRATCHER_SESSION`、どちらもなければ `default`) が動いていれば、そのツールの一覧 (BL-056 の保持した結果) から出します。セッションが動いていないか問い合わせられない場合は、組み込みのツールの一覧 (`internal/tools` の登録) から出します。補完のためにセッションを開始することはありません。候補を出す処理は 1 秒を上限にします。
- 文書に、各シェルでの読み込みの手順 (`~/.bashrc`、`~/.zshrc`、`~/.config/fish/completions/`、PowerShell の `$PROFILE`) を書きます。

## フェーズ 2: 保守

### バイナリの大きさの内訳 (BL-054)

- `make size` を加えます。配布と同じフラグ (`CGO_ENABLED=0`、`-trimpath`、`-ldflags "-s -w"`) で linux/amd64 のバイナリを `dist/` に作り、全体の大きさと、シンボルの大きさをモジュール (標準ライブラリはまとめて 1 行) ごとに集計した表を出します。集計は `go tool nm -size` を使い、外部の道具を加えません。シンボルを落としたバイナリでは集計できないため、集計にはシンボル付きのバイナリを別に作ります。
- `docs/ja/development.md`・`docs/en/development.md` に、`make size` の使い方、測った内訳 (上位のモジュール、版と環境を添える)、削減の判断 (今の配布の形を保つ理由、機能を外す場合の影響) を書きます。
- 接続先の更新は、スキル `backscratcher-connect` の `deploy.sh` がハッシュの違いで送り直すことを、`user-guide.md` などの更新の節で示します (既に書かれていれば、その場所を確かめるだけにします)。

### 大きな実装ファイルの分割 (BL-062)

- `internal/tools/search.go`、`internal/tools/files.go`、`internal/bridge/transfer.go` を、関数と型を責務ごとのファイルへ移す形で分割します。同じパッケージの中の移動だけで、名前、シグネチャ、振る舞い、コメントの内容を変えません。各ファイルが 1,000 行を下回ることを目安にします。
- 移動の前後で、`go vet`、テスト、`go doc` の公開の API の一覧が変わらないことを確かめます。
- 分割は、ファイルごとに 1 コミットにします。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `cli-without-mcp.md` | `--pretty`、`--field`、`session` での `tools/list` の保持、シェルの補完。検証済みの範囲と制限 |
| `reference.md` | `call` の新しいオプション、`completion` |
| `development.md` | `make size`、大きさの内訳と削減の判断 |
| `backscratcher-cli` の `SKILL.md`、使い方の表示 | 該当する説明 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-055` | `--pretty` の字下げ、`--field` の文字列・数値・オブジェクト、キーがない場合とテキストだけの結果の終了コードと案内、ツールのエラーの扱い |
| `BL-056` | 2 回目の問い合わせで接続先へ `tools/list` を送らないこと、`list_changed` と再接続の後に取得し直すこと |
| `BL-057` | 各シェルのスクリプトの出力 (ゴールデンのファイル)、`__complete` の候補 (サブコマンド、オプション、ツールの名前、キー)、動いているセッションの一覧を使う場合と、セッションが動いていない場合の組み込みの一覧への切り替え。CI の Linux で bash の補完を実際に読み込んで候補を確かめる (可能なら zsh と fish も)。Windows で PowerShell の補完を読み込んで確かめる |
| `BL-054` | `make size` の実行と表の出力 |
| `BL-062` | 既存のテストの通過、公開の API の一覧の不変 |

Table: テスト

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. 各フェーズの PR 上の GitHub Actions CI 全 14 ジョブが通過すること。CI のログで、シェルの補完の確認が飛ばされずに動いたことを確かめること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプ・`SKILL.md` が最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない環境の項目 (CI で読み込まないシェル、各シェルの版の違い) は「未検証」と記載すること
5. 問題がなければ両フェーズの完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 実装は、先行案件 `261216-backlog-iteration23` のマージの後に始めます。
- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。
- フェーズ 1、フェーズ 2 は、それぞれ実装用のブランチ (別の worktree) で課題ごとにコミットし、別の PR にします。並行して実装し、先に CI を通ったものから順にマージし、後のものはマージの前に `main` へ取り込み直します。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います。
- 各 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| バイナリの大きさの内訳と、今の配布の形を保つ判断 | `docs/ja/development.md` (英語版も) |
| `tools/list` の保持を捨てる条件 | `docs/ja/cli-without-mcp.md` (英語版も)、コード コメント |

Table: 永続的知見の反映計画
