<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-17 19:13:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261217-default-read-only-overview.md`、`261217-default-read-only-discussion.md`、`261217-default-read-only-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261217 既定の読み取り専用 最終仕様

ファイル名: `261217-default-read-only-design.md`

## 概要

接続先の `backscratcher --mcp` の既定を読み取り専用にし、新しい起動オプション `--allow-write` を指定したときだけ書き込みを有効にします。既存の `--read-only` は廃止します。`backscratcher` の初期配置、入れ替え、削除は、既定の読み取り専用でも、スクリプトと SSH の経路でこれまでどおり行えます。

Table: 仕様の要点

| 項目 | 仕様 | 根拠 |
| --- | --- | --- |
| 既定 | 読み取り専用 (今の `--read-only` と同じ振る舞い) | [LADR-001](261217-default-read-only-lightadr.md#ladr-001-案件の起点と要求) |
| 書き込みの有効化 | `--allow-write` | [LADR-005](261217-default-read-only-lightadr.md#ladr-005-書き込みのオプションと既存の---read-only) |
| `--read-only` | 廃止。指定すると起動をエラーで止める | [LADR-005](261217-default-read-only-lightadr.md#ladr-005-書き込みのオプションと既存の---read-only) |
| 配置・入れ替え・削除 | `deploy.sh`・`uninstall.sh` と SSH。実装は変えず、文書とスキルに明記 | [LADR-004](261217-default-read-only-lightadr.md#ladr-004-配置と入れ替えと削除の経路) |
| 手元側 (`bridge`) | 対象外 (`transfer_pull` の手元への保存はこれまでどおり) | [LADR-004](261217-default-read-only-lightadr.md#ladr-004-配置と入れ替えと削除の経路) |
| 周知 | `instructions` の案内、エラーの文、リリースのノート、運用ガイド | [LADR-006](261217-default-read-only-lightadr.md#ladr-006-既存の利用者への周知) |

## 接続先の起動オプション

Table: 新しいオプション

| オプション | 値 | 説明 |
| --- | --- | --- |
| `--allow-write` | なし | 接続先を変更するツール (`readOnlyHint` のないツール) を公開し、`transfer_push` などの書き込みの転送と、`net_request_http`・`net_exchange` の読み取り以外の用途を許します |

- オプションなしの既定は、今の `--read-only` を指定したときと同じです: `readOnlyHint` のないツールを公開せず、`net_request_http` と `net_exchange` を読み取りの用途に限り、書き込みの転送 (`push`、`mkdir`、`symlink`、`remove`) を拒みます。
- `--read-only` を指定すると、起動を次の文のエラーで止めます (終了コードは、ほかの不正なオプションと同じです)。
    - `--read-only was removed: the target is read-only by default; remove --read-only (use --allow-write to enable tools that change the target)`
- `--tools`、`--allow-path`、`--confirm` など、ほかの制限との組み合わせは、今の `--read-only` なし・ありの関係をそのまま `--allow-write` あり・なしに置き換えます。`--tools` の `readonly`・`destructive` の選択子の意味は変えません。
- 内部のポリシー (`internal/policy` の `ReadOnly`) は残し、`--allow-write` がないときに真にします。

## 状態と案内

- `sys_get_info` の `restrictions` と、`sys_help` の制限の表は、既定の読み取り専用を制限として示します (今の `--read-only` と同じ項目)。表示の名前は、読み取り専用であることと `--allow-write` がないことが分かる文にします。
- 読み取り専用で動いているとき、`initialize` の応答の `instructions` に、次の旨を加えます: 接続先は読み取り専用で起動しており、ファイルの変更、コマンドの実行、書き込みの転送には、接続先の起動オプション `--allow-write` が要ること。エージェントは回避を試みず、利用者に伝えること。
- `transfer_push` などの書き込みの転送のエラーの文を、`the target is read-only (started without --allow-write), so transfers cannot <op>` にします (`internal/transfer/target.go`)。
- ほかに `--read-only` を名指すエラーや説明の文 (埋め込みヘルプ、ツールの説明) も、新しい既定と `--allow-write` に合わせます。

## 配置・入れ替え・削除

- 実装は変えません。スキルの `deploy.sh` (初期配置と入れ替え) と `uninstall.sh` (削除) は、`remote.sh` を通して SSH のコマンドで接続先を操作し、MCP を通らないため、接続先の読み取り専用の影響を受けません。
- `docs/ja/operations.md` の配置・更新・削除の節と、`backscratcher-connect` の `SKILL.md` に、既定の読み取り専用でもこれらの手順を使えることを明記します。
- MCP のツール (`transfer_push`、`fs_remove` など) で `backscratcher` を入れ替える手順は、`--allow-write` の接続先でだけ使えると明記します。

## 書き込みを使う機能への影響

次の機能は書き込みを使うため、文書とスキルの手順に、接続先の `--allow-write` が要ることを明記します。

- code-server の導入 (`transfer_push` で導入のキットを送ります)
- VS Code Remote-SSH 向けの構成
- `exec_*`、`fs_write` などを使う手順の例 (`README.md`、`docs/ja/coding-agents.md`、`docs/ja/container.md` ほか)
- 接続先のプロファイルの例 (`cmd/backscratcher/profile.go` の `"target": ["--read-only"]`) は、`--allow-write` の例に改めます。

また、`backscratcher-code-server` の `SKILL.md` の「`bridge` は `--read-only` の接続先には `--no-transfer` なしで起動しない」という記述は、コードと照らして確かめ、合わない場合は直します (書き込みの転送は操作ごとに拒否されます)。

## テスト

Table: テスト

| 対象 | テスト |
| --- | --- |
| 既定 | オプションなしで `readOnlyHint` のないツールが非公開になること、書き込みの転送が新しい文のエラーになること、`net_request_http`・`net_exchange` の制限 |
| `--allow-write` | 変更系のツールの公開、書き込みの転送、`--tools`・`--allow-path`・`--confirm` との組み合わせ |
| `--read-only` | 指定するとエラーで起動を止め、文に `--allow-write` を含むこと |
| 案内 | 読み取り専用のときだけ `instructions` に案内が入ること、`restrictions` と `sys_help` の表示 |
| 既存のテスト | 書き込みのツールを使う既存のテスト (実際の `backscratcher --mcp` を起動するもの、`bridge` の転送の結合テストなど) に `--allow-write` を加え、`--read-only` を使うものは既定に置き換えること |

## ドキュメントの更新

日本語版を先に書き、同じコミットで英語版 (`docs/en/`) に反映します。

Table: ドキュメントの更新

| 文書 | 内容 |
| --- | --- |
| `docs/ja/reference.md` | オプションの表 (`--allow-write` の追加、`--read-only` の削除)、読み取り専用の節を既定の説明に書き換え、検証済みの範囲 |
| `docs/ja/tools.md` | 各ツールの「`--read-only` で非公開」を「既定で非公開 (`--allow-write` で公開)」に |
| `docs/ja/operations.md` | 配置・更新・削除が既定でも使えること、`authorized_keys` の `command=` の例、`--read-only` を指定した場合のエラーと対処 (文書は現在の仕様だけを書き、移行の経緯はリリースのノートに書きます) |
| `docs/ja/client.md`、`client-proxy.md`、`port-forward.md`、`session-env.md`、`code-server.md`、`vscode-remote-ssh.md`、`container.md`、`development.md` | `--read-only` の記述を既定と `--allow-write` に合わせる |
| `README.md` (英語と日本語) | 制限の機能の説明 |
| `.agents/skills/*/SKILL.md` | `backscratcher-connect`、`backscratcher-code-server`、`backscratcher-vscode-remote-ssh` の記述と手順 |
| 埋め込みヘルプ | 接続先のオプションの説明 |

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプ・`SKILL.md` が最終仕様と一致し、`--read-only` を現在の仕様として説明する記述が残っていないこと。`AGENTS.md` の文書規約に適合していること
5. 問題がなければ完了後に GitHub Release を発行し、ノートに互換性のない変更 (既定の反転、`--read-only` の廃止) と移行の手順を書く (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。
- 実装は 1 つのブランチ (worktree) で行い、1 つの PR にします。作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います ([LADR-002](261217-default-read-only-lightadr.md#ladr-002-推進体制と委譲方針))。
- 同時に進める案件 `261217-channel-compression` と `client.md`・`reference.md` が重なるため、後にマージする PR は、マージの前に `main` を取り込み直します。
- PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

Table: 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 既定を読み取り専用にする理由と、配置・入れ替え・削除が SSH の経路で行えること | `docs/ja/reference.md`、`docs/ja/operations.md` (英語版も) |
| `--read-only` を指定した場合のエラーと対処 | `docs/ja/operations.md` (英語版も) |
| 既定の反転と `--read-only` の廃止による移行の手順 | リリースのノート |
