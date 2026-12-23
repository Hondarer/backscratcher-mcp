<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-23 20:29:27 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261223-symmetry-followup-overview.md`、`261223-symmetry-followup-design.md`、`261223-symmetry-followup-discussion.md`、`261223-symmetry-followup-lightadr.md` (削除あり)
下流文書: なし (この残課題一覧を対策する継続作業の生成物パスを追記。未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。「整理状態」が「随時追記中」なら第 3 ゲート前に整理します。残課題を対策する場合は新規案件として開始し、このファイルは削除せず継続作業の進行に合わせて随時更新します。
-->

# 261223 アドバイザリ対策 残課題一覧

## 案件の識別

案件名: アドバイザリ対策  
作成日: 2026-12-23  
整理状態: 随時追記中

## 残課題一覧

Table: 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| [BL-001](#bl-001-既存の文書と文章規範の照合) | 既存の文書と文章規範の照合 | 検討時見送り | 低 | 調査済み (直しは未着手) |
| [BL-002](#bl-002-文書の事実の誤り) | 文書の事実の誤り | 調査で摘出 | 高 | 解決済み |
| [BL-003](#bl-003-windows-での-triage-の-log_query-の失敗) | Windows での `triage` の `log_query` の失敗 | 調査で摘出 | 中 | 解決済み |

## BL-001 既存の文書と文章規範の照合

### 概要と問題点

- **現状の事象**: docsfw の文章規範を従う規則にすることが決まりましたが、既存の日本語の文書が規範に沿っているかどうかは確かめていません。整形ツール `text_style_jp.py` の指摘は 0 件ですが、このツールは文章の書き方を調べません。
- **本来あるべき姿**: `docs/ja/` の 17 件と、`README.md`、`docs/README.md` の日本語が文章規範に沿っている状態です。この repo の規則と食い違う箇所では、この repo の規則を優先します。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-003](261223-symmetry-followup-discussion.md#q-003-docsfw-の規範への案内))
- **今回の見送り理由**: 文章の判断を伴う確認で、キャプションと規則の変更とは作業の性質が異なるため、範囲に含めませんでした。
- **継続作業での経緯と対処**: ユーザーの指示により、第 2 ゲートの承認の前に 19 件を全文読んで照合しました。文書は変更していません。結果は次の節のとおりです。

### 調査の結果

エージェント 6 つが分担して読み、指摘の引用が原文と一致することをスクリプトで全件確かめました。重要度と種類は、読んだエージェントの判断です。文章の指摘を 1 件ずつ見直す作業は行っていません。

- 指摘は 420 か所です。同じ形の繰り返しを含めた推定は約 640 か所です。重要度は高 19、中 285、低 116 です。
- `README.md`、`docs/README.md`、`ssh-proxy.md`、`session-env.md` はほぼ沿っています。残りの 15 件は部分的な直しが必要です。全体の書き直しが必要な文書はありません。
- 多い問題は、1 つの項目や表のセルへの詰め込み、読者の操作とツールの動作が区別できない「〜します」、呼び方の不統一 (「手元」「クライアント」「ローカル」など)、本文と「制限」の節の重複です。
- 指摘の一覧は [261223-symmetry-followup-validation.md](261223-symmetry-followup-validation.md) にあります。
- 420 か所のうち 50 か所は、文章ではなく事実についての指摘です。[BL-002](#bl-002-文書の事実の誤り) と [BL-003](#bl-003-windows-での-triage-の-log_query-の失敗) に分けました。

Table: 文書ごとの指摘の数

| 文書 | 指摘 | うち重要度が高 | うち事実 |
| --- | --- | --- | --- |
| `docs/ja/tools.md` | 89 | 7 | 4 |
| `docs/ja/development.md` | 41 | 0 | 9 |
| `docs/ja/client.md` | 36 | 0 | 3 |
| `docs/ja/user-guide.md` | 35 | 1 | 4 |
| `docs/ja/operations.md` | 30 | 3 | 14 |
| `docs/ja/reference.md` | 28 | 1 | 2 |
| `docs/ja/cli-without-mcp.md` | 23 | 0 | 2 |
| `docs/ja/remote-dns.md` | 20 | 1 | 3 |
| `docs/ja/coding-agents.md` | 20 | 1 | 0 |
| `docs/ja/vscode-remote-ssh.md` | 16 | 1 | 1 |
| `docs/ja/port-forward.md` | 14 | 2 | 2 |
| `docs/ja/session-env.md` | 14 | 0 | 0 |
| `docs/ja/ssh-password.md` | 12 | 0 | 0 |
| `docs/ja/client-proxy.md` | 11 | 1 | 0 |
| `docs/ja/code-server.md` | 10 | 1 | 4 |
| `docs/ja/container.md` | 9 | 0 | 1 |
| `README.md` | 7 | 0 | 0 |
| `docs/ja/ssh-proxy.md` | 4 | 0 | 1 |
| `docs/README.md` | 1 | 0 | 0 |
| 合計 | 420 | 19 | 50 |

規範を一律に当てはめると、読みにくくなる箇所があります。次のものは直しの対象にしないことを推奨します。

- 60 字を超える文の機械的な分割。条件と結果の対応が切れます。
- 引くための見出しを、結論を含む見出しに変えること。見出しへのリンクも切れます。
- 「置く」「書く」などの動詞と、短い丸括弧の一律の置き換え。
- 誤解を防ぐための否定文の書き換え。

### 影響範囲とリスク

- **影響対象**: `docs/ja/` の 17 件、`README.md`、`docs/README.md`。日本語版を変える場合は、対応する英語版の確認も必要です。
- **放置した場合のリスク**: 規則と文書の現状が異なる可能性が残ります。エージェントが既存の文書を手本にすると、規範と異なる書き方を続ける可能性があります。実行ファイルの動作には影響しません。

### 推奨される対応策

- **恒久対応案**: 別の案件で、重要度が高と中の指摘から、文書ごとに意味を変えずに直します。日本語版の変更に合わせて英語版も確かめます。呼び方の統一は複数の文書にまたがるため、先に使う語を決めます。
- **参考情報**: [文章規範](https://github.com/Hondarer/pub_markdown/blob/main/docs/japanese-technical-writing-guideline.md)、[LADR-004](261223-symmetry-followup-lightadr.md#ladr-004-docsfw-の規範に従う範囲)

## BL-002 文書の事実の誤り

### 概要と問題点

- **現状の事象**: 事実についての指摘 50 か所のうち、35 か所はコード、ワークフロー、CI の結果と照合し、誤りか記載漏れであることを確かめました。このうち `tools.md` 2453 行は、コードの不具合 ([BL-003](#bl-003-windows-での-triage-の-log_query-の失敗)) によるものです。14 か所は、OpenSSH などの公式の資料と文書どうしの照合で、直しが必要であることを確かめました。`client.md` 241 行は、誤りではなく説明の重複でした。確認中に、`cli-without-mcp.md` 133 行と `backscratcher-cli` の `SKILL.md` の `encoding=base64` (正しくは `content_encoding`) も見つけました。
- **本来あるべき姿**: 文書の説明とコマンド例が、いまの実行ファイルの動作と一致している状態です。

Table: 確かめた誤りと記載漏れ (行番号は `b1c6b58` の日本語版)

| 場所 | 内容 |
| --- | --- |
| `code-server.md` 59、64 行、`vscode-remote-ssh.md` 73、77 行 | オプションの表とコマンド例に `--allow-write` がない。例のとおりに登録すると導入や配置が拒否される |
| `operations.md` 102 行 | 開発用の指定例に `--allow-write` がなく、編集もコマンドの実行もできない |
| `reference.md` 180 行、`operations.md` 174 行 | 制限オプションなしで全ツールを公開する、任意のコマンドを実行できると書いてある。実際の既定は読み取り専用 |
| `port-forward.md` 181 行 | `deny_cidrs` に「一致しない」と拒否されると書いてあり、条件が逆 (英語版は正しい) |
| `port-forward.md` 124 行 | バージョンが異なると起動エラーになると書いてある。実際は警告だけで、エラーになるのはチャネルのプロトコルの版が違う場合 |
| `remote-dns.md` 61 行 | 版の印がないアダプターは起動エラーになると書いてある。実際は `--remote-dns-require` がなければアダプターなしで続行する |
| `remote-dns.md` 460 行 | 逆引きを DNS サーバーで中継できると書いてある。実際は A と AAAA だけに対応する |
| `operations.md` 232 行 | 承認を必須にするツールの一覧に `proxy_rules_update` と `forward_close` がない |
| `operations.md` 251、259、275、309 行 | `XDG_STATE_HOME`、1 日 5 個までの連番の削除、変更系のツールの抽出条件、`deploy.sh` による置き換えの記載漏れ |
| `code-server.md` 195、213、252 行 | `--proxy-allow-host` がカンマ区切りに対応しないという誤り、ソケットの場所の誤り、導入後に配布アーカイブが消えることの記載漏れ |
| `user-guide.md` 589、596 行 | 転送の単位は 1 MiB ではなく 256 KiB。`base64` は引数名ではなく `content_encoding` の値 |
| `client.md` 242 行 | `exec_start` というツールはなく、正しくは `job_start`。`internal/bridge/reconnect.go` のコメントも同じ |
| `cli-without-mcp.md` 360、460 行 | `session approve` でも確認に答えられることと矛盾する説明、`KEY:=JSON` が引数の表にないこと |
| `container.md` 23 行 | コンテナーに必要なコマンドの一覧に、`deploy.sh` が使う `cut`、`sed`、`df`、`tail`、`tr` がない |
| `ssh-proxy.md` 259 行 | Windows と macOS での権限の判定のテストを未実行と書いてある。CI では両方の OS で成功している |
| `tools.md` 85、1407、2453 行 | 続きの取得方法の表に 5 つのツールがないこと、500 バイトは `max_line_bytes` の既定値であること、Windows での `triage` の失敗 |
| `development.md` 73、144、323、378、419、758、764 行 | 存在しないツール名、パッケージ、CI のテスト、ジョブ、依存モジュールの記載漏れ |

次の 14 か所は、一次資料か文書どうしの照合で確かめました。直した後の内容は [最終仕様](261223-symmetry-followup-design.md#文書の事実の誤り-bl-002) に示します。

- OpenSSH や sudo などの一般的な動作からの指摘: `operations.md` 64、110、137、185、201 行。鍵の失効では接続中のセッションが切れないことと、`command=` だけではポート転送を防げないことを含みます。
- 文書の中か文書間の比較による指摘: `user-guide.md` 52、131 行、`client.md` 316 行、`reference.md` 577 行、`remote-dns.md` 210 行、`operations.md` 54、85 行。
- 外部の仕様か表現の判断が必要な指摘: `tools.md` 1657 行、`development.md` 376 行。

### 経緯と見送り理由

- **摘出契機**: [BL-001](#bl-001-既存の文書と文章規範の照合) の調査
- **今回の見送り理由**: なし。ユーザーの指示により、この案件で直します ([LADR-008](261223-symmetry-followup-lightadr.md#ladr-008-調査で見つかった誤りと不具合の扱い))。
- **継続作業での経緯と対処**: 最終仕様の表のすべての箇所を、日英で直しました。`sshd_config` の例は、Oracle Linux 8 の `sshd -T` で、`DisableForwarding yes` が有効になることと、直す前の例ではエージェントと Unix ドメイン ソケットの転送が残ることを確かめました。

### 影響範囲とリスク

- **影響対象**: 上の表の文書と、対応する英語版。英語版は一部だけを確かめ、`reference.md` 180 行、`code-server.md` 64 行、`port-forward.md` 124 行などに同じ誤りがありました。
- **放置した場合のリスク**: 例のとおりに登録しても導入できません。また、鍵の扱いや承認の設定を誤る可能性があります。

### 推奨される対応策

- **恒久対応案**: この案件で、BL-003 とあわせて直します。文章の見直し (BL-001) は待ちません。

## BL-003 Windows での triage の log_query の失敗

### 概要と問題点

- **現状の事象**: `batch_call` の `preset: "triage"` を Windows の接続先で呼ぶと、`log_query` だけが `unknown priority "err"` のエラーになります。Windows 11 で `b1c6b58` のビルドを実行し、残りの 4 件が成功することも含めて確かめました。
- **原因**: `internal/tools/batch.go` の `triagePreset` は、OS を問わず `priority: "err"` を渡します。`internal/tools/admin_windows.go` の `eventLevels` は `error` を受け付けますが、`err` を受け付けません。
- **本来あるべき姿**: Windows でも、`triage` が直近のエラーのイベントを返す状態です。

### 経緯と見送り理由

- **摘出契機**: [BL-001](#bl-001-既存の文書と文章規範の照合) の調査
- **今回の見送り理由**: なし。ユーザーの指示により、この案件で直します ([LADR-008](261223-symmetry-followup-lightadr.md#ladr-008-調査で見つかった誤りと不具合の扱い))。
- **継続作業での経緯と対処**: Windows では `error` を渡すように直しました。追加したテストは修正前に失敗し、修正後に成功しました。Windows 11 で実際に `triage` を呼び、5 件すべてが結果を返しました。

### 影響範囲とリスク

- **影響対象**: Windows の接続先での `triage`。`log_query` を `priority: "error"` で直接呼ぶ場合は影響を受けません。
- **放置した場合のリスク**: Windows の初動の調査で、イベント ログのエラーが得られません。`TestBatchCallTriage` は `log_query` のエラーを失敗にしないため、テストでは気付けません。

### 推奨される対応策

- **恒久対応案**: Windows では `error` を渡します。あわせて、`TestBatchCallTriage` で Windows の `log_query` の成功を確かめます。
