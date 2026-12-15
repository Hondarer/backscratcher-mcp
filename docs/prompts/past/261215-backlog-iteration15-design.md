<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-15 06:52:07 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration15-overview.md`、`261215-backlog-iteration15-discussion.md`、`261215-backlog-iteration15-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261215 残課題対策 15 最終仕様

ファイル名: `261215-backlog-iteration15-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) のセキュリティ境界に関する 3 課題を対処します。

| 課題 | 内容 | 主な変更対象 |
| --- | --- | --- |
| `BL-002` | 上流プロキシ経由で、手元で名前解決できない宛先が拒否範囲の検査を素通りする | `internal/policy/hosts.go`、`internal/clientproxy/`、`internal/bridge/`、`internal/tools/net_http.go`、`internal/config/`、`cmd/backscratcher/` |
| `BL-003` | `--confirm` の承認時点と実行時で対象が変わっても実行し、検査から書き込みまでの間の差し替えにも備えていない | `internal/tools/policy.go`、`tools.go`、`edit.go`、`files.go`、`fsops.go`、`atomic.go`、`net_http.go` |
| `BL-009` | `ssh-askpass` が呼び出し元を確かめずに保存済みのパスワードを返す | `internal/sshpass/` |

Table: 対象課題

## 上流プロキシ経由で名前解決できない宛先 (BL-002)

### 現行の検査 (変更しない部分)

クライアント プロキシと `net_request_http` は、上流プロキシの有無にかかわらず、要求の前に次を検査します。この検査は変更しません。

- ホスト名の拒否規則 (glob) との照合
- リテラル IP と拒否範囲 (CIDR、プライベート アドレス) の照合
- 名前を手元で解決し、得られたすべての IP と拒否範囲の照合

直接接続では、これに加えて接続時に実際の IP を検査します。

### 解決できない名前の扱い

拒否範囲 (CIDR 規則またはプライベート アドレスの拒否) が設定されていて、上流プロキシを経由する要求の宛先名を手元で解決できないときの扱いを、新しいオプションで選べるようにします。

| 側 | オプション | 効く条件 | 指定しない場合 (既定) | 指定した場合 |
| --- | --- | --- | --- | --- |
| bridge (クライアント プロキシ) | `--proxy-deny-unresolved` (値なし) | `--proxy` があり、`--proxy-deny-host` の CIDR 規則または `--proxy-deny-private` があり、要求が上流プロキシ (`HTTP_PROXY` など) を経由するとき | 上流プロキシへ渡し、監査ログに記録 | 拒否 |
| target (`net_request_http`) | `--deny-unresolved` (値なし) | `--deny-private` があり、要求が環境変数・クライアント経由のプロキシ、または `proxy` 引数のプロキシを経由するとき | 上流プロキシへ渡し、監査ログに記録 | 拒否 |

Table: 解決できない名前の扱いを選ぶオプション

- 拒否範囲がない場合、両オプションは何もしません。`--proxy-deny-unresolved` を `--proxy` なしで指定した場合は、既存の `--proxy-deny-private` と同じく使い方の誤りとします。
- 拒否するときのエラー: `cannot resolve HOST locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it` (target 側は `--deny-unresolved`)。クライアント プロキシは既存の拒否と同じ応答 (HTTP 403、CONNECT の拒否) を返します。
- 既定で通すときは、監査ログに記録します。クライアント プロキシは既存の `proxy_connect` 記録の `reason` に `unresolved: denied ranges not checked` を入れます。`net_request_http` はツール呼び出しの記録に同じ理由を残します。
- 名前解決の失敗と、解決はできたが IP がない応答は、どちらも「解決できない」として扱います。

> [!NOTE]
> 手元で解決した IP と、上流プロキシが解決して接続する IP が一致する保証はありません (内部向けと外部向けで DNS の答えが違う構成や、解決のたびに答えを変える DNS)。この差はどの設定でも塞げないため、制限として文書に記載します。

## 承認時点の対象の照合 (BL-003)

### 対象のツール

`--confirm` で確認を求めるツールのうち、書き込み先 (`PathArgs` の書き込み側) または項目操作 (`EntryPathArgs`) のパスを持つツールを対象にします: `fs_write`、`fs_edit`、`fs_mkdir`、`fs_chmod`、`fs_move`、`fs_copy` (コピー先)、`fs_symlink`、`fs_remove`、`net_request_http` (保存先)。

### 記録する状態

1 回目の呼び出し (承認要求を返すとき) に、対象の各パスを `Lstat` し、次の状態を記録します。シンボリックリンクはたどりません。

| 項目 | 内容 |
| --- | --- |
| 有無 | 存在しない場合は「なし」を記録する |
| 種類 | 通常ファイル、ディレクトリ、シンボリックリンク、その他 |
| 同一性 | Unix はデバイスと inode。Windows はボリューム シリアル番号とファイル インデックス |
| サイズと更新時刻 | 通常ファイルとシンボリックリンクのみ (ディレクトリは中身の変更で変わるため記録しない) |
| リンクの参照先 | シンボリックリンクの場合、`Readlink` の結果 |

Table: 承認時点に記録する対象の状態

### 署名と照合

- 記録した状態を、署名付きの承認状態 (`RequestState`) に含めます。署名の対象は、既存のツール名、引数のバイト列、使い捨ての値に、この状態を加えたものです。
- 2 回目の呼び出し (承認の応答付き) では、パス検査をやり直した後、同じ方法で状態を取り直し、承認状態の状態と比べます。1 項目でも違えば実行せず、次のエラーを返します: `the target PATH changed while waiting for confirmation; call again to confirm the current target`。使い捨ての値はこの場合も使用済みにします。
- 承認要求の文言 (`allow NAME with ARGS?`) は変えません。

## 実行直前の同一性確認 (BL-003)

確認の有無にかかわらず、対象のツールは、パス検査の後、書き込み・削除・移動・属性変更を行う直前に、対象が検査したものと同じかを確かめます。違えば実行せず、`the target PATH changed after it was checked; nothing was changed` を返します。

| 操作 | 方法 |
| --- | --- |
| 既存ファイルの上書き (`fs_write`、`fs_edit` の通常の書き込み、`net_request_http` の保存) | Unix は解決済みのパスを `O_NOFOLLOW` で開き、開いたファイルの同一性 (`Fstat`) を検査時の同一性と照合する。Windows は開いたハンドルの同一性を照合する |
| 置き換え (`atomic: true`) | 一時ファイルを作った後、置き換える直前に置き換え先の同一性を照合する |
| 削除・移動・属性変更・リンク作成 | 操作の直前に対象を `Lstat` し、検査時の同一性・種類と照合する |

Table: 実行直前の同一性確認

> [!IMPORTANT]
> この確認は、対象のパスそのものの付け替えを防ぎます。照合から実際のシステム コールまでのごく短い間や、親ディレクトリの付け替えは防げません (OS ごとの `openat` 系の仕組みが必要です)。この範囲は制限として文書に記載します。

## ssh-askpass の呼び出し元の判定 (BL-009)

### 判定

`Serve` は保存済みのパスワードを返す前に、呼び出し元 (ヘルパーの直接の親プロセス) を次のとおり判定します。判定は、テストで差し替えられるパッケージ変数にします。

1. 実行ファイルのフル パスを取得します。

    | OS | 取得方法 |
    | --- | --- |
    | Linux | `/proc/<pid>/exe` の `Readlink` |
    | macOS | `sysctl` の `kern.procargs2` (実行パス) |
    | Windows | `QueryFullProcessImageName` |
    | その他 | 取得できない (判定失敗) |

    Table: 呼び出し元の実行ファイルの取得方法

2. ファイル名が `ssh` (Windows は大文字小文字を区別せず `ssh.exe`) であることを確かめます。
3. そのファイルが backscratcher 自身の実行ファイル (`os.Executable`) と同じファイル (`os.SameFile`) でないことを確かめます。VS Code 向けのラッパー (backscratcher を `ssh` の名前で置いたもの) から直接呼ばれた場合は、この確認で失敗します。

判定は、ヘルパーを起動した直接の親プロセスに対して行います。Windows の `sshProcessID` は、Git for Windows の `ssh.exe` が自身を起動し直す場合に備えて連続する `ssh.exe` の祖先のうち最も外側を返しますが、VS Code 向けラッパー (`ssh.exe` の名前の backscratcher) は `exec` できず本物の `ssh.exe` の親として残るため、最も外側を判定するとラッパー自身が対象になります。このため判定には `sshProcessID` を使わず、初回利用の記録だけに `sshProcessID` を使います (実装時の修正。WBS 4.4 の経緯を参照)。

### 判定に失敗したとき

保存済みのパスワードは返さず、標準エラーに `backscratcher askpass: the caller is not ssh (REASON), so the stored password is not sent` を出します。そのうえで、保存済みのパスワードがないプロンプトと同じく、以前のヘルパー (`BACKSCRATCHER_SSH_ASKPASS_NEXT`) へ渡すか、標準エラーが端末なら端末で尋ねます。どちらもなければ失敗します。初回利用の記録 (`firstUse`) や拒否済みの記録は変更しません。

> [!NOTE]
> 同じユーザーのプロセスは、本物の `ssh` を起動して偽のサーバーへ接続させれば (`ProxyCommand` など)、そのサーバーでパスワードを受け取れます。この判定は `ssh` 以外のプログラムが直接パスワードを取り出すことを防ぐもので、この制限は文書に記載します。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `client-proxy.md` | 接続時のアドレス検査は直接接続だけに当てはまること、上流プロキシ経由の検査範囲、`--proxy-deny-unresolved`、監査ログの記録。検証済みの範囲と制限 (手元とプロキシの名前解決の違い) |
| `reference.md` | `--proxy-deny-unresolved` と `--deny-unresolved` のオプション表。`net_request_http` のプロキシ経由時の検査範囲 |
| `tools.md` | `--confirm` の承認時点の照合と実行直前の同一性確認、エラー文言。検証済みの範囲と制限 (親ディレクトリの付け替え) |
| `operations.md` | `--deny-private` と併用する `--deny-unresolved` の運用 (該当箇所がある場合) |
| `ssh-password.md` | 呼び出し元の判定、判定に失敗したときの動作、対応 OS (その他の OS では保存済みのパスワードを返さない)。検証済みの範囲と制限 (本物の `ssh` を使った取り出し) |
| `internal/tools/help/` | `--confirm` と `net_request_http` の説明に該当する箇所 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-002` | 上流プロキシ (テスト用) 経由で、解決できない名前が既定では通って監査ログに記録されること、オプション指定時は拒否されること、拒否範囲がない場合は何もしないこと。クライアント プロキシの CONNECT と通常の HTTP、`net_request_http` の環境変数プロキシと `proxy` 引数。オプションの解析と使い方の誤り |
| `BL-003` 照合 | 承認待ちの間に内容の変更、シンボリックリンクの付け替え、削除、新規作成をすると 2 回目が拒否されること。変更がなければ実行されること。署名の改ざんで拒否されること |
| `BL-003` 直前確認 | 検査後に対象を付け替えたときに実行しないこと (テスト用のフックで検査と実行の間に差し替える)。Unix の `O_NOFOLLOW` と Windows のハンドル照合 |
| `BL-009` | 判定の差し替えで、`ssh` の場合は返し、名前が違う・backscratcher 自身・取得できない場合は返さずに以前のヘルパーまたは端末へ渡すこと。Linux・macOS・Windows の実行ファイル取得 (自プロセスや子プロセスで確認) |

Table: テスト

既存の `sshpass` のテストは `Serve` をテストのプロセス内で呼ぶため、判定を差し替えて実行します。

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプが最終仕様と一致し、`AGENTS.md` の文書規約に適合していること
5. 問題がなければ案件完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映した後、実装用のブランチで課題ごとにコミットします (`BL-002`、`BL-003`、`BL-009`、ドキュメント)。
- 作業は `grok` → `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います。原因の深い調査が必要な場合は Fable (`claude --model fable`) を使います。
- 実装 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 上流プロキシ経由の検査範囲と、解決できない名前の扱い | `docs/ja/client-proxy.md`・`reference.md` (英語版も)、`internal/policy/hosts.go` と `internal/clientproxy/gateway.go` のコード コメント |
| 承認状態に対象の状態を含める理由と、実行直前の確認で塞げない範囲 | `docs/ja/tools.md` (英語版も)、`internal/tools/policy.go` と書き込み処理のコード コメント |
| `ssh-askpass` の呼び出し元の判定と、その限界 | `docs/ja/ssh-password.md` (英語版も)、`internal/sshpass/askpass.go` のコード コメント |

Table: 永続的知見の反映計画
