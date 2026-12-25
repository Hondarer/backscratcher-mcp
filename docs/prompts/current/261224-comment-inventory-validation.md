<!--
生成元: agree-before-implement スキル
文書種別: 検証記録 (validation)
最終更新日時: 2026-12-25 14:52:27 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261224-comment-inventory-overview.md` (「調査の進め方」)
-->

# 261224 文書とコメントの棚卸 調査の記録

`agy` 1.6.3 (`gemini-helium-xhigh`) が、文書とコメントをコードと照らして挙げた指摘の一覧です。行番号は `23ec44d` の時点のものです。種類、重要度、問題、提案は `agy` の判断です。「照合」は、claude code がコードや文書と照らした結果です。

## 調査の状況

27 分担の調査がすべて終わりました (延べ 793 ファイル)。どの分担も、対象の全ファイルを読み終えたと報告しています。

`docs/prompts/` は調べていません。

## 集計

指摘は 434 件です。日英の同じ箇所への指摘を 1 件と数えると、330 件です。引用は、全件が原文の指定の行と一致することをスクリプトで確かめました。

Table: 種類と重要度ごとの件数 (日英の重複を除く)

| 種類 | 高 | 中 | 低 | 計 |
| --- | --- | --- | --- | --- |
| 誤り (`incorrect`) | 14 | 88 | 55 | 157 |
| 古い記述 (`stale`) | 1 | 8 | 34 | 43 |
| 参照切れ (`broken-ref`) | 0 | 1 | 3 | 4 |
| 食い違い (`mismatch`) | 0 | 8 | 20 | 28 |
| 重複 (`duplicate`) | 0 | 0 | 1 | 1 |
| 規則違反 (`rule`) | 0 | 1 | 3 | 4 |
| 不明瞭 (`unclear`) | 0 | 12 | 60 | 72 |
| 説明不足 (`missing`) | 0 | 6 | 15 | 21 |
| 計 | 15 | 124 | 191 | 330 |

## 指摘の照合

前半の 157 件のうち、重要度「高」の 12 件すべてと、それ以外から無作為に選んだ 20 件を、claude code がコードや文書と照らしました。無作為の 20 件は、`internal/policy` と `client.md` の指摘を除いて選びました。このほか、「コードやテストの動作に関わる指摘」の最初の 5 件も照らしました。前半の残りの 120 件は、effort を low にした Claude Opus 5.6 のエージェント 5 つに分けて照らしました。その判定のうち、動作に関わる 8 件、採用しない 9 件、妥当とした指摘から無作為に選んだ 10 件は、claude code が原文でも確かめ、どれも判定のとおりでした。

後半の 173 件は、同じ設定のエージェント 7 つに分けて照らしました。その判定のうち、重要度「高」の 3 件、動作に関わる 24 件、採用しない 10 件のすべてと、妥当とした指摘から無作為に選んだ 15 件は、claude code が原文でも確かめ、どれも判定のとおりでした。未照合の指摘は 0 件です。

Table: 照合の結果

| 対象 | 件数 | 妥当 | 一部妥当 | 採用しない |
| --- | --- | --- | --- | --- |
| 前半の重要度「高」の全件 | 12 | 12 | 0 | 0 |
| 前半のそれ以外から無作為に選んだもの | 20 | 17 | 1 | 2 |
| 前半の動作に関わる最初の 5 件 | 5 | 5 | 0 | 0 |
| 前半の残り | 120 | 98 | 13 | 9 |
| 後半の全件 | 173 | 149 | 14 | 10 |
| 計 | 330 | 281 | 28 | 21 |

## コードやテストの動作に関わる指摘

前半の次の 13 件は、文章だけでなく、コードやテストの側を直す選択肢もあります。どれもコードを読んで事実を確かめました。

- `src00-04`: `Policy.DialContext` は、ポートが数値でない宛先では、接続先のアドレスの検査をせずに接続します。いまの呼び出し元 (`net_check`、`net_exchange`、`net_request_http`) はどれも数値のポートを渡すため、検査を素通りする経路は見つかっていません。
- `src00-09`: 宛先の規則の解析が、一部の制御文字 (垂直タブ、改ページ、NUL など) を拒否しません。コメントは、制御文字はエラーになると説明しています。
- `src00-11`: `TestAllowedProgramThroughLink` は、`git` がリンクでない環境では、リンクを経由する場合を確かめません。
- `tst01-01`: `docsync_test.go` の `toolPrefixes` に `data`、`sqlite`、`container` などがなく、これらで始まるツール名を文書の検査の対象にしていません。
- `doc01a-15`: Unix の `fs_copy` は、文書と違い、コピー先のファイルの権限に `umask` が効きます。新しく作るファイルと、`overwrite` で置き換えるファイルのどちらも同じです。コピー先に作るディレクトリにも `umask` が効きますが、文書はディレクトリの権限に触れていません。
- `doc01a-16`: `archive_read` は、展開の上限 (`max_decompressed_bytes`) が行の途中に来ると、途中までの行を 1 行として返し、`next_line_start` をその次の行にします。上限を上げて続きを読むと、その行の残りが抜けます。`23ec44d` の複製で、`aaaa`、`bbbbXXXX`、`cccc` の 3 行を上限 9 バイトで読み、続きから `XXXX` が抜けることを再現しました。
- `doc05-22`: アダプターを使えない remote-dns の通知は、最初の接続ではエージェントに届きません。`bridge` が、エージェントの接続を登録する前に接続先の水準を設定し、通知を受け取るためです。エージェントが設定した水準は接続先へ送りません。コードを読んで確かめ、実行はしていません。
- `src02-12`: `backscratcher call --json` は、内容が JSON の `null` のとき、エラーにせず引数なしとして扱います。
- `doc06-04`: `BACKSCRATCHER_DNS_TRACE` が空文字列のとき、アダプターは記録を有効にし、DNS サーバーは無効にします。`0` はどちらも有効にします。
- `mdx02-02`: Windows の `net_list_listeners` と `net_list_connections` は、プロセス名を `tasklist` から取り、失敗すると理由を示さずに `process` を省きます。ヘルプは、`tasklist` が拒否される接続での代替手段として `net_list_listeners` を勧めています。拒否される接続での実行はしていません。
- `mdx01-12`: `deploy.sh` は、glibc がない接続先では `--remote-dns` を使えないと表示しますが、`--remote-dns-listen` を使えば中継できます。
- `doc04-21`: `TestBridgeProfileStartsTargetWithOptions` は、プロファイルの `target` のオプションが無視されても合格します。
- `src02-07`: `EndReason` は `context.Canceled` をこの側での終了とし、`abortive` は切断とします。実害のある経路は見つかっていません。

後半では、次の 24 件が動作やテストの検査に関わります。とくに書いたもの以外は、コードを読んで確かめ、実行はしていません。

直し方に選択肢があり、質問で確認するもの:

- `src05-05`: Windows の `svc_control` の `restart` は、停止が `wait_sec` までに終わらないと、開始を指示せずに `in_progress: true` を返します。待ち時間は停止と開始で別に数えるため、最大で `wait_sec` の 2 倍になります。
- `src05-12`: `container_logs` は、エンジンの応答が 64 MiB を超えると先頭側を残すため、最新の行が抜けます。
- `src05-01`: `svc_list` は `state` の値を検査せず、知らない値では 0 件を返します。
- `doc01b-23`: 表示言語が英語でない Windows では、`net_get_config` の `dns_servers` と `search_domains` が理由なしに空になります。日本語の Windows 11 で実行し、`ipconfig /all` に DNS サーバーがあっても 0 件になることを確かめました。同じ環境で、Windows の API (`GetAdaptersAddresses`) からは DNS サーバーを取得できました。

直し方が 1 つに決まるもの:

- `src07-01`: `net_get_config` は、Linux の IPv4 の拒否経路に `!` を付けません。`/proc/net/route` の RTF_REJECT を `0x8` としていますが、カーネルの定義は IPv6 と同じ `0x200` です。
- `src04-14`: 既定の文字コードが UTF-8 の環境で、壊れた UTF-8 を含む行に `charset: "utf-8"` が付きます。文書のとおり、付けないようにします。
- `scr03-04`: 問い合わせが失敗すると、アダプターが記録を残しません。文書のとおり、失敗した問い合わせも記録します。
- `doc01b-09` の一部: `fs_diff` は、`max_bytes` が極端に小さいと、ハンクを 1 行も返さなくても `hunks` を 1 にします。
- `src01-08`: `bridge` がツールの一覧を取得してから記録するまでの間に `tools/list_changed` が届くと、古い一覧を最新として扱います。いまの接続先は起動時にだけツールを登録するため、実際には起きません。
- `tst02-10`、`tst03-05`、`tst03-08`、`scr01-12`: コメントが述べる条件をテストが確かめていません。テストを補います。

動作を変えず、説明を直すもの:

- `doc01b-05`: `search_grep` の続きの読み取りで `group_by_file` を変えてもエラーになりません。結果の位置に影響しないため、文書の例外に加えます。
- `src06-03`: `fs_copy` はディレクトリの更新日時を保持しません。文書は対象をファイルとしているため、ツールの説明を合わせます。
- `src07-03`: Linux の `net_list_connections` は、複数のプロセスが共有するソケットで、PID が最小のプロセスを返すとは限りません。
- `src08-04`: `cgroup_memory_limit_bytes` は `/sys/fs/cgroup` の最上位の上限で、プロセスの cgroup の上限とは限りません。
- `scr01-04`: `start.sh` は、`deploy.sh` より厳しく、グループが書き込めるディレクトリをすべて拒否します。
- `scr02-06`: VS Code のスキルの `cleanup.sh` が停止の対象とするターミナルのシェルは、`bash --init-file` の形で起動したものだけです。
- `scr02-07`、`scr02-08`: `require.test.sh` は `cleanup.sh` を実行しません。
- `scr03-11`、`tst02-09`、`tst03-10`: コメントが、実際の処理の順序やテストの対象と違います。

照合では、指摘にない関連の箇所も見つかりました。各指摘の「照合」に書いたものは、同じ修正に含めます。

## 反映の結果

採用した 309 件の反映の結果を、各指摘の「反映」に書きました。反映済みは 309 件、変更なしは 0 件です。変更なしの指摘には、その理由を書きました。

## 指摘の一覧

指摘 ID の前半は分担の名前です。英語版の行番号は、日本語版と同じ指摘がある場合に「英語版」として並べました。

### .agents/skills/backscratcher-cli/SKILL.md

- `mdx01-03` 古い記述、重要度 中、38 行
    - 問題: --detach で自分で起動する条件に「接続先が --confirm で起動されていないこと」を含めているが、現在は --detach でも backscratcher session approve で確認に対応できる。
    - 根拠: internal/session/cmd.go:53-55; internal/session/start.go:80-86; docs/ja/cli-without-mcp.md:383-385
    - 提案: --confirm 付きでも --detach で起動できる旨と、その場合は利用者が別端末で backscratcher session approve を実行する必要がある旨を記載する。
    - 照合: 妥当。切り離したセッションは確認が必要な呼び出しを保留し、利用者が別の端末で `backscratcher session approve` を実行して答えられます。38 行目だけでなく、60 行目の「a detached session refuses them」も誤りのため、57〜60 行目も合わせて直す必要があります。
    - 反映: 反映済み。--confirm 付きの接続先も --detach で起動できると書き直した。
- `mdx01-01` 誤り、重要度 高、60 行
    - 問題: --detach で起動したセッションは --confirm のツールを拒否すると書かれているが、実際のコードと仕様では --detach のセッションは確認要求を最大 5 分間保留し、backscratcher session approve で回答できる。拒否されるのは端末なしでフォアグラウンド起動したセッションだけである。
    - 根拠: internal/session/cmd.go:53-55; internal/session/start.go:80-86; internal/session/start.go:205; docs/ja/cli-without-mcp.md:383-385
    - 提案: --detach のセッションは backscratcher session approve で確認に回答できること、端末のないフォアグラウンド セッションだけが拒否することを記載する。
    - 照合: 妥当
    - 反映: 反映済み。切り離したセッションは session approve の答えを待つと書き直した。
- `mdx01-02` 誤り、重要度 高、159 行
    - 問題: "this tool needs the user's confirmation, but this session cannot ask" が出た場合に、切り離したセッションを止めてフォアグラウンドで起動し直すよう案内しているが、このエラーは端末なしのフォアグラウンド セッションでだけ発生し、切り離したセッションでは別の端末で backscratcher session approve を実行する仕様になっている。
    - 根拠: internal/session/start.go:205; docs/ja/cli-without-mcp.md:441-442
    - 提案: エラーの原因を端末なしのフォアグラウンド セッションとして説明し、フォアグラウンドを端末で起動するか、--detach なら backscratcher session approve で回答するよう案内を直す。
    - 照合: 妥当
    - 反映: 反映済み。確認の扱いを、端末のあるフォアグラウンド、切り離し、端末のないフォアグラウンドに分けて書いた。

### .agents/skills/backscratcher-code-server/scripts/lib/language-packs.mjs

- `scr01-01` 誤り、重要度 低、7 行
    - 問題: コメントでは "en" 以外のすべてのロケールに言語パックが必要としていますが、実装では "en-" で始まる地域タグ (例: en-us) も言語パックなしで許可しています。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/lib/language-packs.mjs:142
    - 提案: 「"en" および "en-" で始まるロケール以外」のように実装の条件に合わせて記述します。
    - 照合: 妥当。en と、en- で始まるロケールは、言語パックがなくても受け付けます。提案のとおりです。
    - 反映: 反映済み。en-* も言語パックなしで受け付けることを書いた。

### .agents/skills/backscratcher-code-server/scripts/linux/install.sh

- `scr01-02` 誤り、重要度 低、3 行
    - 問題: ヘッダーでは初回インストール時のみ既定設定と既定拡張機能を入れると書いていますが、実際には既定設定はファイルが存在しない場合に、既定拡張機能はマーカーに未記録の ID があれば再実行時にも適用されます。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/linux/install.sh:107-120
    - 提案: 既定設定は未配置のファイルのみ作成し、既定拡張機能はマーカーに未記録のものだけ導入する旨をヘッダーにも正確に書きます。
    - 照合: 妥当。既定の設定はファイルがなければ毎回置き、既定の拡張機能は記録にない ID を毎回入れるため、初回だけではありません。SKILL.md の 3、33、118 行も初回だけと書き、118 行は「マーカーのファイルがない間」に入れると誤って説明しているので、一緒に直す必要があります。
    - 反映: 反映済み。既定の設定と拡張機能を入れる条件をヘッダーに書いた。

### .agents/skills/backscratcher-code-server/scripts/linux/start.sh

- `scr01-03` 不明瞭、重要度 低、4 行
    - 問題: 行末がセミコロンで終わっており、次行が大文字 "It" で始まる独立した文になっているため編集時の区切りミスに見えます。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/linux/start.sh:4-5
    - 提案: 行末のセミコロンをピリオドに直します。
    - 照合: 妥当。4 行目がセミコロンで終わり、5 行目が大文字の It で始まります。4 行目の末尾をピリオドにすれば直ります。意味は読み取れるため、影響は小さいです。
    - 反映: 反映済み。行末をピリオドにした。
- `scr01-04` 誤り、重要度 中、61 行
    - 問題: backscratcher の deploy.sh と同じ規則と述べていますが、deploy.sh の sd() はユーザーのプライベート グループであればグループ書き込み可を許可するのに対し、start.sh の session_socket() はグループ書き込み可を一律で拒否しています。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/linux/start.sh:72-76; .agents/skills/backscratcher-connect/scripts/deploy.sh:104-110
    - 提案: 「deploy.sh と同じ規則」という記述を改め、グループ書き込み可をプライベート グループを含めてすべて拒否している現在の挙動を記します。
    - 照合: 妥当。deploy.sh の sd は、ユーザーのプライベート グループならグループの書き込みを許しますが、start.sh は一律に拒否するため、同じ規則ではありません。start.sh は自分でディレクトリを 700 で作るので、差が出るのは、グループが書き込めるディレクトリが先にある場合だけです。その場合は警告を出して既定のソケットのままにします。いまの厳しい規則を残し、コメントから same rule を外す案を勧めます。
    - 反映: 反映済み。deploy.sh と同じ規則という記述を削り、グループが書き込めるディレクトリは常に拒否すると書いた。

### .agents/skills/backscratcher-code-server/scripts/windows/common.ps1

- `scr01-05` 誤り、重要度 中、53 行
    - 問題: 全既定拡張機能の導入完了後にマーカーが作成され、存在する間は拡張機能処理をスキップする旨になっていますが、実際には導入した拡張機能 ID を 1 行ずつ書き込んでおり、存在有無ではなく記録済みの ID ごとにスキップします。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/windows/common.ps1:53; .agents/skills/backscratcher-code-server/scripts/windows/install.ps1:100-145
    - 提案: scripts/lib/common.sh の 32 行目と同様に、これまでに適用した既定拡張機能の ID を 1 行に 1 件ずつ記録し、未記録のものだけ導入する旨へ書き換えます。
    - 照合: 妥当。マーカーは拡張機能を 1 つ適用するたびに書き、ID を 1 行に 1 件記録します。マーカーがあっても、記録にない ID は入れます。提案のとおり common.sh の 31 行目と同じ内容にします (提案の 32 行目は変数の行で、コメントは 31 行目です)。SKILL.md の 118 行にも同じ誤りがあります。
    - 反映: 反映済み。記録ファイルの説明を common.sh と同じ内容にした。

### .agents/skills/backscratcher-code-server/scripts/windows/download.ps1

- `scr01-06` 参照切れ、重要度 中、81 行
    - 問題: backscratcher-code-server 内に存在しない fetch.sh (別スキル backscratcher-vscode-remote-ssh のスクリプト) を参照しており、リトライ引数が一致する旨が誤って残っています。なお、このスキルの resolve_extensions.py は --retry-delay 1、download.sh は --retry-delay 2 を付けており、Get-CurlText の引数 (--retry 3 --connect-timeout 20) とは一致しません。
    - 根拠: .agents/skills/backscratcher-vscode-remote-ssh/scripts/client/fetch.ps1:23; .agents/skills/backscratcher-vscode-remote-ssh/scripts/client/fetch.sh:64; .agents/skills/backscratcher-code-server/scripts/windows/download.ps1:86; .agents/skills/backscratcher-code-server/scripts/lib/resolve_extensions.py:71; .agents/skills/backscratcher-code-server/scripts/linux/download.sh:33
    - 提案: fetch.sh への参照を削除し、実際の curl 引数に合わせて記載するか、resolve_extensions.py と引数を揃える場合はその旨を記します。
    - 照合: 一部妥当。このスキルに fetch.sh がなく、参照先が分からない点は事実です。ただし、引数が一致しないという指摘は誤りで、別スキル backscratcher-vscode-remote-ssh の fetch.sh の 64 行目は同じ --retry 3 --connect-timeout 20 です。参照の文を削れば足ります。同じスキルの resolve_extensions.py は --retry-delay 1 も付けるので、一致するとは書けません。
    - 反映: 反映済み。fetch.sh を参照する文を削った。

### .agents/skills/backscratcher-code-server/scripts/windows/install.ps1

- `scr01-07` 誤り、重要度 低、2 行
    - 問題: ヘッダーでは初回インストール時のみ既定設定と既定拡張機能を入れると書いていますが、実際には既定設定はファイルが存在しない場合に、既定拡張機能はマーカーに未記録の ID があれば再実行時にも適用されます。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/windows/install.ps1:88-145
    - 提案: 既定設定は未配置のファイルのみ作成し、既定拡張機能はマーカーに未記録のものだけ導入する旨をヘッダーにも正確に書きます。
    - 照合: 妥当。Linux 版 (scr01-02) と同じです。設定はファイルがなければ毎回置き、拡張機能はマーカーにない ID を毎回入れます。SKILL.md の 3、33、118 行と一緒に直します。
    - 反映: 反映済み。Linux 版と同じヘッダーにした。

### .agents/skills/backscratcher-code-server/scripts/windows/start.ps1

- `scr01-08` 不明瞭、重要度 低、3 行
    - 問題: 行末がセミコロンで終わっており、次行が大文字 "It" で始まる独立した文になっているため編集時の区切りミスに見えます。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/windows/start.ps1:3-4
    - 提案: 行末のセミコロンをピリオドに直します。
    - 照合: 妥当。3 行目がセミコロンで終わり、4 行目が大文字の It で始まります。scr01-03 と同じく、末尾をピリオドにします。
    - 反映: 反映済み。行末をピリオドにした。

### .agents/skills/backscratcher-code-server/SKILL.md

- `mdx01-04` 古い記述、重要度 中、16 行
    - 問題: backscratcher-coding-agents の手順全体を "under validation" と説明しているが、docs/ja/coding-agents.md では Copilot CLI に加えて agy 1.5.26、Claude Code 2.1.332、Codex 0.174.0、Grok 1.0.106 も隔離コンテナーで配置・認証・推論まで検証済になっている。
    - 根拠: docs/ja/coding-agents.md:341; docs/ja/coding-agents.md:350-351
    - 提案: 「検証中」の記述を改め、検証済みの範囲は docs/en/coding-agents.md を参照する表現にする (インストーラーを同梱しない点は維持してよい)。
    - 照合: 妥当
    - 反映: 反映済み。検証中の記述を削り、文書の検証済みの範囲を参照する形にした。
- `mdx01-05` 誤り、重要度 中、118 行
    - 問題: install の動作として「マーカー ファイルがない間だけ既定拡張機能を導入する」と書かれているが、実装 (common.sh と install.ps1) および同じファイルの 174 行目付近の説明では、マーカー ファイルに導入済み ID を 1 行ずつ記録し、ファイルが存在していても未記録の既定拡張機能を導入する。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/lib/common.sh:82-112; .agents/skills/backscratcher-code-server/scripts/windows/install.ps1:127; docs/ja/code-server.md:190-192
    - 提案: 「マーカー ファイルにまだ記録されていない既定拡張機能を導入し、導入した ID を記録する」という表現に修正する。
    - 照合: 妥当。`install` は記録ファイルの有無ではなく、記録にない ID の拡張機能を毎回の実行で導入します。文頭の「On the first install」も実装と合わないため、設定ファイルは「配置先にない場合」、拡張機能は「記録にない場合」と条件を分けて書き直します。
    - 反映: 反映済み。設定と拡張機能の適用条件を分けて書き、3、29、33 行目も合わせた。
- `mdx01-06` 食い違い、重要度 低、121 行
    - 問題: install.sh が要求するコマンドの例示が tar、gzip、sha256sum、od、df のみになっており、install.sh の require_cmd や docs/ja/code-server.md に列挙されている uname、tr、tail、cut が抜けている。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/linux/install.sh:46; docs/ja/code-server.md:45
    - 提案: install.sh と docs/ja/code-server.md に合わせて uname、tr、tail、cut を加える。
    - 照合: 採用しない。該当箇所は「such as」で始まるエラーの例示で、必要なコマンドの一覧ではありません。どのコマンドの不足でも利用者へ伝えるという指示は、このままで正しく伝わります。
- `mdx01-07` 不明瞭、重要度 低、167 行
    - 問題: --purge (-Purge) で削除される対象の説明に、共有データ ディレクトリ内の coder-logs と heartbeat が含まれていない。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/linux/uninstall.sh:29; .agents/skills/backscratcher-code-server/scripts/windows/uninstall.ps1:26; docs/ja/code-server.md:250
    - 提案: code-server が既定パスに出力する coder-logs と heartbeat も削除される旨を追記する。
    - 照合: 妥当。`--purge` は code-server の共有データ ディレクトリ (Linux では `${XDG_DATA_HOME:-~/.local/share}/code-server`) の `coder-logs` と `heartbeat` も削除しますが、SKILL.md の削除対象の列挙にありません。提案どおり追記します (両 OS に共通)。
    - 反映: 反映済み。--purge の削除対象に coder-logs と heartbeat を加えた (36 行目の表も)。

### .agents/skills/backscratcher-code-server/tests/extensions.test.sh

- `scr01-09` 古い記述、重要度 低、78 行
    - 問題: 「(the format of earlier versions)」と過去の形式に言及する履歴的な表現が残っています。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/windows/install.ps1:103
    - 提案: 過去の形式への言及を外し、install.ps1 と同様に `# An empty marker records nothing.` と現在の仕様のみを記します。
    - 照合: 一部妥当。過去の形式に触れている点は事実ですが、履歴を書かないという AGENTS.md の規則の対象は文書と SKILL.md で、コードのコメントは対象に挙がっていません。一方、いまの apply_default_extensions も touch で空のマーカーを作るため、空のマーカーを過去の形式だけのものとする説明は不十分です。括弧を削る提案で問題ありません。
    - 反映: 反映済み。過去の形式への言及を削った。

### .agents/skills/backscratcher-coding-agents/SKILL.md

- `mdx01-08` 古い記述、重要度 高、8 行
    - 問題: 接続先で検証済みのは Copilot CLI だけで、他の CLI はローカルのバージョン確認のみと書かれているが、docs/ja/coding-agents.md では agy 1.5.26、Claude Code 2.1.332、Codex 0.174.0、Grok 1.0.106 も隔離された Oracle Linux 9.8 コンテナー上で配布元照合・配置・認証・推論が検証済になっている。
    - 根拠: docs/ja/coding-agents.md:341; docs/ja/coding-agents.md:350-351
    - 提案: 最新状況に合わせて更新し、検証済み・未検証の段階は docs/en/coding-agents.md (正本 docs/ja/coding-agents.md) の Verified scope を参照する表現にする。
    - 照合: 妥当
    - 反映: 反映済み。検証済みの CLI を列挙せず、文書の検証済みの範囲を参照する形にした。
- `mdx01-09` 不明瞭、重要度 中、34 行
    - 問題: proxy_rules_update の呼び出し時に rules_revision をそのまま送るようにも読めるが、proxy_status の出力フィールド名は rules_revision で、proxy_rules_update の入力パラメーター名は expected_revision である。
    - 根拠: internal/clientproxy/rules.go:12; internal/clientproxy/rules.go:24; internal/bridge/proxy.go:22
    - 提案: proxy_status の rules_revision を expected_revision 引数として渡すことを明記する。
    - 照合: 採用しない。送る値は `proxy_status` で得た `rules_revision` であり、記述は事実です。引数名 `expected_revision` は、ツールの説明と入力スキーマ (「rules_revision from proxy_status」) に示されるため、読者は誤りません。
- `mdx01-10` 規則違反、重要度 中、83 行
    - 問題: 作業履歴を直接 docs/prompts/past/ に置くよう指示しているが、AGENTS.md では進行中のタスクの履歴は docs/prompts/current/yymmdd-&lt;topic>-&lt;kind>.md に記録し、バックログがすべて解決または引き継がれた後に docs/prompts/past/ へ移す規定になっている。
    - 根拠: AGENTS.md:68-69
    - 提案: 履歴の記録先を docs/prompts/current/ に修正し、完了後に docs/prompts/past/ へ移す旨に合わせる。
    - 照合: 妥当。AGENTS.md は、作業の履歴を `docs/prompts/current/` に記録し、バックログの全項目の解決か引き継ぎの後に `past/` へ移すと定めています。提案どおり直します。
    - 反映: 反映済み。履歴の記録先を docs/prompts/current/ に直し、past/ へ移す条件を書いた。

### .agents/skills/backscratcher-connect/scripts/target.sh

- `scr01-10` 誤り、重要度 低、2 行
    - 問題: lib/posix.sh を先に読み込む必要があると記載されていますが、target.sh は lib/posix.sh が定義する関数をいずれも呼び出していません (利用するのは ps.sh の ps_encode と $dir のみ)。
    - 根拠: .agents/skills/backscratcher-connect/scripts/target.sh:1-158; .agents/skills/backscratcher-connect/scripts/lib/posix.sh:9-114
    - 提案: `Needs ps.sh to be sourced first, and $dir (the directory of the scripts).` のように実際の依存関係へ修正します。
    - 照合: 妥当。target.sh と ps.sh は、lib/posix.sh の関数を 1 つも呼びません。必要なのは ps.sh の ps_encode と $dir (detect.sh と remote.sh の場所) です。提案のとおりです。
    - 反映: 反映済み。lib/posix.sh が必要という記述を削った。

### .agents/skills/backscratcher-connect/SKILL.md

- `mdx01-11` 誤り、重要度 低、37 行
    - 問題: Linux での deploy.sh は常に 3 接続 (prepare、transfer、verify) と読めるが、実装では転送不要なら transfer を省いて 2 接続になり、head -c がない場合や失敗時の片付けでは接続数が増える。
    - 根拠: .agents/skills/backscratcher-connect/scripts/deploy.sh:8-13; .agents/skills/backscratcher-connect/scripts/deploy.sh:250-255
    - 提案: 更新がある通常の成功時は 3 接続 (更新不要なら 2 接続、head -c 不在や失敗時は増加あり) と条件を補う。
    - 照合: 妥当。転送が要らないときは transfer を省くため 2 接続になり、`head -c` がない場合や失敗時は増えます。「転送があるときは 3 接続、最新なら 2 接続」と条件を添えれば足り、例外の詳細は `deploy.sh` の冒頭のコメントにあります。
    - 反映: 反映済み。転送がなければ 2 接続、head -c がない場合や失敗時は増えることを加えた。
- `mdx01-12` 食い違い、重要度 中、199 行
    - 問題: この行は glibc がなくても --remote-dns-listen でリモート DNS が利用できると説明しているが、deploy.sh 自身が同じ状況で "dns adapter unavailable: the target has no glibc ($loader); --remote-dns is not supported there" と出力しており、メッセージと矛盾する。
    - 根拠: .agents/skills/backscratcher-connect/scripts/deploy.sh:236
    - 提案: deploy.sh のメッセージ側を「アダプターは利用できない」旨に合わせるか、SKILL.md にそのメッセージはアダプター単体の制約を指すという注記を添える。
    - 照合: 一部妥当。矛盾は事実ですが、誤っているのは SKILL.md ではなく `deploy.sh` のメッセージです。glibc がない接続先でも `--remote-dns` は `--remote-dns-listen` の DNS サーバーで中継でき、検証済みのため、メッセージの「--remote-dns is not supported there」を「アダプターは使えないが `--remote-dns-listen` で中継できる」旨に直すのが適切です。
    - 反映: 反映済み (動作の変更に含む)。deploy.sh のメッセージは新しいコミットで直っており、SKILL.md の説明と一致する。
- `mdx01-13` 食い違い、重要度 中、297 行
    - 問題: コンテナーに必要なユーティリティ一覧に cut、sed、df、tail、tr (およびスクリプトが使う grep、awk、head) が記載されておらず、docs/ja/container.md の一覧 (cut、sed、df、tail、tr を含む) と一致しない。
    - 根拠: docs/ja/container.md:24; .agents/skills/backscratcher-connect/scripts/deploy.sh:105-111; .agents/skills/backscratcher-connect/scripts/deploy.sh:158-200
    - 提案: docs/ja/container.md と実装に合わせて cut、sed、df、tail、tr (および必要に応じた grep、awk、head) を一覧に追加する。
    - 照合: 妥当。`cut`、`sed`、`df`、`tail`、`tr` が SKILL.md の一覧にありません。接続先では `head`、`rmdir`、`basename` も使うため加えますが、`grep` と `awk` は接続元で動く処理だけが使うため、コンテナーの一覧には不要です。
    - 反映: 反映済み。rmdir、basename、cut、sed、df、head、tail、tr を加えた。

### .agents/skills/backscratcher-connect/tests/deploy-targets.test.sh

- `scr01-11` 誤り、重要度 低、17 行
    - 問題: スタブのログ形式を "ROUTE|COMMAND" と説明していますが、実際は `=== ROUTE` の改行後にコマンド本体を出力しています。
    - 根拠: .agents/skills/backscratcher-connect/tests/deploy-targets.test.sh:28
    - 提案: 実際の出力形式 (`=== ROUTE` 行に続けてコマンド本体) に合わせてコメントを修正します。
    - 照合: 妥当。スタブは、=== ROUTE の行に続けてコマンドの本文を別の行に書きます。ROUTE|COMMAND の形式ではありません。
    - 反映: 反映済み。ログの形式を実際の出力に合わせた。
- `scr01-12` 誤り、重要度 低、97 行
    - 問題: 「.new ファイルが残らないこと」も検証する旨が書かれていますが、スタブは書き込み前に終了し、テスト内でも .new ファイルの不存在を確認していません。
    - 根拠: .agents/skills/backscratcher-connect/tests/deploy-targets.test.sh:96-105
    - 提案: コメントから未検証の `.new file` に関する記述を削除するか、実際に確認する検証処理を追加します。
    - 照合: 妥当。スタブは writing を出す前に失敗するため .new は作られず、deploy.sh も削除のコマンドを送りません。テストは 2 番目の場所への切り替えと失敗の通知だけを確かめ、.new が残らないことは確かめていません。書き込みの途中で失敗するスタブを加え、.new を削除するコマンドがログにあることを確かめると、コメントのとおりのテストになります。
    - 反映: 反映済み (動作の変更に含む)。新しいコミットがコメントを直し、.new の削除を確かめるテストを加えている。

### .agents/skills/backscratcher-connect/tests/kubectl.test.sh

- `scr01-13` 古い記述、重要度 低、88 行
    - 問題: 終了メッセージに過去タスクの設計記録 (docs/prompts/past/261208-backlog-iteration4-design.md の 2.7 節) を指す「design 2.7 stop condition」が残っており、現行ファイルだけでは意図が追えません。
    - 根拠: docs/prompts/past/261208-backlog-iteration4-design.md:255; docs/prompts/past/261208-backlog-iteration4-design.md:858
    - 提案: 設計書の節番号への言及を外し、エラー原因がそのまま分かる文言にします。
    - 照合: 妥当。design 2.7 は過去の記録 261208-backlog-iteration4-design.md の節番号で、いまの文書とスクリプトからは分かりません。括弧を削れば、前半の文だけで失敗の内容が伝わります。kind の標準エラーは fail が出力します。
    - 反映: 反映済み。失敗の文から設計書の節番号を削った。

### .agents/skills/backscratcher-connect/tests/probe.test.sh

- `scr02-01` 誤り、重要度 低、117 行
    - 問題: コメントでは値にかかわらず終了コード 2 で拒否されると書いていますが、実際の probe.sh は空文字列の BACKSCRATCHER_PROBE_QUOTE を無視し、空でない値だけを拒否します。
    - 根拠: .agents/skills/backscratcher-connect/scripts/probe.sh:25, .agents/skills/backscratcher-connect/tests/probe.test.sh:129
    - 提案: 空でない値だけが終了コード 2 で拒否されることが分かるよう、コメントに「when non-empty」などの条件を書き加えてください。
    - 照合: 妥当。probe.sh は空でない値だけを終了コード 2 で拒否し、同じテストの 129 行目も空文字列が無視されることを確かめています。提案のとおり「空でない値なら何でも」という条件に直します。
    - 反映: 反映済み。空でない値だけを拒否すると書き直した。

### .agents/skills/backscratcher-connect/tests/remote-dns-musl.test.sh

- `scr02-02` 不明瞭、重要度 低、76 行
    - 問題: コメントでは CI 環境では必ず /etc/hosts に項目を追加し、それ以外ではホスト自身の名前を使うように読めますが、実際には CI でも /etc/hosts に書き込めず sudo -n も使えない場合はホスト自身の名前にフォールバックします。
    - 根拠: .agents/skills/backscratcher-connect/tests/remote-dns-musl.test.sh:81-89
    - 提案: CI でも /etc/hosts を変更できない場合はホスト自身の名前を使うことをコメントに追記してください。
    - 照合: 採用しない。コメントは CI の条件を「disposable runners with passwordless sudo」と書き、それ以外 (elsewhere) はホスト自身の名前を使うと説明しています。sudo -n を使えない CI は elsewhere に当たるため、else への分岐と矛盾しません。

### .agents/skills/backscratcher-connect/tests/remote.test.sh

- `scr02-03` 古い記述、重要度 低、10 行
    - 問題: 「the old quoting」と過去の実装を引き合いに出した経緯的な表現が残っています。
    - 根拠: .agents/skills/backscratcher-connect/tests/remote.test.sh:10
    - 提案: 「so that any unintended command execution stays there」のように、現在の目的だけを説明する文に書き換えてください。
    - 照合: 妥当。「the old quoting」が指す実装は現在のコードになく、読み手には何を指すか分かりません。引用の誤りでホップ名の一部がコマンドとして実行されても、作成物が一時ディレクトリに留まる、という目的だけを書きます。
    - 反映: 反映済み。過去の実装への言及を削り、目的だけを書いた。

### .agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh

- `scr02-04` 誤り、重要度 中、3 行
    - 問題: 冒頭コメントは probe.sh も --persistent 付きで実行すると書いていますが、実際に --persistent 付きで実行されるのは deploy.sh、status.sh、uninstall.sh であり、probe.sh には --persistent オプションもありません。
    - 根拠: .agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh:379-397, .agents/skills/backscratcher-connect/scripts/probe.sh:20
    - 提案: 「deploy.sh, status.sh and uninstall.sh also with --persistent」のように実装どおりに修正してください。
    - 照合: 妥当。--persistent を付けて実行するのは deploy.sh、status.sh、uninstall.sh で、probe.sh は付けずに実行しています。提案のとおりに直し、uninstall.sh は --persistent でだけ実行することが分かるようにします。
    - 反映: 反映済み。--persistent を付けて実行するスクリプトを実装に合わせた。

### .agents/skills/backscratcher-connect/tests/ssh-windows-space.test.sh

- `scr02-05` 不明瞭、重要度 低、264 行
    - 問題: シグネチャに [--persistent] を示していますが、説明は「with the default locations」とだけ書いてあり、--persistent 指定時は永続化先の候補のみを使うことが書かれていません。
    - 根拠: .agents/skills/backscratcher-connect/tests/ssh-windows-space.test.sh:289-290
    - 提案: --persistent 指定時は永続化先の既定場所のみを使うことをコメントに追記してください。
    - 照合: 一部妥当。呼び出し側は「(default locations)」と「(--persistent)」を対比しているため、両方を「with the default locations」とまとめた説明は不正確です。ただし「配置先のパスを指定しない」という意味では誤りではなく、影響は小さいです。直すなら「配置先を指定せずに実行し、--persistent を指定すると永続化先だけを使う」とします。
    - 反映: 反映済み。--persistent では永続化先だけを使うことと、probe.sh は配置先のパスを使うことを書いた。

### .agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/common.sh

- `scr02-06` 不明瞭、重要度 中、35 行
    - 問題: コメントでは起動されたターミナルのシェル全般を対象とするように書いていますが、実際の BSVR_PROC_PATTERN は bash --init-file $hsvr_home_re/ にしか一致せず、zsh など他のシェルは一致しません。
    - 根拠: .agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/common.sh:40
    - 提案: 対象となるターミナルのシェルが bash --init-file で起動されたものに限られることをコメントに明記してください。
    - 照合: 妥当。BSVR_PROC_PATTERN が一致するターミナルのシェルは bash --init-file ~/.vscode-server/... だけで、ほかの形で起動したシェルは cleanup.sh の停止対象にも残数にも入りません。コメントに加えて、SKILL.md 161 行目の「terminal shells started from it」も同じ限定が必要です。コメントから期待される動作は全シェルの検出なので、限定を明記するか検出を広げるかを選ぶ余地があります。
    - 反映: 反映済み。対象のシェルが bash --init-file の形だけであることを、コメント、SKILL.md、vscode-remote-ssh.md (日英) に書いた。

### .agents/skills/backscratcher-vscode-remote-ssh/tests/require.test.sh

- `scr02-07` 誤り、重要度 中、4 行
    - 問題: 冒頭コメントでは cleanup.sh と place.sh が pgrep、pkill、ps を要求しないことを確認すると書いていますが、実際には status.sh と place.sh しか実行しておらず cleanup.sh はテストされていません。
    - 根拠: .agents/skills/backscratcher-vscode-remote-ssh/tests/require.test.sh:23-39
    - 提案: cleanup.sh もテストに追加するか、コメントから cleanup.sh を外して実装と一致させてください。
    - 照合: 妥当。テストが実行するのは status.sh と place.sh だけで、cleanup.sh は実行しません。docs/ja/development.md 1042 行目は place.sh だけを挙げていて実装と一致するため、コメントから cleanup.sh を外せば足ります。なお place.sh も引数なしの使い方エラーで止まるため、確かめているのは起動直後の部分だけです。
    - 反映: 反映済み。コメントから cleanup.sh を外した。
- `scr02-08` 誤り、重要度 中、30 行
    - 問題: 直後のコードは place.sh だけを実行しており、cleanup.sh は実行していません。
    - 根拠: .agents/skills/backscratcher-vscode-remote-ssh/tests/require.test.sh:32-38
    - 提案: cleanup.sh の確認を追加するか、コメントを place.sh のみの記述に直してください。
    - 照合: 妥当。scr02-07 と同じ原因で、直後のコードは place.sh だけを実行します。cleanup.sh には引数の検査がなく、実行すると停止と削除の処理まで進むため、「they then stop at their own checks」も cleanup.sh には当てはまりません。テストに加える場合は TMPDIR の隔離と、find などのコマンドの追加が必要です。
    - 反映: 反映済み。コメントを place.sh だけの記述にした。

### .agents/skills/backscratcher-vscode-remote-ssh/tests/scripts.test.sh

- `scr02-09` 誤り、重要度 低、4 行
    - 問題: 必要コマンドの一覧に pgrep は挙げられていますが、実際に呼び出している pkill が抜けています。
    - 根拠: .agents/skills/backscratcher-vscode-remote-ssh/tests/scripts.test.sh:108, 120, 229, 230
    - 提案: 必要コマンドの一覧に pkill を追加してください。
    - 照合: 妥当。テストは pkill を 108、120、229、230 行目で直接呼びますが、必要なコマンドの一覧にありません。テストが実行する status.sh は ps も必要とするため、pkill と ps の両方を加えます (どちらも pgrep と同じ procps に含まれます)。
    - 反映: 反映済み。必要なコマンドに pkill と ps を加えた。

### .github/workflows/ci.yml

- `scr02-10` 誤り、重要度 中、314 行
    - 問題: skills ジョブは ubuntu-latest (amd64) と ubuntu-24.04-arm (arm64) のマトリクスですが、コメントは「The Linux amd64 build」と書いています。arm64 ランナーでは make build が arm64 バイナリを生成します。
    - 根拠: .github/workflows/ci.yml:241, 319
    - 提案: 「The native Linux build (amd64 or arm64)」のように、実行アーキテクチャに応じたビルドであることが分かる表現に直してください。
    - 照合: 妥当。この手順には if の条件がなく、amd64 と arm64 の両方のランナーで動き、make build は実行中のアーキテクチャー向けに生成します。提案のとおり、ランナーのアーキテクチャー向けの Linux ビルドと書きます。
    - 反映: 反映済み。ランナーのアーキテクチャー (amd64 または arm64) 向けの Linux ビルドと直した。
- `scr02-11` 食い違い、重要度 低、350 行
    - 問題: 同じ ci.yml の英語コメント内で、262、274、371 行目は docs/en/development.md を参照しているのに対し、350 行目 (および 49、315、325、333 行目) は docs/ja/ を参照しており、参照先の言語が混在しています。
    - 根拠: .github/workflows/ci.yml:49, 262, 274, 315, 325, 333, 371
    - 提案: ci.yml 内の文書参照を docs/en/ または正本の docs/ja/ のどちらかに統一してください。
    - 照合: 採用しない。参照先の言語が混在しているのは事実ですが、docs/ja と docs/en は同じ内容を保つ規則で、どちらの参照先も存在します。コメントの参照先を一方に揃える規則は AGENTS.md になく、読み手を誤らせないため表記の好みの範囲です。

### AGENTS.md

- `mdx01-14` 食い違い、重要度 中、17 行
    - 問題: 17 行目では履歴の置き場所を docs/prompts/past/ とだけ書いているが、68〜69 行目では進行中のタスクの履歴を docs/prompts/current/ に記録し、バックログ完了後に docs/prompts/past/ へ移すと規定しており、同一文書内で不整合がある。
    - 根拠: AGENTS.md:68-69
    - 提案: 17 行目を「History belongs in docs/prompts/ (see Updating below).」のように current/ と past/ の両方を踏まえた表現に改める。
    - 照合: 妥当。17 行目は履歴の置き場所を `past/` だけとしていますが、68〜71 行目は進行中の記録を `current/` に置くと定めています。提案どおり `docs/prompts/` 全体を指す表現に直します。
    - 反映: 反映済み。履歴の置き場所を docs/prompts/ とし、Updating へリンクした。同じ記述のある development.md (日英) も直した。

### cmd/backscratcher/docsync_test.go

- `tst01-01` 誤り、重要度 中、30 行
    - 問題: toolPrefixes を全ツール名の先頭語としているが、data_query、sqlite_query、container_list、container_logs、sched_list、batch_call、dns_status の接頭辞 (data、sqlite、container、sched、batch、dns) が欠落しているため、TestDocumentsUseReferenceNames (280 行目のコメントも全ツール検証と記述) はこれらのツール名を検査しない。
    - 根拠: cmd/backscratcher/docsync_test.go:32, cmd/backscratcher/docsync_test.go:281, cmd/backscratcher/docsync_test.go:292, internal/tools/help/overview.md:29, internal/tools/help/overview.md:30, internal/tools/help/overview.md:52, internal/tools/help/overview.md:53, internal/tools/help/overview.md:54, internal/tools/help/overview.md:60
    - 提案: toolPrefixes に不足している接頭辞を追加してコメントと一致させるか、除外する意図があるなら理由と除外対象をコメントに明記する。
    - 照合: 妥当
    - 反映: 反映済み (動作の変更に含む)。不足していた接頭辞はコミット済みで、ツールの一覧と一致する。

### cmd/backscratcher/main.go

- `src01-01` 不明瞭、重要度 低、72 行
    - 問題: "This comes first" は main() 全体の先頭を意味するように読めるが、実際には proc.ServeGroupWatch・remotedns.ServeWatch・askpass.Serve・sessionenv.Serve の後（5 番目）に呼ばれており、sshpass.WrapperTool より前であることを意図している。
    - 根拠: cmd/backscratcher/main.go:54,59,63,67,73,78
    - 提案: "This runs before WrapperTool: SSH_ASKPASS may name a wrapper link (ssh)." のように順序関係の対象を明示する。
    - 照合: 一部妥当。sshpass.Serve は main の 5 番目の判定なので、This comes first は文字どおりには正しくありません。ただし、続く理由 (SSH_ASKPASS がラッパーのリンクを指すことがある) から、直後の WrapperTool より先という意図は読み取れます。提案の文で順序の相手を明示すれば十分です。
    - 反映: 反映済み。WrapperTool より先に実行する、と明示した。

### cmd/backscratcher/register_test.go

- `tst01-02` 誤り、重要度 中、74 行
    - 問題: docs/ja/coding-agents.md の例が register の出力形式と一致すると書かれているが、docs/ja/coding-agents.md には claude や vscode の登録例が存在せず、39 行目で docs/ja/client.md の register の節を参照しているのみである。
    - 根拠: docs/ja/coding-agents.md:39, .agents/skills/backscratcher-connect/SKILL.md:245, .agents/skills/backscratcher-connect/SKILL.md:258
    - 提案: コメントから docs/ja/coding-agents.md を外し、実際に登録例を載せている backscratcher-connect スキルのみ (または正しい文書) を指すよう修正する。
    - 照合: 妥当
    - 反映: 反映済み。コメントから docs/ja/coding-agents.md を外した。

### docs/ja/cli-without-mcp.md

- `doc07-01` 不明瞭、重要度 低、166 行、英語版 162 行 (`doc07-02`)
    - 問題: 常に 1 行の JSON を出力するように読めるが、構造化された結果を持たないテキストのみのツール (本文で例示している help_get など) は JSON にせずテキスト本文をそのまま出力する。
    - 根拠: internal/cli/cli.go:414-423; internal/tools/help.go:35-40
    - 提案: 構造化された結果は 1 行の JSON で出力し、テキストのみの結果はそのまま出力する旨を明記する。
    - 照合: 妥当。printResult は、構造化された結果があれば JSON を出力し、なければテキストをそのまま出力する。help_get はテキストだけを返す。テキストだけの結果があることは 178 行目と 311 行目から分かるが、1 つのセッションで --field を使わない場合の出力は書かれていないため、提案のとおり補うとよい。
    - 反映: 反映済み。構造化された結果は 1 行の JSON、テキストだけの結果はそのまま出力すると書きました。
- `doc07-03` 不明瞭、重要度 低、293 行、英語版 290 行 (`doc07-04`)
    - 問題: --session "" を 1 回だけ指定した場合は空の名前エラー (終了コード 2) にならず BACKSCRATCHER_SESSION または default が使われるが、単発指定でも終了コード 2 になるように読める。
    - 根拠: internal/cli/cli.go:133-140; internal/cli/multi.go:48-59; internal/session/session.go:68-76
    - 提案: --session を 2 回以上指定した場合に、同じ名前の繰り返しや空の名前が使い方の誤り (終了コード 2) になる旨を明記する。
    - 照合: 一部妥当。--session "" を 1 回だけ指定した場合は、空の名前のエラーにならず BACKSCRATCHER_SESSION または default が使われる点は事実である。ただし、該当の文は「複数のセッションでの呼び出し」の節にあり、複数回の指定の説明として読めるため、誤りではなく条件の補足にとどまる。「複数回指定した場合」と添えれば足りる。
    - 反映: 反映済み。複数回指定した場合の条件であることを加えました。

### docs/ja/client-proxy.md

- `doc08-01` 食い違い、重要度 低、75 行、英語版 75 行 (`doc08-05`)
    - 問題: net_request_http で直接接続になる条件として unix_socket のみ挙げており、同様にプロキシを使わない connect_to が書かれていない。
    - 根拠: internal/tools/net_http.go:344-354, internal/tools/net_http.go:407-409, docs/ja/reference.md:290
    - 提案: unix_socket と connect_to の指定時は直接接続する旨を追記し、docs/ja/reference.md の記述と揃える。
    - 照合: 妥当
    - 反映: 反映済み。直接接続になる条件に connect_to を加えました。
- `doc08-02` 誤り、重要度 低、124 行、英語版 124 行 (`doc08-06`)
    - 問題: max_events を 1〜100 としているが、実装では 0 もエラーにならず既定値の 20 として扱われる。
    - 根拠: internal/channel/history.go:40-47
    - 提案: 0 は省略と同じく既定値の 20 として扱われる旨を補足する (負の値と 101 以上がエラー)。
    - 照合: 一部妥当。`max_events` の 0 がエラーにならず 20 として扱われるのは事実ですが、1〜100 は指定する値の範囲として正しく、読者が誤る可能性は低い記述です。補足する場合は、同じ記述がある port-forward.md:166 と remote-dns.md:386 もそろえます。
    - 反映: 反映済み。max_events の 0 は省略と同じであることを、client-proxy.md と port-forward.md に加えました。
- `doc08-03` 食い違い、重要度 低、155 行
    - 問題: 認証失敗も「拒否」に含めて書いているが、実装では上限到達は denied、認証失敗は failed として記録し、英語版とも表現が食い違っている。
    - 根拠: internal/clientproxy/gateway.go:195-199, docs/en/client-proxy.md:155
    - 提案: 「上限到達による拒否や認証失敗にも付きます。」のように、拒否 (denied) と失敗 (failed) を区別して書く。
    - 照合: 妥当。上限到達は `denied`、認証失敗は `failed` として記録され、同じ文書の 153 行目も失敗と拒否を区別しています。英語版は区別しているため、提案どおり日本語版だけを直せば足ります。
    - 反映: 反映済み。日本語版で、上限到達による拒否と認証失敗を区別しました。
- `doc08-04` 不明瞭、重要度 低、259 行
    - 問題: 単位の MiB に不要な角括弧が入り 1[MiB] になっている。英語版や他の参照箇所は 1 MiB と表記している。
    - 根拠: docs/en/client-proxy.md:259, docs/ja/reference.md:582, .agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh:528
    - 提案: 1[MiB] を 1 MiB に直す。
    - 照合: 採用しない。`1[MiB]` は誤記ではなく、docs/ja で使われている単位の表記の 1 つです (port-forward.md:236、session-env.md:200 など)。`1 MiB` の表記も混在していますが、意味は変わらず、この 1 か所だけを直しても統一されません。

### docs/ja/client.md

- `doc04-01` 食い違い、重要度 中、21 行、英語版 21 行 (`doc04-02`)
    - 問題: bridge が追加するツールをファイル転送ツールだけと書いており、ポート転送、HTTP プロキシ、remote-dns (dns_status) のツールが抜けている。英訳とも一致していない。
    - 根拠: docs/en/client.md:21; internal/bridge/bridge.go:593; internal/bridge/bridge.go:596; internal/bridge/bridge.go:599
    - 提案: ファイル転送に加えて、オプションに応じてポート転送、クライアント経由 HTTP プロキシ、remote-dns (dns_status) のツールも追加することを正本に書き、英訳にも同じ内容を反映する。
    - 照合: 妥当。bridge はファイル転送のほかに、プロキシ (proxy_status など)、remote-dns (dns_status)、ポート転送のツールを、有効にした場合だけ登録する。日本語版はファイル転送だけ、英訳はファイル転送、ポート転送、HTTP プロキシを挙げ、dns_status がない。提案は正しいが、ファイル転送のツールも --no-transfer では追加しないため、どれもオプションに応じて決まる書き方が正確である。
    - 反映: 反映済み。bridge がオプションに応じて追加するツールを 4 種類とも挙げました。
- `doc04-03` 誤り、重要度 高、75 行、英語版 75 行 (`doc04-04`)
    - 問題: --forward-local-allow-host と --forward-remote-allow-host を 1 行にまとめて「forward_open と SOCKS5 で許可する宛先」と説明しているため、--forward-remote-allow-host も SOCKS5 に適用されるように読める。実際には --forward-remote-allow-host はリモート転送の宛先だけに適用される。
    - 根拠: internal/forward/bridge.go:69; internal/forward/bridge.go:532; internal/forward/bridge.go:534; docs/ja/port-forward.md:66; docs/ja/port-forward.md:67
    - 提案: 2 つのオプションを行に分けるか説明を書き分け、--forward-local-allow-host はローカル転送と SOCKS5、--forward-remote-allow-host はリモート転送の許可規則であることを明記する。
    - 照合: 妥当
    - 反映: 反映済み。許可のオプションを 2 行に分け、ローカル転送と SOCKS5、リモート転送を書き分けました。
- `doc04-05` 誤り、重要度 高、76 行、英語版 76 行 (`doc04-06`)
    - 問題: --forward-local-deny-host と --forward-remote-deny-host を 1 行にまとめて「forward_open と SOCKS5 で拒否する宛先」と説明しているため、--forward-remote-deny-host も SOCKS5 に適用されるように読める。実際には --forward-remote-deny-host はリモート転送の宛先だけに適用される。
    - 根拠: internal/forward/bridge.go:71; internal/forward/bridge.go:532; internal/forward/bridge.go:534; docs/ja/port-forward.md:70
    - 提案: 2 つのオプションを行に分けるか説明を書き分け、--forward-local-deny-host はローカル転送と SOCKS5、--forward-remote-deny-host はリモート転送の拒否規則であることを明記する。
    - 照合: 妥当
    - 反映: 反映済み。拒否のオプションを 2 行に分け、ローカル側の CIDR の規則が常設のローカル転送にも適用されることも書きました。
- `doc04-07` 誤り、重要度 中、93 行、英語版 93 行 (`doc04-08`)
    - 問題: 初期化応答の instructions にファイル転送ツールの案内だけを追記すると書いているが、bridgeInstructions は有効な機能に応じてクライアント経由プロキシ、ポート転送、remote-dns、ファイル転送の各案内を追記する。英訳とも一致していない。
    - 根拠: internal/bridge/bridge.go:804; docs/en/client.md:93
    - 提案: 「接続先の案内文に、有効な bridge のツール (ファイル転送、プロキシ、ポート転送、remote-dns) の案内を追記して返します。」のように正本を修正する。
    - 照合: 妥当。bridgeInstructions は、プロキシ、ポート転送、remote-dns、ファイル転送の案内を、それぞれ有効な場合だけ追記する。日本語版はファイル転送だけを書いており、--no-transfer では追記もしない。提案は正しく、英訳は「bridge のツールの案内」とまとめて書いているため、誤りではない。
    - 反映: 反映済み。instructions に追記する案内を、有効な bridge のツールの案内に直しました。
- `doc04-09` 誤り、重要度 中、154 行、英語版 154 行 (`doc04-10`)
    - 問題: 「Linux では実行権限を要求の mode で渡します」と書いているが、実装は Windows 以外の全 OS (macOS を含む) でファイルの許可ビット全体 (f.mode.Perm() を 4 桁の 8 進数で整形) を要求の mode に載せ、接続先が Windows 以外で os.Chmod を適用する。
    - 根拠: internal/bridge/transfer_push.go:384; internal/bridge/transfer_push.go:385; internal/transfer/target.go:632; internal/transfer/target.go:637
    - 提案: 「Windows 以外ではファイルの権限ビットを要求の `mode` で渡します (Windows では渡しません)。」に直す。
    - 照合: 妥当。接続元が Windows 以外なら (macOS を含む)、実行権限だけでなく許可ビット全体を 4 桁の 8 進数で mode に入れる。接続先は Windows 以外のとき、これを部分ファイルに chmod で設定し、mode がない場合は 0644 にする。提案の「Windows 以外」は接続元の条件であることを明記し、接続先が Windows の場合は反映しないことも書くとよい。
    - 反映: 反映済み。mode を渡す条件を接続元が Windows 以外の場合とし、接続先での設定も書きました。
- `doc04-11` 説明不足、重要度 中、383 行、英語版 383 行 (`doc04-12`)
    - 問題: backscratcher call の書式が [--session NAME] と単数指定になっており、--session を繰り返して複数セッションで読み取り専用ツールを呼び出す機能への記載やリンクがない。docs/ja/reference.md:53 には記載がある。
    - 根拠: internal/cli/cli.go:32; docs/ja/reference.md:53
    - 提案: 書式を [--session NAME]... に直し、複数指定時は読み取り専用ツールのみを対象にすることと終了コードの詳細は cli-without-mcp.md の該当節を参照する旨を追記する。
    - 照合: 妥当。call の使い方の表示と reference.md の書式は [--session NAME]... だが、client.md は 1 回だけの書式で、複数指定の説明も client.md にない。提案は正しく、参照先は cli-without-mcp.md の「複数のセッションでの呼び出し」である。tools の --session は 1 つだけなので、384 行目は変えない。
    - 反映: 反映済み。call の書式を [--session NAME]... に直し、複数指定の説明とリンクを加えました。
- `doc04-13` 説明不足、重要度 低、548 行、英語版 548 行 (`doc04-14`)
    - 問題: session start --profile の書式から [-- COMMAND] が抜けている。1 行上の bridge --profile と同じく -- COMMAND でプロファイルの command を置き換えられる。
    - 根拠: internal/session/cmd.go:38; internal/profile/profile.go:159
    - 提案: backscratcher session start --profile NAME [OPTIONS] [-- COMMAND] と書く。
    - 照合: 妥当。session start の使い方の表示は --profile の書式に [-- COMMAND [ARGS...]] を含み、profile.Expand は bridge と session start の両方で -- の後の COMMAND をプロファイルの command の代わりに使う。576 行目の本文は COMMAND の指定を説明しているが、548 行目の書式にはない。提案は正しい。
    - 反映: 反映済み。session start --profile の書式に [-- COMMAND] を加えました。
- `doc04-15` 誤り、重要度 中、607 行、英語版 607 行 (`doc04-16`)
    - 問題: claude と vscode の登録例が coding-agents.md にあるように書いているが、coding-agents.md には claude mcp add や .vscode/mcp.json の例はなく、実際の例は user-guide.md と backscratcher-connect スキルにある。
    - 根拠: docs/ja/coding-agents.md:38; docs/ja/user-guide.md:429; docs/ja/user-guide.md:484; .agents/skills/backscratcher-connect/SKILL.md:245; .agents/skills/backscratcher-connect/SKILL.md:259
    - 提案: 参照先を [利用ガイド] (user-guide.md) に改める。
    - 照合: 妥当。coding-agents.md の登録の節には register への参照と bridge のコマンド例だけがあり、claude mcp add と .vscode/mcp.json の例はない。例は user-guide.md の Claude Code と VS Code の節、および backscratcher-connect スキルにあり、提案は正しい。cmd/backscratcher/register_test.go:74 のコメントも coding-agents.md を例の場所としているため、合わせて直す必要がある (テストの期待値はスキルの例と一致し、動作の問題はない)。
    - 反映: 反映済み。例の参照先を user-guide.md に直しました。
- `doc04-17` 食い違い、重要度 低、617 行、英語版 617 行 (`doc04-18`)
    - 問題: 正本は「優先行の 501 件」とだけ書いて種別をぼかしているが、英訳とテスト (TestTransferOutputFinishKeepsCounters) は would-delete の 501 件である。
    - 根拠: docs/en/client.md:617; internal/bridge/transfer_delete_test.go:505
    - 提案: 正本も「`would-delete` の行 501 件」のように具体的に書いて英訳とそろえる。
    - 照合: 妥当。テストは would-delete の行を 500 件と 501 件で作り、501 件で truncated が真、500 行、deleted が 501 になることを確かめる。「優先行」は client.md のほかの場所で説明されておらず、英訳は would-delete と書いている。提案は正しい。
    - 反映: 反映済み。優先行を would-delete の行と書きました。
- `doc04-19` 不明瞭、重要度 中、628 行、英語版 628 行 (`doc04-20`)
    - 問題: 「ファイルの権限の検査は Windows では省く」は、実装が Windows で権限検査を省略すると誤読されやすい。実際には実装 (ownerdir.OpenTrusted) は Windows でも DACL を検査しており、スキップされるのはテスト (TestProfileShowRefusesWritableFile) だけである。
    - 根拠: internal/profile/profile.go:86; internal/ownerdir/ownerdir_windows.go:158; cmd/backscratcher/profile_test.go:81
    - 提案: 「ファイルの権限の検査のテスト (TestProfileShowRefusesWritableFile) は Windows ではスキップする」のように、テストの話であることを明記する。
    - 照合: 妥当。実装は Windows でも OpenTrusted で所有者と DACL を検査し、省くのはテストだけである。方法と環境の欄にあるためテストの話とも読めるが、文のとおりに読むと実装が検査しないと誤解する。Windows で省くテストは TestProfileShowRefusesWritableFile と internal/profile の TestLoadChecksPermissions の 2 つなので、提案のように 1 つだけを挙げず、「ファイルの権限の検査のテストは Windows では実行しない」とするのがよい。
    - 反映: 反映済み。Windows で実行しないのは権限の検査のテストであることを書きました。
- `doc04-21` 誤り、重要度 中、629 行、英語版 629 行 (`doc04-22`)
    - 問題: TestBridgeProfileStartsTargetWithOptions が target のオプション (--allow-path "a b") の反映まで検証済であるように書いているが、このテストは tools/list で fs_write の有無を見るだけで、既定で読み取り専用である点しか確かめておらず、--allow-path の反映は確認していない。
    - 根拠: cmd/backscratcher/profile_test.go:96; cmd/backscratcher/profile_test.go:156; cmd/backscratcher/profile_test.go:159
    - 提案: 記述を実際に検証している内容 (既定の読み取り専用で fs_write が出ないこと、-- COMMAND で --allow-write が有効になること) に限定し、--allow-path などの target オプションの反映確認は未検証に分けるか、テストを補強する。
    - 照合: 妥当。TestBridgeProfileStartsTargetWithOptions の 1 つ目の場合は、tools/list に fs_read があり fs_write がないことだけを見る。--allow-write がなければ target のオプションが無視されても合格するため、テストのコメントと失敗時の文がいう --allow-path の反映は確かめていない (--args-b64 への変換は internal/profile の単体テストが確かめている)。文書を確かめた内容に限るか、sys_get_info の restrictions などで許可パスを確かめるようにテストを補強する。提案の限定した記述には、2 つ目の場合で確かめている --no-transfer の反映も残す。
    - 反映: 反映済み (動作の変更に含む)。b4d4bb6 でテストが --allow-path の反映を確かめるようになり、いまの記述は正しいため変えていません。
- `doc04-23` 誤り、重要度 中、631 行、英語版 631 行 (`doc04-24`)
    - 問題: プロファイルの権限検査を「ssh-pass と共通の検査」と書いているが、実際にはプロファイルは他人の読み取りを許す ownerdir.OpenTrusted を使い、ssh-pass は本人限定の ownerdir.OpenPrivate (およびディレクトリの ownerdir.Verify) を使うため別物である。また ownerdir.OpenTrusted 自体は internal/ownerdir/open_windows_test.go でテストされている。
    - 根拠: internal/profile/profile.go:86; internal/sshpass/store.go:143; internal/ownerdir/ownerdir_windows.go:158; internal/ownerdir/open_windows_test.go:36
    - 提案: 「なし (`ownerdir.OpenTrusted` を使うが、プロファイル経由では試験していない)」のように、実際の関数と ssh-pass との違いが分かる表現に改める。
    - 照合: 妥当。プロファイルは OpenTrusted (ほかのユーザーの読み取りを許し、書き込みを拒否する) を、ssh-pass は Verify と OpenPrivate (本人専用) を使うため、「共通の検査」は誤りである。OpenTrusted の DACL と所有者の検査には、internal/ownerdir に Windows 用の自動テストがある。提案は正しく、OpenTrusted 自体は internal/ownerdir で試験していることも書くとよい。
    - 反映: 反映済み。検査が ownerdir.OpenTrusted であり、internal/ownerdir で試験していることを書きました。

### docs/ja/code-server.md

- `doc08-17` 誤り、重要度 中、152 行、英語版 152 行 (`doc08-21`)
    - 問題: UDEV Gothic HSRFJPDOCEM のフォント設定が有効な既定設定のように表に載っているが、実際の defaults/User/settings.json ではコメントアウトされており初回導入時には有効にならない。
    - 根拠: .agents/skills/backscratcher-code-server/defaults/User/settings.json:7-8
    - 提案: 既定ではコメントアウトされており、利用者がコメントを外した場合に有効になる旨を明記する。
    - 照合: 妥当。フォントの 2 つの設定はコメントアウトされており、既定では有効になりません。次の行の PlantUML JAR の 2 つの設定 (`plantuml.jar`、`markdown-preview-enhanced.plantumlJarPath`) も同じくコメントアウトされているため、153 行目も合わせて直す必要があります。
    - 反映: 反映済み。フォントの設定が既定ではコメントアウトされていることを書いた (日英)。
- `doc08-18` 誤り、重要度 中、153 行、英語版 153 行 (`doc08-22`)
    - 問題: PlantUML JAR パス設定が有効な既定設定のように載っているが、defaults/Machine/settings.json と defaults/User/settings.json ではコメントアウトされており、関連する拡張機能も defaults/extensions.txt でコメントアウトされている。
    - 根拠: .agents/skills/backscratcher-code-server/defaults/Machine/settings.json:3, .agents/skills/backscratcher-code-server/defaults/User/settings.json:16, .agents/skills/backscratcher-code-server/defaults/extensions.txt:7, .agents/skills/backscratcher-code-server/defaults/extensions.txt:17
    - 提案: 既定では設定項目と関連拡張機能の両方がコメントアウトされている旨を明記する。
    - 照合: 妥当
    - 反映: 反映済み。PlantUML の設定と拡張機能が既定ではコメントアウトされていることを書いた (日英)。
- `doc08-19` 誤り、重要度 低、167 行、英語版 167 行 (`doc08-23`)
    - 問題: 指定できる言語を en と導入済み Language Pack のある言語としているが、実装では en-* (en-us など) も Language Pack なしで許可される。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/lib/language-packs.mjs:139
    - 提案: `en` (`en-*` を含む) と、導入済みの Language Pack がある言語、のように実装と揃える。
    - 照合: 妥当
    - 反映: 反映済み。指定できる言語に en-* を加えた (日英)。
- `doc08-20` 規則違反、重要度 低、334 行、英語版 332 行 (`doc08-24`)
    - 問題: 「方法と環境」欄が対象欄と同じ文言の繰り返しになっており、AGENTS.md が求める検証方法 (自動テスト、CI、手動など) と環境 (OS、ツール等) が書かれていない。
    - 根拠: AGENTS.md:25
    - 提案: 実際に取得・照合・選択を確認した方法と接続元の環境 (OS、使用スクリプト等) を記載する。
    - 照合: 妥当。「方法と環境」欄が対象欄の繰り返しで、検証の方法も環境も分かりません。過去の記録で見つかったのは取得、SHA-256 の照合、`install` スクリプトの配布物の選択を確認する方針までで、接続元の OS などの環境は確認できなかったため、追記には環境の確認か再検証が必要です。
    - 反映: 反映済み。Oracle Linux 8.10 (WSL 2、x86_64) で取得、SHA-256 の照合、選択をやり直し、方法と環境を書いた (日英)。

### docs/ja/coding-agents.md

- `doc08-07` 誤り、重要度 高、51 行、英語版 50 行 (`doc08-12`)
    - 問題: 登録コマンドの例に接続先の --allow-write が抜けている。--allow-write がないと既定の読み取り専用モードとなり、本文 34 行目で案内している transfer_push、exec_run、job_start が使えず CLI 配置も code-server 起動もできない。
    - 根拠: docs/ja/coding-agents.md:34, docs/ja/code-server.md:59, docs/ja/code-server.md:64, internal/policy/policy.go:33, internal/tools/tools.go:178, internal/tools/exec.go:28, internal/tools/exec.go:41, internal/transfer/target.go:159
    - 提案: コマンド例の接続先オプションに --allow-write を追加する。
    - 照合: 妥当
    - 反映: 反映済み。登録コマンドの例に --allow-write を加えた (日英)。
- `doc08-08` 誤り、重要度 低、54 行、英語版 53 行 (`doc08-13`)
    - 問題: Windows でも HTTP_PROXY・HTTPS_PROXY と小文字版の両方が設定されると読めるが、実装は Windows では大文字の HTTP_PROXY と HTTPS_PROXY のみを追加する (環境変数名は大文字・小文字を区別しないため)。
    - 根拠: internal/clientproxy/target.go:657-662, docs/ja/client-proxy.md:74
    - 提案: Windows では環境変数名の大文字・小文字を区別せず、HTTP_PROXY と HTTPS_PROXY のみが設定される旨を補足する。
    - 照合: 採用しない。実装が Windows で大文字の 2 つだけを追加するのは事実です。ただし Windows の環境変数名は大文字・小文字を区別しないため、小文字名でも同じ値を参照でき、現在の記述で読者は誤りません (client-proxy.md:74 に説明があります)。
- `doc08-09` 誤り、重要度 中、59 行、英語版 58 行 (`doc08-14`)
    - 問題: NO_PROXY がそのまま継承されると書いているが、code-server の start スクリプトは HTTP_PROXY または HTTPS_PROXY が設定されているときに 127.0.0.1、localhost、::1 を NO_PROXY (Linux では no_proxy も) に追加して起動する。docs/ja/code-server.md と矛盾する。
    - 根拠: docs/ja/code-server.md:206, .agents/skills/backscratcher-code-server/scripts/linux/start.sh:96, .agents/skills/backscratcher-code-server/scripts/lib/common.sh:181-186, .agents/skills/backscratcher-code-server/scripts/windows/start.ps1:69, .agents/skills/backscratcher-code-server/scripts/windows/common.ps1:202-207
    - 提案: backscratcher 自体は NO_PROXY を維持するが、code-server の start スクリプトがループバックの 3 項目 (127.0.0.1、localhost、::1) を追加して起動する旨を明記する。
    - 照合: 妥当。backscratcher は `NO_PROXY` を維持しますが、code-server の `start` は `HTTP_PROXY` か `HTTPS_PROXY` があるときに `127.0.0.1`、`localhost`、`::1` を加えます。提案は正しく、既存の項目は残して不足分だけを加える点と、code-server.md:206 への参照も書くとよいです。
    - 反映: 反映済み。code-server の start が NO_PROXY に足りないループバックの項目を加えることを書いた (日英)。
- `doc08-10` 規則違反、重要度 低、169 行、英語版 168 行 (`doc08-15`)
    - 問題: 本文中の表「Copilot の許可先」に「状態」列を設け、各行に検証済みである旨や挙動の説明を散在させている。AGENTS.md の方針では検証結果は「検証済みの範囲」にまとめ、状態列には「検証済」または「未検証」のみを書く。
    - 根拠: AGENTS.md:30, AGENTS.md:32
    - 提案: 列名を「備考」等に変えて仕様・必要性の説明だけを残し、検証済みの記載は「検証済みの範囲」セクションへ寄せる。
    - 照合: 妥当。本文の表の「状態」列に「検証済」の記載と挙動の説明が混在しており、検証結果を本文に散在させない規則と、状態列の値の規則に合いません。提案どおり列名を変え、検証結果は「検証済みの範囲」へ移します。
    - 反映: 反映済み。列名を備考に変え、検証結果を検証済みの範囲の 3 行へ移した (日英)。
- `doc08-11` 不明瞭、重要度 低、353 行、英語版 349 行 (`doc08-16`)
    - 問題: Grok 1.0.106 の照合欄に「取得したファイルの SHA-256 を記録した」とあるが、この文書内に該当の SHA-256 値が書かれていない (Copilot CLI 1.0.83・1.0.105 とは異なり、過去の検証記録に省略形のみ残っている)。
    - 根拠: docs/prompts/past/261208-backlog-iteration4-validation.md:187
    - 提案: 文書内に SHA-256 値を記載するか、過去の検証記録にのみ記録しているならその旨に書き換える。
    - 照合: 妥当。「SHA-256 を記録した」とありますが、文書内に Grok の値はなく、過去の記録にも省略形 (`73e6e0dc...a1cd`) しかありません。全桁の値はリポジトリ内になく、文書から `docs/prompts/` へはリンクしない規則もあるため、値を再取得して載せるか、「公式のハッシュは公開されていないため、配布元との照合はしていない」と書き換えるのが適切です。
    - 反映: 反映済み。公式のハッシュがなく、配布元との照合をしていないことを、検証済みの範囲の行と表の両方に書いた (日英)。

### docs/ja/container.md

- `doc09-09` 誤り、重要度 低、24 行、英語版 23 行 (`doc09-10`)
    - 問題: backscratcher-connect スクリプトに必要なコンテナー内コマンドの一覧から head (status.sh で必須、deploy.sh でも使用)、rmdir (deploy.sh・uninstall.sh)、basename (uninstall.sh) が抜けている。
    - 根拠: .agents/skills/backscratcher-connect/scripts/status.sh:64, .agents/skills/backscratcher-connect/scripts/deploy.sh:182, .agents/skills/backscratcher-connect/scripts/deploy.sh:194, .agents/skills/backscratcher-connect/scripts/uninstall.sh:75, .agents/skills/backscratcher-connect/scripts/uninstall.sh:87
    - 提案: 一覧に `head`、`rmdir`、`basename` を追加する。
    - 照合: 妥当。接続先で実行する処理が `head` (`status.sh` のバージョン取得、`deploy.sh`)、`rmdir` (`deploy.sh` の後片付け、`uninstall.sh`)、`basename` (`uninstall.sh`) を使いますが、一覧にありません。提案どおり 3 つを追加します。
    - 反映: 反映済み。必要なコマンドに head、rmdir、basename を加えました。
- `doc09-11` 食い違い、重要度 低、83 行
    - 問題: 英語版は「are not shared by default」と既定動作であることを明記しているが、日本語版は「共有されない」と断定している (Kubernetes Pod では設定により共有できる)。
    - 根拠: docs/en/container.md:76
    - 提案: 日本語版を「既定では共有されない」のように修正し、英語版と表現を合わせる。
    - 照合: 妥当。日本語版は「共有されない」と断定し、英語版は「not shared by default」と書いており、内容が異なります。Kubernetes では Pod の `shareProcessNamespace` で共有できるため、日本語版に「既定では」を加えます。
    - 反映: 反映済み。日本語版に「既定では」を加えました。

### docs/ja/development.md

- `doc02-02` 説明不足、重要度 低、101 行、英語版 101 行 (`doc02-03`)
    - 問題: cmd/backscratcher/ のエントリー ポイントの説明に、main() の先頭で呼ばれる remotedns.ServeWatch() (remote-dns の後始末監視用のプロセス) が抜けている。
    - 根拠: cmd/backscratcher/main.go:59; internal/remotedns/watch.go:11
    - 提案: 括弧内の先行判定に remote-dns の後始末監視用のプロセス (remotedns.ServeWatch) を追記する。
    - 照合: 妥当
    - 反映: 反映済み。エントリー ポイントの説明に remote-dns の設定を片付ける見張りプロセスを加えた (日英)。
- `doc02-04` 説明不足、重要度 低、105 行
    - 問題: internal/tools/ の構成一覧に、archive.go (archive_list、archive_read)、batch.go (batch_call)、container.go (container_list、container_logs)、diff.go (fs_diff)、log_file.go (log_read_file)、proc_inspect.go (proc_inspect)、register_sysinfo.go、sched.go (sched_list) が載っていない。
    - 根拠: internal/tools/archive.go:95; internal/tools/batch.go:28; internal/tools/container.go:38; internal/tools/diff.go:30; internal/tools/log_file.go:37; internal/tools/register_sysinfo.go:9; internal/tools/sched.go:16
    - 提案: 不足しているファイルと対応ツール名を一覧に追記するか、抜粋である旨を明記する。
    - 照合: 妥当。指摘のファイルは存在し、一覧になく、抜粋とも書いてありません。`proc_inspect`、`net_list_connections`、`net_get_config` の登録は `register_sysinfo.go` にあり、`net*.go` の行にも後の 2 つのツールがありません。ほかにも `prompts.go`、`file_resource.go`、`pager.go` などが載っていないため、全ファイルを列挙するより、ツールを実装するファイルを補ったうえで抜粋と明記するほうが確実です。英語版も同じです。
    - 反映: 反映済み。ツールを実装するファイルを一覧に補い、一覧が抜粋であることを明記した (日英)。
- `doc02-01` 食い違い、重要度 中、111 行、英語版 105 行 (`doc02-05`)
    - 問題: help.go が提供するツール名が「help ツール」と記載されているが、実際のツール名は help_get であり、英語版 (docs/en/development.md:111) の help_get tool とも一致していない。
    - 根拠: internal/tools/tools.go:205; docs/en/development.md:111
    - 提案: 「help ツール」を「help_get ツール」に修正する。
    - 照合: 妥当。ツールの名前は `help_get` で、`help` という名前のツールはありません。提案のとおり直します。英語版の 111 行目は help_get tool と書いてあり、直すのは日本語版だけです。
    - 反映: 反映済み。日本語版の「help ツール」を「help_get ツール」に直した。
- `doc02-06` 説明不足、重要度 低、130 行、英語版 130 行 (`doc02-07`)
    - 問題: net*.go に含まれる net_conn.go (net_list_connections) と net_config.go (net_get_config) がツール一覧から抜けている (登録は register_sysinfo.go)。
    - 根拠: internal/tools/register_sysinfo.go:9; internal/tools/register_sysinfo.go:17
    - 提案: net*.go の行に net_list_connections と net_get_config を追記するか、register_sysinfo.go の行で説明する。
    - 照合: 妥当
    - 反映: 反映済み。net*.go の行に net_list_connections と net_get_config を加えた (日英)。
- `doc02-08` 説明不足、重要度 低、135 行、英語版 135 行 (`doc02-09`)
    - 問題: internal/bridge/ が公開するツールの説明に dns_status (remote-dns の状態ツール) が抜けている。
    - 根拠: internal/bridge/dns.go:14
    - 提案: 「転送・プロキシ・DNS ツールの公開」のように dns_status を含めた記述に更新する。
    - 照合: 妥当。`internal/bridge/dns.go` が `dns_status` を登録しますが、この行は転送とプロキシのツールだけを挙げています。提案のとおり、名前解決の状態ツール (`dns_status`) を加えます。
    - 反映: 反映済み。internal/bridge の行に dns_status を加えた (日英)。
- `doc02-10` 誤り、重要度 中、621 行、英語版 621 行 (`doc02-11`)
    - 問題: sshpass.Serve は main() の最初ではなく、proc.ServeGroupWatch、remotedns.ServeWatch、askpass.Serve、sessionenv.Serve の後に呼ばれる。先行させる相手は sshpass.WrapperTool (ssh・scp の名前判定) であり、remotedns.ServeWatch はコメント上も askpass より先に呼ぶ必要がある。
    - 根拠: cmd/backscratcher/main.go:54; cmd/backscratcher/main.go:59; cmd/backscratcher/main.go:63; cmd/backscratcher/main.go:67; cmd/backscratcher/main.go:73; cmd/backscratcher/main.go:78
    - 提案: 「main の最初に判定します」を、sshpass.WrapperTool より前に判定し、proc.ServeGroupWatch・remotedns.ServeWatch・askpass.Serve・sessionenv.Serve の後に呼ばれる旨へ修正する。
    - 照合: 妥当。`sshpass.Serve` は `main` で 5 番目に判定され、最初ではありません。文の理由 (`SSH_ASKPASS` が `ssh` の名前のリンクを指す場合) に必要なのは、`sshpass.WrapperTool` による名前の判定より前であることなので、「`ssh`・`scp` の名前の判定より前に判定します」で足り、先に呼ぶ関数の列挙は不要です。`main.go` 72 行目のコメント「This comes first」も同じ意味に直すと揃います。
    - 反映: 反映済み。Serve は ssh・scp の名前の判定より前に判定する、と直した (日英)。
- `doc02-12` 誤り、重要度 中、623 行、英語版 623 行 (`doc02-13`)
    - 問題: stub.go のループバック DNS サーバーと --remote-dns-configure は Windows 専用ではなく、Linux でも --remote-dns-listen (Alpine/musl など LD_PRELOAD アダプターを使えない環境を含む) と osconfig_linux.go による /etc/resolv.conf の書き換えで使われる。
    - 根拠: internal/remotedns/target.go:121-134; internal/remotedns/osconfig_linux.go:64; cmd/backscratcher/main.go:203; .agents/skills/backscratcher-connect/tests/remote-dns-musl.test.sh:4
    - 提案: stub.go が Windows と Linux (--remote-dns-listen) の両方で使われること、および --remote-dns-configure が osconfig_windows.go と osconfig_linux.go の両方で実装されていることを記載する。
    - 照合: 妥当。`--remote-dns-listen` を指定すると OS にかかわらず `listenStub` が動き、`--remote-dns-configure` は Linux でも `osconfig_linux.go` が `/etc/resolv.conf` を書き換えます。提案は正しく、`stub.go` は Linux と Windows 以外でも使えるため、「`--remote-dns-listen` で使用」と書くのが正確です。
    - 反映: 反映済み。stub.go は --remote-dns-listen で使用とし、osconfig_linux.go を加えた (日英)。
- `doc02-14` 説明不足、重要度 低、631 行、英語版 631 行 (`doc02-15`)
    - 問題: プロトコル v3 のフレーム一覧に、ペイロードを持たない HALF_CLOSE (0x09) と READY (0x02) が含まれていない (READY は後段の本文にあるが、HALF_CLOSE はフレーム一覧・本文とも記載がない)。
    - 根拠: internal/channel/wire.go:16; internal/channel/wire.go:23; internal/channel/wire.go:62; internal/channel/wire.go:69
    - 提案: ペイロードなしのフレームとして HALF_CLOSE と READY をフレーム一覧に追記する。
    - 照合: 妥当。`wire.go` には 17 種類のフレームがあり、一覧にないのは `READY` と `HALF_CLOSE` の 2 つです。`READY` は 636 行目にありますが、`HALF_CLOSE` のフレームとしての記載はなく、686 行目に半クローズの伝達という語があるだけです。提案のとおり、ペイロードのないフレームとして加えます。
    - 反映: 反映済み。ペイロードなしのフレームとして READY と HALF_CLOSE を加えた (日英)。
- `doc02-16` 説明不足、重要度 低、646 行、英語版 646 行 (`doc02-17`)
    - 問題: プロキシ宛先の制限オプションには --proxy-deny-private と --proxy-deny-unresolved もあるが、--proxy-allow-host・--proxy-deny-host のみ記載されている。
    - 根拠: internal/bridge/bridge.go:79-85; internal/clientproxy/rules.go:16-19
    - 提案: --proxy-deny-private と --proxy-deny-unresolved も併記するか、bridge 側の宛先ルール全体を指す表現に改める。
    - 照合: 妥当。`--proxy-deny-private` と `--proxy-deny-unresolved` も `bridge` 側で宛先を拒否しますが、この文は 2 つのオプションだけで許可が決まるように読めます。詳細は `client-proxy.md` にあるため、「`bridge` 側の宛先の規則 (`--proxy-allow-host`、`--proxy-deny-host` など) で許可された宛先」とし、そこへリンクすれば足ります。
    - 反映: 反映済み。bridge 側の宛先の規則全体を指す表現にし、client-proxy.md へリンクした (日英)。
- `doc02-18` 説明不足、重要度 低、1026 行、英語版 1027 行 (`doc02-19`)
    - 問題: scripts/skill-lib/posix.sh が提供する補助関数の一覧 (9 個) から、plain_word と hop_quote が抜けている (同じ文書の 239 行では両関数が共通の posix.sh にあると説明している)。
    - 根拠: scripts/skill-lib/posix.sh:28; scripts/skill-lib/posix.sh:38; docs/ja/development.md:239
    - 提案: 補助関数の一覧に plain_word と hop_quote を追記する。
    - 照合: 妥当
    - 反映: 反映済み。補助処理の一覧に plain_word と hop_quote を加えた (日英)。

### docs/ja/operations.md

- `doc07-05` 誤り、重要度 中、405 行、英語版 405 行 (`doc07-06`)
    - 問題: 接続先に --permit-proxy または --remote-dns が指定されている場合はチャネルが必須になり、チャネルを使わない直接の MCP 接続や --no-transfer だけを指定した中継も交渉エラーで停止する。例外条件が書かれていないため実装と矛盾している。
    - 根拠: internal/channel/negotiation.go:154-155; internal/channel/negotiation.go:169-174; docs/ja/development.md:634
    - 提案: 接続先に --permit-proxy や --remote-dns を指定していない場合に限る旨を条件として追記する。
    - 照合: 妥当。接続先に --permit-proxy か --remote-dns があると、チャネルを使わない接続は missing() のエラーで停止し、プレーンな JSON-RPC として続かない。ポート転送の許可だけなら続くため、条件は --permit-proxy と --remote-dns に限る。提案のとおりでよい。
    - 反映: 反映済み。接続先に --permit-proxy も --remote-dns も指定していない場合という条件を加えた (日英)。
- `doc07-07` 説明不足、重要度 低、426 行、英語版 426 行 (`doc07-08`)
    - 問題: 接続元側のセッション状態の保存先だが Linux と Windows のみが記載されており、macOS (/tmp/&lt;製品名>-&lt;uid>/sessions、XDG_RUNTIME_DIR がある場合は Linux と同じ) が抜けている。
    - 根拠: internal/session/os_unix.go:25-33; docs/ja/cli-without-mcp.md:419-420
    - 提案: macOS の保存先 (/tmp/&lt;製品名>-&lt;uid>/sessions、XDG_RUNTIME_DIR 設定時は Linux と同じ) を追記する。
    - 照合: 妥当。macOS では XDG_RUNTIME_DIR がなければ /tmp/<製品名>-<uid>/sessions を使い、OS の一時ディレクトリは使わない。host-shell と remote-hands の版にも同じ macOS の分岐がある。提案のとおり追記してよい。
    - 反映: 反映済み。セッションの状態の保存先に macOS を加えた (日英)。
- `doc07-09` 説明不足、重要度 低、427 行、英語版 427 行 (`doc07-10`)
    - 問題: 手順 4 (453 行目) では macOS の移行にも触れているが、この表には Linux と Windows しかなく、os.UserConfigDir() が macOS で返す ~/Library/Application Support/&lt;製品名>/ssh-passwords が記載されていない。Linux と同じ ~/.config/ だと誤認するおそれがある。
    - 根拠: internal/sshpass/store.go:31-35; docs/ja/client.md:555
    - 提案: macOS の保存先として ~/Library/Application Support/&lt;製品名>/ssh-passwords を追記する。
    - 照合: 妥当。保存先は os.UserConfigDir() の下で、macOS では ~/Library/Application Support/<製品名>/ssh-passwords になる。旧名の版も os.UserConfigDir() を使い、453 行目は macOS での移動を案内しているため、提案のとおり追記するとよい。XDG_CONFIG_HOME は macOS では使われない。
    - 反映: 反映済み。SSH パスワードの保存先に macOS を加えた (日英)。
- `doc07-11` 誤り、重要度 中、433 行、英語版 433 行 (`doc07-12`)
    - 問題: 現行の backscratcher はチャネル プロトコル v3 (version = 3、magicV3 による生バイナリ フレーミング) を使用しており、&lt;製品名>/channel/ は旧版 (v2 以前) を拒否する判定にしか使われていない。version は変わらず 1 とする記述は現行コードと矛盾している。
    - 根拠: internal/channel/protocol.go:11; internal/channel/wire.go:41; internal/channel/negotiation.go:199
    - 提案: &lt;製品名>/channel/ と version 1 は改名時点 (v1/v2) の仕様である旨を明記し、現行版はプロトコル v3 (version 3、生バイナリ フレーミング) であることを補足する。
    - 照合: 妥当。現在の version は 3 で、チャネルは生バイナリのフレームを使い、backscratcher/channel/ は旧版を見分けて拒否する判定にだけ残る。改名の 3 つのタグ (v20261129.0.0、v20261202.0.0、v20261207.0.0) ではどれも version は 1 だったため、記述は改名時点の事実である。文書は現在の仕様を書く方針のため、行を削るか、旧版のメソッド名であることと現行がプロトコル v3 であることを書き、447 行目の接続できない理由 (接頭辞の違い) も合わせて見直すとよい。
    - 反映: 反映済み。現在の仕様ではないチャネルのメソッドの接頭辞の行を削った (日英)。
- `doc07-13` 古い記述、重要度 中、447 行、英語版 447 行 (`doc07-14`)
    - 問題: 現行の backscratcher へ更新する際に片方だけ更新して接続できない理由を「チャネルのメソッドの接頭辞が異なるため」とだけ説明しており、プロトコル v3 と旧版 (v2 以前) の生バイナリ フレーミング非互換が反映されていない。
    - 根拠: internal/channel/protocol.go:11; internal/channel/negotiation.go:21-22; internal/channel/negotiation.go:199
    - 提案: 理由にプロトコル v3 (生バイナリ フレーミング) と旧版 (v2 以前) の非互換も加え、旧名の版と現行版で両端同時の更新が必要な理由を現行仕様に合わせる。
    - 照合: 一部妥当 (いまの理由も誤りではなく、版の違いという理由が足りない)
    - 反映: 反映済み。接続できない理由を、旧名の版がプロトコル v3 に対応していないことに直した (日英)。

### docs/ja/port-forward.md

- `doc09-05` 不明瞭、重要度 中、100 行、英語版 100 行 (`doc09-06`)
    - 問題: forward_open のリモート転送について「接続ごとに、実際に接続する IP アドレスを CIDR 規則と照合」とだけ記載されているが、許可側の CIDR 規則 (allowRemote.Control) はホスト名規則で許可されなかった宛先にだけ検査され、拒否側の CIDR 規則 (denyRemote.DenyControl) は常に検査される。
    - 根拠: internal/forward/bridge.go:466-470, internal/policy/hosts.go:468-471
    - 提案: 許可 CIDR 規則はホスト名規則に一致せず CIDR 規則のみで許可された宛先に対して検査され、拒否 CIDR 規則は常に検査されることを明記する。
    - 照合: 妥当。許可の CIDR 規則との照合は、ホスト名の規則に一致しない宛先だけに行われ、拒否の CIDR 規則との照合は、規則があれば許可の種類によらず行われます。この違いは同じ文書の 82〜89 行目にも書かれていないため、提案どおり補います。
    - 反映: 反映済み。拒否の CIDR 規則は常に、許可の CIDR 規則はホスト名の規則に一致しない場合だけ照合することを加えました。
- `doc09-03` 古い記述、重要度 低、169 行、英語版 169 行 (`doc09-04`)
    - 問題: forward_status の connections が打ち切られない理由を「同時接続数の上限 (64)」と記載しているが、転送接続が実際に共有する非 DNS 種別の上限は 56 接続である (docs/ja/client-proxy.md:145 は 56 と記載している)。
    - 根拠: internal/channel/protocol.go:47-49, docs/ja/client-proxy.md:145
    - 提案: 非 DNS の同時接続数の上限 (56) を超えないため打ち切りはない旨に修正する。
    - 照合: 妥当。`connections` に載る転送の接続は非 DNS の種別で、実際の上限は 56 です。打ち切りがないという結論は変わりませんが、client-proxy.md:145 と同じく「非 DNS の同時接続数の上限 (56)」に直します。
    - 反映: 反映済み。非 DNS の同時接続数の上限 (56) に直しました。
- `doc09-01` 誤り、重要度 中、228 行、英語版 228 行 (`doc09-02`)
    - 問題: ローカル転送と SOCKS5 の待ち受けごとの上限を 64 接続としているが、実装では remote-dns 予約分 8 枠を除いた channel.MaxNonDNSStreams (56 接続) が上限になっている。直前の「同時接続数」の 56 接続とも整合しない。
    - 根拠: internal/forward/bridge.go:254, internal/channel/protocol.go:47-49, internal/forward/forward_test.go:768-780
    - 提案: 上限を 56 接続 (`MaxNonDNSStreams`) に修正する。
    - 照合: 妥当。ローカル転送と SOCKS5 の待ち受けは `channel.MaxNonDNSStreams` (64 - 8 = 56) を上限にしており、テストも 56 接続を前提にしています。提案どおり 56 に直します。
    - 反映: 反映済み。待ち受けごとの上限を 56 接続に直しました。

### docs/ja/reference.md

- `doc05-18` 誤り、重要度 低、73 行、英語版 73 行 (`doc05-19`)
    - 問題: --mcp は Unix では SIGHUP 受信時にも終了コード 0 で正常終了するが、終了コードの表には SIGINT・SIGTERM しか書かれていない。
    - 根拠: cmd/backscratcher/main.go:92; cmd/backscratcher/main.go:349
    - 提案: --mcp が Unix で SIGHUP を受信した場合も終了コード 0 であることを追記する (bridge と session start は SIGINT・SIGTERM のみ)。
    - 照合: 妥当。--mcp は SIGHUP も SIGINT、SIGTERM と同じ終了の契機として扱い、使い方の表示も Unix の SIGHUP での終了コードを 0 と書いている。bridge とフォアグラウンドの session start が扱うのは SIGINT と SIGTERM だけである。提案は正しい。
    - 反映: 反映済み。終了コード 0 に、Unix で --mcp が SIGHUP で停止した場合を加えた (日英)。
- `doc05-09` 誤り、重要度 中、101 行、英語版 101 行 (`doc05-10`)
    - 問題: すべての wait_sec の上限が --max-timeout であるかのように書かれているが、job_read の wait_sec は TimeoutArg (--max-timeout) ではなく固定値 maxJobReadWaitSec = 300 (300 秒) で検査される。job_stop と svc_control の wait_sec のみが --max-timeout の上限を使う。
    - 根拠: internal/tools/exec.go:501; internal/tools/exec.go:502; internal/tools/exec.go:509; internal/tools/exec.go:737; internal/tools/admin.go:248
    - 提案: job_read の wait_sec は固定上限 300 秒であり --max-timeout の対象外であることを明記する。
    - 照合: 妥当。job_read の wait_sec だけは固定の上限 300 秒で検査し、--max-timeout を使わない。job_read の idle_ms、job_stop と svc_control の wait_sec は --max-timeout を使う。提案は正しく、tools.md:573 は 300 秒と正しく書いているが、help_get の limits トピック (internal/tools/help/limits.md:6) にも同じ誤りがあるため、合わせて直す必要がある。
    - 反映: 反映済み。job_read の wait_sec は対象外で、上限が 300 秒で固定と加えた (日英)。
- `doc05-20` 誤り、重要度 低、172 行、英語版 172 行 (`doc05-21`)
    - 問題: 入出力と終了の表でも、--mcp が Unix で SIGHUP 受信時に終了コード 0 で正常終了することが抜けている。
    - 根拠: cmd/backscratcher/main.go:92; cmd/backscratcher/main.go:349
    - 提案: Unix では SIGHUP 受信時も終了コード 0 で正常終了することを追記する。
    - 照合: 妥当。--mcp は Unix で SIGHUP を受けたときも SIGINT、SIGTERM と同じ経路で終了し、使い方の表示は終了コードを 0 と書いているが、この表に SIGHUP がない。提案は正しい。
    - 反映: 反映済み。正常終了の行に Unix の SIGHUP を加えた (日英)。
- `doc05-16` 誤り、重要度 低、219 行、英語版 219 行 (`doc05-17`)
    - 問題: 読み取り専用時の initialize 応答の instructions に含まれる案内の説明から「セッション環境の変更」が抜けている。実装は "changing files, running commands, session environment changes, and write transfers need the target option --allow-write." を返す。
    - 根拠: internal/tools/help.go:153
    - 提案: セッション環境の変更も箇条書きに加える。
    - 照合: 妥当。読み取り専用のときの案内の文は、ファイルの変更、コマンドの実行、セッション環境の変更、書き込みの転送の 4 つを挙げるが、文書にはセッション環境の変更がない。提案は正しく、英訳も同じである。
    - 反映: 反映済み。案内の説明にセッション環境の変更を加えた (日英)。
- `doc05-07` 誤り、重要度 中、232 行、英語版 232 行 (`doc05-08`)
    - 問題: destructive が destructiveHint を持つツールと説明されているが、実装では ReadOnlyHint が false のツールすべて (!t.ReadOnly) が destructive に一致する。そのため DestructiveHint が false である fs_mkdir と env_clear も --confirm および --tools の destructive に含まれる。
    - 根拠: internal/tools/tools.go:175; internal/tools/tools.go:280; internal/tools/tools.go:281; internal/tools/tools.go:373; internal/policy/policy.go:177; internal/policy/policy.go:180; internal/tools/files.go:70; internal/tools/env.go:91
    - 提案: destructive は readOnlyHint を持たない変更系のツールであり、fs_mkdir や env_clear のように destructiveHint が false のツールも含むと説明する。
    - 照合: 妥当。destructive は readOnlyHint が真でないツールすべてに一致し、destructiveHint は見ない。そのため destructiveHint が false の fs_mkdir と env_clear も対象になり、提案は正しい。--confirm と --tools は同じ判定を使う。
    - 反映: 反映済み。destructive は readOnlyHint を持たないツールすべてで、fs_mkdir と env_clear も含むと直した (日英)。
- `doc05-03` 誤り、重要度 高、271 行、英語版 271 行 (`doc05-04`)
    - 問題: --allow-command が適用される Linux の管理ツールの一覧から sched_list が抜けている。SchedListInput.CommandArgs は Linux で source が省略・all・systemd のときに systemctl を検査対象として返すため、systemctl の許可が必要になる。
    - 根拠: internal/tools/sched.go:34
    - 提案: sched_list (source が省略・all・systemd のとき systemctl を起動) も Linux の --allow-command 対象として一覧に追加する。
    - 照合: 妥当
    - 反映: 反映済み。Linux の対象に sched_list (systemctl) を加えた (日英)。
- `doc05-05` 誤り、重要度 高、272 行、英語版 272 行 (`doc05-06`)
    - 問題: Windows の管理ツールは外部プログラムを起動しないため --allow-command の対象外と書かれているが、sched_list (SchedListInput.CommandArgs) は Windows で source が省略・all・windows のときに schtasks を検査対象として返す。
    - 根拠: internal/tools/sched.go:34
    - 提案: Windows では sched_list (source が省略・all・windows のとき) が schtasks を起動するため --allow-command の対象になり、それ以外の管理ツールは外部プログラムを起動しない旨に書き換える。
    - 照合: 妥当
    - 反映: 反映済み。Windows では sched_list (schtasks) が対象と書いた。log_query は wevtutil を起動するが検査されないため、「ほかは外部プログラムを起動しない」とは書かず、事実を書いた (日英)。
- `doc05-12` 不明瞭、重要度 中、292 行、英語版 292 行 (`doc05-13`)
    - 問題: auditReason は非公開フィールドでツール応答 JSON には含まれず、操作ログの tool_call レコードの result.reason にのみ記録される。この文は「ツール呼び出しの result.reason に記録します」としか書いていないため、ツール応答に含まれると誤解しやすい。
    - 根拠: internal/tools/net_http.go:163; internal/tools/net_http.go:165; internal/tools/net_http.go:169; internal/tools/net_http.go:171; internal/tools/net_http.go:172
    - 提案: 操作ログの tool_call レコードの result.reason に記録され、ツールの応答には含まれないことを明記する。
    - 照合: 妥当。この理由は非公開の項目で、操作ログの tool_call の result.reason にだけ入り、ツールの応答には含まれない。同じ文書の 528 行目は操作ログの項目として説明しているが、292 行目だけではツールの応答と誤読できる。提案は正しく、同じ書き方の tools.md:1813 と 1814 も合わせて直すとよい。
    - 反映: 反映済み。操作ログの tool_call の result.reason に記録し、応答には含めないと明記した (日英)。
- `doc05-01` 誤り、重要度 高、342 行、英語版 342 行 (`doc05-02`)
    - 問題: --allow-command 指定時にセッション環境や exec_run の env で PATH を変更すると別の場所の同名プログラムが起動され得るという記述が実装と矛盾している。現在の実装では、--allow-command 指定時に PATH を含む dangerousEnv の変更を env と env_init の両方で拒否し、withSessionEnv が PATH をベースライン (trustedPath) に固定したうえで TrustedPath で argv の解決先も照合する。internal/tools/help/policy.md は更新済みである。
    - 根拠: internal/policy/policy.go:536; internal/policy/policy.go:553; internal/policy/policy.go:572; internal/tools/policy.go:67; internal/tools/env.go:165; internal/tools/exec.go:182; internal/tools/exec.go:237; internal/proc/proc.go:105; internal/proc/proc.go:116; internal/tools/help/policy.md:24
    - 提案: --allow-command 指定時は env と env_init での PATH 等の変更が拒否され、コマンドにはベースラインの PATH が適用されて argv[0] の解決先も照合される旨に書き換える。
    - 照合: 妥当
    - 反映: 反映済み。--allow-command の指定時は PATH などの変更を拒否し、起動時の PATH と照合することに書き換えた (日英)。
- `doc05-14` 不明瞭、重要度 中、360 行、英語版 360 行 (`doc05-15`)
    - 問題: 受信メッセージ上限を 16 MiB とだけ記載しているが、bridge 経由のチャネル トランスポートの上限 maxMessage は 64 &lt;&lt; 20 (64 MiB) である。直接 stdio (modelcontextprotocol/go-sdk v1.9.1 の IOTransport) 側の上限が 16 MiB かどうかは、ローカル環境にモジュール キャッシュが存在しないため未確認である。
    - 根拠: internal/channel/protocol.go:42
    - 提案: go-sdk v1.9.1 の IOTransport の上限を確認したうえで、直接 stdio と bridge チャネル経由 (64 MiB) の上限を区別して記載する。
    - 照合: 採用しない。go-sdk v1.9.1 の IOTransport と StdioTransport の既定の上限は 16 MiB で、backscratcher は上限を変えていないため、直接の stdio の記述は正しい。bridge と session も MCP クライアントからの要求を同じ既定の上限で受け取るため、bridge 経由でもクライアントが送れるのは 16 MiB までである。64 MiB は bridge と接続先の間のチャネル内部の上限で、client.md:270 と development.md:681 に記載がある。
- `doc05-11` 食い違い、重要度 中、377 行
    - 問題: log_read_file の進捗通知の message を日本語版は「ファイルの位置」と記述しているが、実装が送るのは "file %d of %d: %s" (何番目のファイルかとパス。マージ時の途中経過は "reading log files") であり、英語版の "the message names the file" とも一致しない。
    - 根拠: internal/tools/log_file.go:311; internal/tools/log_file.go:337; internal/tools/log_merge.go:316; docs/en/reference.md:377
    - 提案: message には処理中のファイル番号とパス (マージ時の途中経過は reading log files) が入る旨に書き換え、英語版とも表現を揃える。
    - 照合: 妥当。message は「file 何番目 of 全体の数: パス」の形で、まとめて読む処理の途中では「reading log files」になる。「ファイルの位置」ではファイル内の読み取り位置とも読め、英訳の「the message names the file」とも合わない。提案は正しい。
    - 反映: 反映済み。message の実際の形を書き、英語版もそろえた。
- `doc05-22` 誤り、重要度 低、463 行、英語版 463 行 (`doc05-23`)
    - 問題: logLevelNotice は logging/setLevel が成功するたびに dns.Notice() を呼び、Notice は AdapterError を消去しないため、10 秒の抑止間隔を超えた後に水準を再設定すると再度通知される。厳密に「1 回通知します」ではない。
    - 根拠: internal/server/server.go:129; internal/server/server.go:136; internal/remotedns/target.go:173; internal/tools/notify.go:20; internal/tools/notify.go:88
    - 提案: logging/setLevel のたびに通知する (10 秒に 1 回まで) と書き換えるか、1 回のみ通知するように実装側で制御する。
    - 照合: 妥当。接続先は logging/setLevel が成功するたびに通知を試み、同じ種類の通知は 10 秒に 1 回までに抑えるため、「1 回」は正確でない。さらに remote-dns は bridge が必須で、接続先へ setLevel を送るのは bridge だけ (接続時と再接続時) である。最初の接続では、エージェントのセッションを登録する前に送るため、この通知は中継する相手がなく捨てられ、エージェントが水準を設定しても接続先へ伝わらない。文書からはエージェントが水準を設定した時点で届くと期待するが、コードを読む限り届かないため、提案の文の書き換えだけでは足りず、bridge 側の扱い (通知を保持して後で送るなど) を決めてから書く必要がある。
    - 反映: 反映済み (動作の変更に含む)。コミット bffce2b で、通知の動作と文書がすでに直っている。
- `doc05-24` 古い記述、重要度 低、578 行、英語版 578 行 (`doc05-25`)
    - 問題: CI の sudo ジョブは ubuntu-latest (sudo-rs) と ubuntu-24.04 (従来の sudo) の両方で実行されるが、表には ubuntu-latest のみ記載されている。svc_control のシステム ユニット試験 (BACKSCRATCHER_TEST_SYSTEM_UNITS) のみが ubuntu-latest 単独である。
    - 根拠: .github/workflows/ci.yml:45; .github/workflows/ci.yml:46; .github/workflows/ci.yml:107
    - 提案: パスワードが必要な exec_sudo は ubuntu-latest と ubuntu-24.04 で検証済みであることと、svc_control のシステム ユニット試験は ubuntu-latest であることを区別して記載する。
    - 照合: 妥当
    - 反映: 反映済み。exec_sudo は ubuntu-latest と ubuntu-24.04、svc_control は ubuntu-latest と区別した (日英)。

### docs/ja/remote-dns.md

- `doc06-01` 誤り、重要度 中、244 行、英語版 244 行 (`doc06-06`)
    - 問題: ループバックのデフォルト ルートを追加していた場合にのみ、空の揮発性 DnsPolicyConfig キーの削除と名前解決キャッシュの消去を行うように読めるが、実装では空の揮発性キーの削除はルートの追加有無にかかわらず実行し、キャッシュの消去は規則・キー・ルートのいずれかを削除したときに実行する。
    - 根拠: internal/remotedns/cleanup_windows.go:224-252
    - 提案: 空の揮発性 DnsPolicyConfig キーの削除は常に試み、ループバックのデフォルト ルートを追加していた場合のみ他セッションの規則がないときにルートを削除し、いずれかを削除した場合に名前解決キャッシュを消去すると書き分ける。
    - 照合: 妥当。cleanupWatchedAs は、空の揮発性 DnsPolicyConfig キーの削除をルートの追加の有無によらず試み、規則・キー・ルートのいずれかを削除したときにキャッシュを消去する。ルートの追加を条件とするのは、ほかの稼働中の規則の確認とルートの削除だけである。提案のとおりでよい。
    - 反映: 反映済み。空の揮発性キーの削除、ルートの削除、キャッシュの消去の条件を書き分けた (日英)。
- `doc06-02` 不明瞭、重要度 低、374 行、英語版 374 行 (`doc06-07`)
    - 問題: パッチ対象ファイルのパスから先頭の lib/vscode/ が省略されている。直前の記述でコピー先ルートディレクトリ code-server-4.144.0-remote-dns-v1 を挙げているため、そのまま探すとファイルが見つからない。
    - 根拠: .agents/skills/backscratcher-code-server/scripts/linux/remote-dns/manifest.json:9,22,31
    - 提案: lib/vscode/out/server-main.js のようにコピー先ルートからの相対パスで lib/vscode/ 接頭辞を付ける。
    - 照合: 妥当。マニフェストのパッチ対象は 3 ファイルとも lib/vscode/out/... で、文書の out/... は専用コピーのルートからの相対パスとしては存在しない。提案のとおり lib/vscode/ を付けるとよい。
    - 反映: 反映済み。パッチ対象の 3 つのパスに lib/vscode/ を付けた (日英)。
- `doc06-03` 不明瞭、重要度 低、400 行、英語版 400 行 (`doc06-08`)
    - 問題: イベントは問い合わせごとに 1 件と書かれているが、--remote-dns-listen の DNS サーバーは A または AAAA が ERR NONAME だった場合に NODATA と NXDOMAIN を判別するため any (0) 問い合わせを追加で送るため、DNS の 1 問い合わせにつき 2 件のイベントが記録される。
    - 根拠: internal/remotedns/stub.go:216-226
    - 提案: 中継される lookup ごとに 1 件であり、--remote-dns-listen では A/AAAA が ERR NONAME のときに判別用の any 問い合わせも追加で 1 件記録される旨を補足する。
    - 照合: 妥当。DNS サーバーは A または AAAA の中継が ERR NONAME になると any の中継を追加で行い、bridge は中継ごとに 1 件を記録するため、DNS の 1 問い合わせで 2 件になる。any の問い合わせ自体は 96 行目に説明があるが、イベントが増えることは書かれていない。2 件になるのは ERR NONAME (ホスト規則による拒否を含む) の場合だけである。
    - 反映: 反映済み。ERR NONAME のときは any の問い合わせが加わり、イベントが 2 件になると補足した (日英)。
- `doc06-04` 不明瞭、重要度 低、437 行、英語版 437 行 (`doc06-09`)
    - 問題: BACKSCRATCHER_DNS_TRACE=1 としか書かれていないが、preload.c は getenv の非 NULL (0 や空文字列でも有効)、stub.go は空文字列以外の任意の値 (0 でも有効) でトレースを有効にする。また stub.go による --remote-dns-listen のトレース出力には触れていない。
    - 根拠: internal/remotedns/assets/preload.c:81,85; internal/remotedns/stub.go:67,167
    - 提案: アダプターでは値が設定されていれば (0 や空文字列でも)、DNS サーバーでは空文字列以外であれば有効になり、無効にするには変数を未設定にする必要があること、また DNS サーバーの問い合わせも記録されることを明記する。
    - 照合: 一部妥当。DNS サーバー (--remote-dns-listen) も、backscratcher 自身の環境変数に応じて問い合わせと応答を標準エラーに記録するが、文書はアダプターの記録しか説明していない点は事実である。=1 を設定する案内自体は正しく、値の判定の細部を文書に書く必要は小さい。コードでは空文字列の扱いがアダプター (有効) と DNS サーバー (無効) で異なり、0 はどちらも有効になるため、判定をそろえるかはコード側の検討事項である。
    - 反映: 反映済み。--remote-dns-listen の DNS サーバーの記録とその形を加えた。空の値の扱いは既存のコミットで記載済み (日英)。
- `doc06-05` 不明瞭、重要度 低、500 行、英語版 500 行 (`doc06-10`)
    - 問題: 検証済みの範囲に「手動永続規則の片付け」とあるが、現在の手動設定手順 (254〜275 行目) は揮発性キーを作成する手順であり永続規則は作らないため、何の規則を指すのか分かりにくい。
    - 根拠: docs/ja/remote-dns.md:254-275; internal/remotedns/osconfig_windows.go:118
    - 提案: Add-DnsClientNrptRule などで手動追加した永続規則 (コメントが backscratcher-remote-dns) の片付けであることを明記する。
    - 照合: 妥当。現在の手動手順は揮発性の規則だけを作るため、「手動永続規則」が指すものは文書から分からない。片付けの対象はコメントが backscratcher-remote-dns だけの規則で、永続か揮発性かは判定しない。提案のとおりコメントの条件を書けばよく、osconfig_windows.go:115-116 のコメント (persistent rules from the manual procedure) も現在の手順と合わないため、合わせて直すとよい。
    - 反映: 反映済み。Add-DnsClientNrptRule で手動で追加した、コメントが backscratcher-remote-dns だけの永続規則と明記した (日英)。

### docs/ja/ssh-password.md

- `doc09-07` 誤り、重要度 中、263 行、英語版 261 行 (`doc09-08`)
    - 問題: 経路プロキシのパスワード ファイルが他者の読み取りを許し、ssh-pass の条件がそれより厳しいと記載しているが、実装ではどちらも同じ ownerdir.OpenPrivate を使い、他者の読み取りも拒否する。docs/ja/ssh-proxy.md:176-177 の記述とも矛盾する。
    - 根拠: internal/routeproxy/passwordfile.go:22, internal/sshpass/store.go:143, docs/ja/ssh-proxy.md:176-177
    - 提案: 経路プロキシのパスワード ファイルと同じ条件 (ownerdir.OpenPrivate による本人限定の検査) である旨に修正する。
    - 照合: 妥当。どちらのパスワード ファイルも `ownerdir.OpenPrivate` で検査し、他者の読み取りも拒否するため、「他者の読み取りを許す」「より厳しい」は誤りです。ファイルの条件は同じで、`ssh-pass` は加えて保存先のディレクトリも `ownerdir.Verify` で検査する、と書くのが正確です。
    - 反映: 反映済み。ファイルの条件は経路プロキシと同じで、ssh-pass はディレクトリも確認すると書きました。

### docs/ja/tools.md

- `doc01a-01` 誤り、重要度 中、108 行、英語版 108 行 (`doc01a-17`)
    - 問題: 出力の上限表の fs_read 行は常に truncated: true と next_offset / next_line を返すかのように記述しているが、実際には max_lines 到達時や UTF-8 で max_bytes 省略時に上限で止まった場合は truncated: false になり、base64 モードは truncated を設定せず、tail_lines は eof: true で next_offset も next_line も返さない。同文書 961 行目の説明とも矛盾している。
    - 根拠: internal/tools/files_read.go:242, internal/tools/files_read.go:265, internal/tools/files_read.go:469, internal/tools/files_read.go:564, internal/tools/files_read.go:598, docs/ja/tools.md:961
    - 提案: 上限超過時の動作をモード別に書き分け、max_lines 到達や UTF-8 の max_bytes 省略読み取りでは truncated: false のまま next_line / next_offset で続きを判定すること、tail_lines は古い行を除いて truncated: true・eof: true となり次回位置を返さないことを明記する。
    - 照合: 妥当。`max_lines` での停止と、UTF-8 で `max_bytes` を省略した読み取りの上限での停止は `truncated: false` のまま `next_line` / `next_offset` を返し、`base64` は `truncated` を設定せず、`tail_lines` は続きの位置を返しません。提案の方向は正しく、詳しい条件は同じ文書の 953 行目と 960、961、970 行目にあるため、表では要約と「続きは `eof` で判断する」ことを書けば足ります。
    - 反映: 反映済み。上限の表の fs_read を、eof で続きを判断すること、truncated の条件、tail_lines の扱いに分けて書いた。
- `doc01a-02` 食い違い、重要度 中、111 行、英語版 111 行 (`doc01a-18`)
    - 問題: 出力の上限表の fs_diff 行が max_bytes の単位を「差分の文字数」と記述しているが、実装は UTF-8 のバイト長で制限しており、英語版 (docs/en/tools.md:111) も Diff bytes と記述している。
    - 根拠: docs/en/tools.md:111, internal/tools/diff.go:46, internal/tools/diff.go:131, internal/tools/diff.go:342
    - 提案: 「差分の文字数」を「差分のバイト数」に修正する。
    - 照合: 妥当。上限は Go の文字列の `Len()` (UTF-8 のバイト数) で比べており、文字数ではありません。提案のとおり「差分のバイト数」に直します。英語版は Diff bytes で正しいため、直すのは日本語版だけです。
    - 反映: 反映済み。日本語版の「差分の文字数」を「差分のバイト数」に直した (英語版は元から正しい)。
- `doc01a-03` 誤り、重要度 低、111 行、英語版 112 行 (`doc01a-19`)
    - 問題: fs_diff はハンクの境界で打ち切ると記述しているが、最初の 1 ハンク自体が上限を超える場合はハンクの途中を行単位で打ち切る。
    - 根拠: internal/tools/diff.go:340, internal/tools/diff.go:342, internal/tools/diff.go:347
    - 提案: 通常はハンク境界で打ち切り、先頭ハンクだけで上限を超える場合は行境界で打ち切る旨を補足する。
    - 照合: 妥当
    - 反映: 反映済み。最初のハンクだけで上限を超える場合は行の境界で打ち切ることを、日英の上限の表に加えた。
- `doc01a-04` 不明瞭、重要度 中、112 行、英語版 113 行 (`doc01a-20`)
    - 問題: 「既定 32 MiB、上限 64 MiB。超えるとエラー」と「truncated: true と続きの行 next_line_start を返す」が併記されており、展開サイズが max_decompressed_bytes を超えたときにエラーになるのか truncated になるのかが紛らわしい。実際には引数 max_decompressed_bytes が 64 MiB を超えると入力エラーとなり、展開量が max_decompressed_bytes に達した場合は tail_lines 指定時のみエラー、通常時は truncated: true と warning・next_line_start を返す (ただし next_line_start を渡しても同じ展開上限で止まる)。
    - 根拠: internal/tools/archive.go:469, internal/tools/archive.go:671, internal/tools/archive.go:672, internal/tools/archive.go:674, internal/tools/archive.go:675, internal/tools/archive.go:676, internal/tools/archive.go:677
    - 提案: 引数の上限超過が入力エラーであることと、展開量の上限到達時は tail_lines でエラー、通常時は truncated: true と warning を返し、続きを読むには max_decompressed_bytes の引き上げ (最大 64 MiB) が必要であることを区別して記述する。
    - 照合: 妥当
    - 反映: 反映済み。引数の上限のエラーと、展開量の上限で止まったときの動作 (warning、tail_lines のエラー、値を増やす必要) を分けた。
- `doc01a-05` 不明瞭、重要度 低、113 行、英語版 115 行 (`doc01a-21`)
    - 問題: 「save_to 使用時は上限なし」とだけ書かれているため、save_to 指定時は max_bytes の上限検査も無効になると誤解する恐れがある。実際には bodyLimits が save_to の有無にかかわらず max_bytes > 出力上限を入力エラーとして拒否する。
    - 根拠: internal/tools/net_http.go:49, internal/tools/net_http.go:183, internal/tools/net_http.go:560
    - 提案: save_to 使用時は保存する本文サイズに上限がないが、max_bytes 引数に上限を超える値を指定した場合は入力エラーになることを補足する。
    - 照合: 採用しない。`save_to` でも `max_bytes` の範囲を検査するのは事実ですが、表のこの行はレスポンス本文の大きさの上限を述べており、`save_to` の本文に上限がないことは正しい記述です。`max_bytes` が上限を超えるとエラーになることは、1784 行目に `save_to` の条件を付けずに書いてあります。
- `doc01a-06` 説明不足、重要度 低、115 行、英語版 119 行 (`doc01a-22`)
    - 問題: log_query の上限超過時の動作として「古いログ項目から除外し truncated: true にする」のみ記載されており、除外された古い項目を読むための next_cursor が返されることが省略されている。
    - 根拠: internal/tools/admin.go:373, internal/tools/admin.go:374
    - 提案: 古いログ項目が除外された場合、残る場合は next_cursor を cursor に渡して古い側を続けて取得できることを記載する。
    - 照合: 一部妥当。表の行に `next_cursor` がないことは事実で、100 行目が「続きの取得方法は次の表のとおり」としているため、表に補う価値はあります。ただし、除外した項目を `next_cursor` で読めることは、2289、2290 行目の「log_query の続きの取得」に書いてあり、文書全体での欠落ではありません。
    - 反映: 反映済み。上限の表の log_query に next_cursor で続きを読めることを加えた。
- `doc01a-07` 誤り、重要度 低、119 行
    - 問題: この行にまとめられた全ツールの上限の単位が「出力全体と、引数で指定した最大件数」となっているが、reg_read、net_list_listeners、net_list_interfaces、disk_list、job_list には最大件数を指定する引数がなく (実装はいずれも itemCap = 0)、出力全体の上限のみで打ち切る。
    - 根拠: internal/tools/registry_windows.go:180, internal/tools/net_system.go:75, internal/tools/net_system.go:176, internal/tools/admin.go:552, internal/tools/exec.go:777
    - 提案: 最大件数引数を持つツールと持たないツールで表現を分けるか、「(該当するツールでは) 引数で指定した最大件数」のように条件を添える。
    - 照合: 妥当。`reg_read`、`net_list_listeners`、`net_list_interfaces`、`disk_list`、`job_list` は件数の上限に 0 (なし) を渡しており、最大件数の引数もありません。提案のように条件を添えれば正しくなります。英語版の 119 行目も同じ記述のため、合わせて直します。
    - 反映: 反映済み。件数の引数がない 5 つのツールを明記した。
- `doc01a-08` 誤り、重要度 中、557 行、英語版 556 行 (`doc01a-23`)
    - 問題: 疑似端末で子孫プロセスが端末を開き続けた場合の待機時間が「最大 2 秒」と記載されているが、実装は drainWait (2 秒) + time.Second で最大 3 秒待ってから端末を閉じている。
    - 根拠: internal/jobs/jobs.go:33, internal/jobs/jobs.go:379
    - 提案: 「最大 3 秒待ってから端末を閉じます」に修正する (実装側が 2 秒を意図しているならコード側を修正する)。
    - 照合: 妥当
    - 反映: 反映済み。疑似端末を閉じるまでの待ち時間を最大 3 秒に直した。
- `doc01a-09` 説明不足、重要度 中、574 行、英語版 574 行 (`doc01a-25`)
    - 問題: job_read の until 引数は wait_sec > 0 の指定が必須であり省略または 0 では入力エラーになること、および idle_ms と同時指定した場合は idle_ms が無視されることが書かれていない。
    - 根拠: internal/tools/exec.go:519, internal/tools/exec.go:603
    - 提案: wait_sec > 0 が必須であることと、idle_ms と併用すると until が優先され idle_ms は効かないことを引数表に明記する。
    - 照合: 妥当
    - 反映: 反映済み。until に wait_sec が必要なことを加え、idle_ms との優先は idle_ms の行に書いた。
- `doc01a-10` 説明不足、重要度 中、575 行、英語版 573 行 (`doc01a-24`)
    - 問題: job_read の idle_ms 引数も wait_sec > 0 の指定が必須であり、省略または 0 では入力エラー (idle_ms requires wait_sec > 0) になることが書かれていない。
    - 根拠: internal/tools/exec.go:521
    - 提案: wait_sec > 0 が必須であることと、until と同時指定した場合は until が優先されることを明記する。
    - 照合: 妥当。`wait_sec` が 0 または省略のときに `idle_ms` を指定すると入力エラーになり、`job_read` の節にその記載はありません。`until` も同じ条件でエラーになるため、574 行目の `until` にも書きます。`until` を同時に指定すると `idle_ms` が使われないことも、コードのとおりです。
    - 反映: 反映済み。idle_ms に wait_sec が必要なことと、until と同時なら until だけを使うことを加えた。
- `doc01a-11` 誤り、重要度 中、585 行、英語版 584 行 (`doc01a-26`)
    - 問題: pty ジョブでは既定で until の照合も整形後テキストに対して行うと無条件に記述しているが、実装は waitForOutput に strip && !in.Screen を渡しており、screen: true のときは制御シーケンスを除去しない生出力に対して until を照合する。
    - 根拠: internal/tools/exec.go:544
    - 提案: screen: true 指定時は制御シーケンスを除去しない出力に対して until を照合し、待機も制御シーケンスの変化に反応する例外を明記する。
    - 照合: 妥当。`waitForOutput` に `strip && !in.Screen` を渡すため、`screen: true` では `until` を制御シーケンスを除去しない出力と照合します。画面は制御シーケンスでも変わるため、という理由がコードのコメントにあり、意図した動作です。586 行目の「`raw` を指定しない場合は整形後の増減で判断する」も `screen: true` では当てはまらないため、合わせて直します。
    - 反映: 反映済み。screen: true では、until の照合と待機の判断を整形前の出力で行うことを加えた。
- `doc01a-12` 誤り、重要度 中、961 行、英語版 960 行 (`doc01a-27`)
    - 問題: max_bytes を省略した読み取りでは上限で止まっても truncated は false であると記述しているが、実装は out.Truncated = full (err == transform.ErrShortDst) としており、UTF-8 以外の文字コードで復号後の UTF-8 バイト長が --max-output を超えた場合は max_bytes 省略時でも truncated: true になる。
    - 根拠: internal/tools/files_read.go:564, internal/textenc/textenc.go:69, internal/textenc/textenc.go:71
    - 提案: 「UTF-8 で上限バイト数に達した場合などは truncated が false」とし、非 UTF-8 の復号で出力が --max-output に収まりきらなかった場合は truncated が true になる旨を補足する。
    - 照合: 妥当。`max_bytes` を省略すると `--max-output` と同じバイト数を読んで復号するため、Shift_JIS などで UTF-8 に変換した結果が上限を超えると `truncated: true` になります。提案のとおり、変換後の大きさが上限を超えた場合の例外を補います。この場合も `next_offset` から続きを読めます。
    - 反映: 反映済み。UTF-8 に変換した結果が出力の上限を超えると truncated が true になる例外を加えた。
- `doc01a-13` 説明不足、重要度 中、970 行、英語版 969 行 (`doc01a-28`)
    - 問題: fs_read の tail_lines は末尾からの逆向き走査に 32 MiB の上限 (tailScanCap) があり、超えると走査を打ち切って truncated: true を返し、停止位置から 1 MiB 以内に改行がない場合は先頭行が行の途中から始まる可能性がある点が書かれていない。
    - 根拠: internal/tools/files_read.go:308, internal/tools/files_read.go:336, internal/tools/files_read.go:376, internal/tools/files_read.go:381, internal/tools/files_read.go:385
    - 提案: 逆向き走査が末尾から最大 32 MiB までであること、上限到達時は truncated: true となり先頭行が行途中になり得ることを追記する。
    - 照合: 妥当。逆向きの走査は 32 MiB で止まり、`truncated: true` になりますが、文書に記載はありません。提案に加えて、この場合は返る行が `tail_lines` より少なくなることも書くとよいです。先頭の行が途中から始まるのは、停止位置から 1 MiB 以内に改行がない場合だけです。
    - 反映: 反映済み。逆向きの走査が約 32 MiB までであることと、そのときの行数、truncated、先頭の行の扱いを加えた。
- `doc01a-14` 誤り、重要度 低、1110 行、英語版 1109 行 (`doc01a-29`)
    - 問題: fs_edit の不一致時ヒントについて「行前後の空白を除けば一致する行」と記述しているが、実装の trimLines は strings.Fields で行内の連続空白も単一スペースに畳み込んで比較する。
    - 根拠: internal/tools/edit.go:314, internal/tools/edit.go:317
    - 提案: 「行前後の空白と行内の連続空白の違いを除けば一致する行」のように実際の照合規則に合わせて修正する。
    - 照合: 妥当。`trimLines` は `strings.Fields` で分けて 1 つの空白でつなぐため、行の前後だけでなく行内の連続する空白の違いも無視します。提案の表現で正しくなります。
    - 反映: 反映済み。行の中の連続する空白の違いも無視することを加えた。
- `doc01a-15` 誤り、重要度 低、1200 行、英語版 1199 行 (`doc01a-30`)
    - 問題: fs_copy はファイルのパーミッションを引き継ぐと記述しているが、Unix でコピー先を作成する際に Chmod を呼ばないため、実際にはプロセスの umask が適用された権限になる (fs_write の atomic: true が Chmod で元権限を復元するのとは異なる)。
    - 根拠: internal/tools/fsops.go:452, internal/tools/fsops.go:483, internal/tools/fsops.go:490, internal/tools/atomic.go:55, internal/tools/atomic.go:56
    - 提案: Unix ではコピー先のパーミッションから umask の分が除かれることを明記する (厳密に引き継ぐのが仕様なら実装を修正する)。
    - 照合: 妥当
    - 反映: 反映済み (動作の変更に含む)。fs_copy が umask によらず権限を設定する動作に変わり、文書も更新済みのため変更していない。
- `doc01a-16` 誤り、重要度 中、1357 行、英語版 1356 行 (`doc01a-31`)
    - 問題: max_decompressed_bytes を超える項目はそこまでを返して truncated: true にすると無条件に記述しているが、tail_lines 指定時はエラーを返す。また通常時に next_line_start が設定されても、次回呼び出しは先頭から展開し直して同じバイト位置で止まるため、max_decompressed_bytes を引き上げない限り続きを読めない点が書かれていない。
    - 根拠: internal/tools/archive.go:671, internal/tools/archive.go:672, internal/tools/archive.go:674, internal/tools/archive.go:675, internal/tools/archive.go:676, internal/tools/archive.go:677
    - 提案: tail_lines 指定時はエラーになることと、通常時に展開上限で止まった場合は next_line_start だけでは先へ進めず max_decompressed_bytes を引き上げる (最大 64 MiB) 必要があることを明記する。
    - 照合: 妥当。`tail_lines` では展開の上限を超えるとエラーになり、それ以外では `max_decompressed_bytes` を引き上げない限り `next_line_start` から先を読めません (1334 行目に、`tail_lines` では項目の全体が収まる必要があるとだけあります)。コード側にも疑いがあり、上限が行の途中に来ると、途中までの行を 1 行として返し、`next_line_start` をその次の行にします。そのため、上限を上げて `next_line_start` から続けると、その行の残りが欠けます (期待は、途中の行の番号を返すこと)。
    - 反映: 反映済み。tail_lines ではエラーになることと、同じ max_decompressed_bytes では先へ進めないことを加えた (行の途中の番号は更新済み)。
- `doc01b-01` 不明瞭、重要度 低、1431 行、英語版 1430 行 (`doc01b-02`)
    - 問題: before と after が context より優先されるとあるが、実装では 0 より大きい値を指定したときだけ context を上書きする。before: 0 や after: 0 を渡しても context は 0 にならない。
    - 根拠: internal/tools/search_grep.go:148, internal/tools/search_grep.go:149
    - 提案: 「0 より大きいとき context より優先」と条件を明記する。
    - 照合: 採用しない。before と after は 0 より大きいときだけ context を上書きしますが、同じ文書の「引数の範囲」に「0 は省略と同じ」とあり、例外の一覧に before と after は含まれないため、既に説明されています。入力スキーマの説明にも overrides context when > 0 とあります。表に「0 は省略と同じ」と補うことは任意の改善です。
- `doc01b-03` 誤り、重要度 低、1456 行、英語版 1455 行 (`doc01b-04`)
    - 問題: 1 MiB を超える行を先頭 1 MiB だけで照合して残りを破棄し long_line_files に数える挙動は、multiline が false の行単位検索だけのものである。multiline: true ではファイル全体を io.ReadAll で読み込むため、この制限と計上は適用されない。
    - 根拠: internal/tools/search_grep.go:596, internal/tools/search_grep.go:607
    - 提案: multiline が false のとき (通常検索時) に限られる旨を明記する。
    - 照合: 妥当。1 MiB で切って long_line_files に数えるのは行単位の検索 (nextLine) だけで、multiline: true はファイル全体を読んで照合し、longLine を呼びません。提案どおり multiline でない場合に限ると書き、出力の表の long_line_files (1450 行) も合わせます。
    - 反映: 反映済み。1 MiB の制限と long_line_files が multiline には当てはまらないことを、本文と出力の表に加えた。
- `doc01b-05` 誤り、重要度 中、1468 行、英語版 1467 行 (`doc01b-06`)
    - 問題: max_matches、offset、cursor を除く引数が前回と違うとエラーになるとあるが、grepSum のハッシュ対象に group_by_file が含まれておらず、続きの呼び出しで group_by_file を変更してもエラーにならない。
    - 根拠: internal/tools/grep_cursor.go:37, internal/tools/search_grep.go:364
    - 提案: 例外に group_by_file を追加するか、実装の grepSum に in.GroupByFile を含めて仕様と一致させる。
    - 照合: 妥当。grepSum は group_by_file を含まないため、続きの呼び出しで変えてもエラーになりません。group_by_file は同じ一致を最後にまとめ直すだけで、続きの位置には影響しないので、文書の例外に group_by_file を加える修正で足ります。grepSum に含めてエラーにする方法もあり、どちらにするかは選択です。
    - 反映: 反映済み。続きの呼び出しで変えてもよい引数に group_by_file を加えた。
- `doc01b-07` 不明瞭、重要度 低、1514 行、英語版 1511 行 (`doc01b-08`)
    - 問題: type の file が通常ファイルのみなのか非ディレクトリ全般なのか不明である。実装では !de.IsDir() で判定するため、シンボリック リンクなどディレクトリ以外の項目も含まれる。
    - 根拠: internal/tools/search_find.go:18, internal/tools/search_find.go:123
    - 提案: jsonschema の記述に合わせて、file はシンボリック リンク等を含むディレクトリ以外の項目であることを明記する。
    - 照合: 妥当。type: file はディレクトリでない項目すべて (シンボリック リンク、FIFO などを含む) を返し、入力スキーマにはその説明がありますが、文書の search_find の節にはありません。details の entries の type は file、dir、symlink、other を区別するため、絞り込みの file と意味が違うことも分かる書き方にします。
    - 反映: 反映済み。type の file がディレクトリ以外のすべてで、entries の file とは範囲が違うことを書いた。
- `doc01b-09` 誤り、重要度 低、1597 行、英語版 1594 行 (`doc01b-10`)
    - 問題: max_bytes でハンクの境界で打ち切るとあるが、実装では先頭ハンク自体が上限を超える場合に行の境界で打ち切る (1 行も入らない場合はハンクを出力しない)。
    - 根拠: internal/tools/diff.go:341
    - 提案: 原則としてハンクの境界で打ち切り、最初のハンクが上限を超える場合は行の境界で打ち切る旨を記載する。
    - 照合: 妥当。最初のハンクが上限を超える場合は行の境界で打ち切ります。提案は正しく、同じ説明がある 111 行、入力スキーマの max_bytes、help の files.md も合わせます。なお、1 行も入らないときも hunks は 1 になり、先頭の 2 行 (--- と +++) は上限を超えても返すため、max_bytes が極端に小さいと「diff のハンク数」「最大バイト数」という説明と合いません。
    - 反映: 反映済み。truncated の説明に、行の境界で打ち切る場合を加えた (hunks と max_bytes は更新済み)。
- `doc01b-11` 誤り、重要度 低、1600 行、英語版 1597 行 (`doc01b-12`)
    - 問題: NUL バイトを含むファイルをバイナリとして拒否するとあるが、実装では先頭 8000 バイトだけを検査し、UTF-16 など ASCII 非互換の文字コードや UTF-16 BOM 付きは拒否しない。
    - 根拠: internal/tools/diff.go:112
    - 提案: search_grep と同様に「先頭 8000 バイトに NUL バイトを含むファイル (UTF-16 BOM 付きや UTF-16 指定時を除く)」と正確に記載する。
    - 照合: 妥当。NUL を調べるのは先頭 8000 バイトだけで、UTF-16 と判断したファイルは拒否しません。提案の例外には、charset が auto のとき BOM がなくても内容から UTF-16 と判定した場合も加えます (search_grep の 1455 行の例外にも同じ不足があります)。
    - 反映: 反映済み。NUL の検査が先頭 8000 バイトであることと UTF-16 の例外を書き、search_grep の例外も合わせた。
- `doc01b-13` 誤り、重要度 中、1643 行、英語版 1639 行 (`doc01b-14`)
    - 問題: パスワードを最大 3 回分 FIFO に書き込んでおくと書かれているが、実際の実装は FIFO に事前保存しない。goroutine が読み手の open を待って 1 行ずつ (最大 3 回、毎回 FIFO を置き換えながら) 渡す設計になっている。
    - 根拠: internal/askpass/askpass_unix.go:107, internal/askpass/askpass_unix.go:173
    - 提案: カーネルのパイプ バッファにパスワードを残さず、読み手が開いたときに goroutine が 1 行ずつ最大 3 回渡す (次回用に FIFO を置き換える) 実装に記述を合わせる。
    - 照合: 妥当。パスワードは事前に書き込まず、読み手が FIFO を開くたびに 1 行ずつ、最大 3 回渡します。運用ガイドの 267 行は正しく書いてあり、この行と食い違っています。FIFO の置き換えは内部の実装なので、文書では「sudo が問い合わせるたびに 1 行ずつ渡す (最大 3 回)」で足ります。
    - 反映: 反映済み。パスワードを事前に書き込まず、問い合わせのたびに 1 行ずつ渡すと直した。
- `doc01b-15` 誤り、重要度 中、1645 行、英語版 1641 行 (`doc01b-16`)
    - 問題: ヘルパーが 1 行返した直後の終了と読める書き方になっているが、実際には execSudo の defer cleanup() により proc.Run 完了時 (タイムアウトやキャンセル時の elevatedKill を含めコマンド終了後) に FIFO と一時ディレクトリを削除する。
    - 根拠: internal/tools/system.go:65
    - 提案: 「コマンドの実行終了後 (タイムアウト・キャンセル時の終了処理を含む) に FIFO と一時ディレクトリを削除します」と主語とタイミングを明確にする。
    - 照合: 妥当。FIFO と一時ディレクトリは execSudo の defer cleanup() で、proc.Run が終わった後 (タイムアウトと取り消しの終了処理を含む) に削除します。日本語は「終了後」の主語があいまいで、英語の immediately afterward はヘルパーの直後と読めて誤りです。提案は正しい内容です。
    - 反映: 反映済み。FIFO と一時ディレクトリを、コマンドの終了後に削除すると直した。
- `doc01b-17` 食い違い、重要度 低、1910 行、英語版 1906 行 (`doc01b-18`)
    - 問題: 引数表では「tls: true で」と限定しているが、直後の本文と実装では https:// の宛先がある場合にも tls: true なしで指定できる。同じ表の ca_cert の表現とも食い違っている。
    - 根拠: internal/tools/net_check.go:106, internal/tools/net_check.go:112
    - 提案: ca_cert と同様に「TLS を使う場合に」に統一する。
    - 照合: 妥当。https:// の宛先があれば tls: true なしでも client_cert と client_key を使えます。表の条件は直後の 1917 行と実装に合わないため、ca_cert と同じ「TLS を使う場合に」にします。
    - 反映: 反映済み。client_cert と client_key の条件を「TLS を使う場合に」に直した。
- `doc01b-19` 食い違い、重要度 低、1911 行、英語版 1907 行 (`doc01b-20`)
    - 問題: 引数表では「tls: true で」と限定しているが、直後の本文と実装では https:// の宛先がある場合にも tls: true なしで指定できる。
    - 根拠: internal/tools/net_check.go:106, internal/tools/net_check.go:112
    - 提案: ca_cert と同様に「TLS を使う場合に」に統一する。
    - 照合: 妥当。https:// の宛先があれば tls: true なしでも server_name を使えます。doc01b-17 と同じ修正を一緒に行います。
    - 反映: 反映済み。server_name の条件を「TLS を使う場合に」に直した。
- `doc01b-21` 不明瞭、重要度 低、1995 行、英語版 1989 行 (`doc01b-22`)
    - 問題: pid が空になるとあるが、Listener.PID は omitempty 付きの int であり、JSON 上では空文字や 0 ではなくキー自体が省略される。note 側の文面にも「pid empty」とあるため厳密には誤解を招きやすい。
    - 根拠: internal/tools/net_system.go:28, internal/tools/listen_linux.go:66
    - 提案: JSON 上で pid が省略される旨に言い換える (必要なら listen_linux.go の note 文言も合わせる)。
    - 照合: 妥当。所有者が分からない場合、pid と process は omitempty のため JSON の項目ごと省略されます。「pid と process を省略し」と書きます。note の文 (pid empty) は listen_linux.go と net_conn_linux.go の両方にあり、変える場合は両方を合わせますが、必須ではありません。
    - 反映: 反映済み。pid と process を省略すると直し、Windows の process も同じ表現にした。
- `doc01b-23` 説明不足、重要度 低、2060 行、英語版 2054 行 (`doc01b-24`)
    - 問題: Windows で ipconfig /all を解析する parseIpconfigDNS は英語の見出し (DNS Servers、DNS Suffix Search List) のみに対応しており、日本語など英語以外の Windows では dns_servers と search_domains が空になるが、この制限が記載されていない。
    - 根拠: internal/tools/net_config.go:210, internal/tools/net_config.go:237
    - 提案: 制限または net_get_config の本文に、Windows の ipconfig /all 解析が英語表示の見出しのみ対応する旨を追記する。
    - 照合: 妥当。parseIpconfigDNS は英語の見出しだけに一致し、英語以外の表示の Windows では、ipconfig が成功しても dns_servers と search_domains が空で、note も付きません。この制限は net_get_config の節にも制限の節にもありません。制限に書くほか、表示言語に依存しない取得に変える、または空のときに note を付ける、というコード側の対応も考えられます。
    - 反映: 反映済み (動作の変更に含む)。DNS の設定を GetAdaptersAddresses で取得する動作に変わり、表示言語の制限がなくなったため変更していない。
- `doc01b-25` 誤り、重要度 低、2520 行、英語版 2514 行 (`doc01b-26`)
    - 問題: systemd の next_run と last_run が常に RFC 3339 であると書かれているが、JSON 非対応の古い systemd で表出力を読む場合、タイム ゾーン略称がローカルと一致しなければ「2026-12-15 23:00:00 JST」のような元表記のまま返す。
    - 根拠: internal/tools/sched_systemd.go:84, internal/tools/sched_systemd.go:94
    - 提案: 表出力でタイム ゾーンがローカルと一致しない場合は元の表記を返す旨を補足する。
    - 照合: 妥当。表の出力を読む場合、タイム ゾーンの略称が backscratcher のローカルの略称と違うと、日時と略称を元の表記のまま返します。JSON の出力では常に RFC 3339 です。提案の補足は正しい内容です。
    - 反映: 反映済み。表の出力でタイム ゾーンの略称が違う時刻は、元の表記のまま返すことを加えた。
- `doc01b-27` 誤り、重要度 低、2589 行、英語版 2583 行 (`doc01b-28`)
    - 問題: 出力の上限の半分を超える値を切り詰めると一律に書いてあるが、バイナリ値は base64 後の大きさを上限の半分に収めるため、実際には上限の半分の 3/4 (つまり上限の 3/8) のバイト数で切り詰めている。
    - 根拠: internal/tools/registry_windows.go:125, internal/tools/registry_windows.go:158
    - 提案: バイナリ値は base64 符号化前のバイト列で、出力の上限の半分の 3/4 (上限の 3/8) で切り詰めることを明記する。
    - 照合: 妥当。バイナリの値は、元のバイト数が limit / 4 * 3 (limit は出力の上限の半分) を超えると切り詰めるため、出力の上限の約 3/8 が境目です。「バイナリは、base64 にした後の長さが出力の上限の半分に収まるように、元のバイト列 (上限の約 3/8) で切り詰める」と書くと理由も伝わります。
    - 反映: 反映済み。バイナリの切り詰めの境目 (約 3/8) と、REG_MULTI_SZ の最初の文字列が上限を超える場合を書いた。

### docs/ja/user-guide.md

- `doc03-01` 説明不足、重要度 中、115 行、英語版 115 行 (`doc03-02`)
    - 問題: 切断時に片付ける内容として remote-dns の UNIX ドメイン ソケットとアダプター用一時ディレクトリの削除だけが書かれており、--remote-dns-listen の DNS サーバー停止 (t.stub.close()) と --remote-dns-configure による OS 名前解決設定の復元 (t.undo()) が記載されていない。Windows や musl Linux ではソケットとアダプターを使わないため、切断時に復元されることが分からない。
    - 根拠: internal/remotedns/target.go:349-372
    - 提案: `--remote-dns-listen` のループバック DNS サーバーの停止と、`--remote-dns-configure` で変更した OS の名前解決設定 (`/etc/resolv.conf` や NRPT 規則・経路) の復元も切断時の片付け対象として追記する。
    - 照合: 妥当
    - 反映: 反映済み。DNS サーバーの停止と OS の名前解決の設定の復元を、切断時の片付けに加えました。
- `doc03-03` 食い違い、重要度 低、266 行
    - 問題: 英語版には `DefaultShell` の格納先としてレジストリ キー `HKLM\SOFTWARE\OpenSSH` が明記されているが、正本である日本語版には記載がない。
    - 根拠: docs/en/user-guide.md:266; .agents/skills/backscratcher-connect/scripts/detect.sh:35
    - 提案: 正本である日本語版にもレジストリ キー `HKLM\SOFTWARE\OpenSSH` を追記し、日英の記述を一致させる。
    - 照合: 妥当。英語版の 266 行目にはレジストリ キー `HKLM\SOFTWARE\OpenSSH` があり、日本語版の同じ行にはありません。日本語版が正本で英語版はその写しとする規則に合わないため、提案のとおり日本語版に加えます。
    - 反映: 反映済み。日本語版にレジストリ キー HKLM\SOFTWARE\OpenSSH を加えました (英語版は記載済み)。
- `doc03-04` 不明瞭、重要度 中、276 行、英語版 276 行 (`doc03-05`)
    - 問題: 新しい版のバイナリを `fs_write` (`content_encoding: base64` と `offset`) で転送するとだけ案内しているが、`offset` 指定は既存ファイルを切り詰めない (`flag &^= os.O_TRUNC`) ため、既存ファイルより小さい版を書くと古い末尾が残り、`sha256` も応答から省略される。
    - 根拠: internal/tools/files_write.go:28,152-161,229-236; internal/tools/help/transfer.md:60
    - 提案: `internal/tools/help/transfer.md` と同様に、分割送信の先頭は `offset` なしの `mode: "overwrite"`、後続は `mode: "append"` とし、`offset` は再開や部分更新に使う旨と、末尾の残存を防ぐため `fs_manifest` や `expect_sha256` で検証する旨を案内する。
    - 照合: 一部妥当。`offset` を指定した書き込みが切り詰めず、`sha256` も返さないことは事実で、ヘルプの `transfer.md` の手順 (先頭は `offset` なしの `overwrite`、後続は `append`) とも違います。ただし、この手順は転送した後に `exec_run` で置き換えるもので、古い末尾が残るのは転送先の名前に大きいファイルが既にある場合だけです。また、この動作は `tools.md` の 1026、1064 行目に書いてあります。手順をヘルプに揃え、置き換える前に SHA-256 を照合すると書けば足ります。
    - 反映: 反映済み。fs_write の手順をヘルプに揃え、置き換える前の SHA-256 の照合を加えました。
- `doc03-06` 誤り、重要度 低、602 行、英語版 602 行 (`doc03-07`)
    - 問題: 直前の「変更の例」表に `fs_mkdir` を含めたうえで、変更を伴うツールには `destructiveHint` 注釈が付与されていると一括で説明しているが、`fs_mkdir` と `env_clear` は `additive(true)` を使用しており `DestructiveHint` は `false` である。
    - 根拠: internal/tools/files.go:66-70; internal/tools/env.go:87-91; internal/tools/tools.go:373-378
    - 提案: `fs_mkdir` や `env_clear` など追加・解除系のツールは `destructiveHint: false` であることに触れ、既存データや状態を変更・削除するツールに `destructiveHint: true` が付与されると正確に書く。
    - 照合: 妥当。`fs_mkdir` と `env_clear` は `destructiveHint: false` で、直前の表に `fs_mkdir` があるため、602 行目の文は正確ではありません。該当するのはこの 2 つだけなので、「`fs_mkdir` と `env_clear` を除く」と書き、`tools.md` の「ツールの注釈」へリンクすれば足ります。`operations.md` の 306 行目も同じ書き方です (`fs_mkdir` の例外は 318 行目にあります)。
    - 反映: 反映済み。fs_mkdir と env_clear を除くと書き、ツールの注釈へリンクしました。bridge の forward_open も destructiveHint: false のため、対象を「接続先の変更を伴うツール」としました。
- `doc03-08` 不明瞭、重要度 中、662 行、英語版 662 行 (`doc03-09`)
    - 問題: `fs_write` の `content_encoding: base64` と `offset` による分割転送を案内しているが、既存ファイルより小さい内容を `offset: 0` から書き直すと切り詰めが行われず古い末尾が残り、`offset` 指定時は `sha256` も返らない点が抜けている。
    - 根拠: internal/tools/files_write.go:28,152-161,229-236; internal/tools/help/transfer.md:60
    - 提案: `internal/tools/help/transfer.md` に合わせて、新規・上書きの初回チャンクは `offset` なしの `mode: "overwrite"`、後続は `mode: "append"` とし、`offset` は中断時の再開や部分更新に限定して使う旨と、完了後に `fs_manifest` 等でハッシュを照合する旨を明記する。
    - 照合: 妥当。既存の大きいファイルへ `offset` で書くと古い末尾が残り、`sha256` も返りません。その場合は `fs_stat` の `size` も書き込んだ量を示さないため、この文の再開の方法も成り立ちません。提案のとおり、ヘルプの `transfer.md` の手順に揃え、`size` からの再開は先頭を `offset` なしの `overwrite` で書いた場合に限ると書きます。
    - 反映: 反映済み。分割転送の手順をヘルプに揃え、offset の用途、再開の条件、最後の照合を書きました。
- `doc03-10` 誤り、重要度 高、805 行、英語版 805 行 (`doc03-11`)
    - 問題: `transfer_push` と `transfer_pull` がツール一覧にない原因として、接続先で `files` グループが非公開になっている場合に `bridge` 起動時にエラー出力されるように書かれているが、実際の条件は `fs_manifest` と `fs_read` の両方が有効であること (`files` グループ全体の無効化だけではない) であり、どちらか一方が無効だと `bridge` はツール一覧から省くのではなくエラー (`errNoTransfer`) を返して起動自体を停止する。稼働中に両ツールがない場合は `--no-transfer` が原因になり得る。
    - 根拠: internal/bridge/transfer.go:74,77-84; internal/bridge/bridge.go:311,608-611; docs/ja/client.md:101
    - 提案: `bridge` を使わずに登録している場合または `bridge` に `--no-transfer` を付けている場合がツール一覧にない原因であること、接続先で `fs_manifest` または `fs_read` が無効な場合は `bridge` が起動に失敗してエラーを返すことを区別して記載する。
    - 照合: 妥当 (ただし、`files` グループを非公開にすると起動時にエラーになる点は、いまの記述のとおり。重要度は中が適切)
    - 反映: 反映済み。一覧にない原因を bridge の未使用と --no-transfer とし、fs_manifest または fs_read が無効なら bridge が起動時に終了することを書き分けました。
- `doc03-12` 古い記述、重要度 中、830 行、英語版 830 行 (`doc03-13`)
    - 問題: `probe.sh` の `--args-b64` による値伝達の検証対象を「直接接続と中継 1 台の入れ子」として S1〜S5 だけ列挙しているが、`ssh-e2e.test.sh` は中継 2 台の入れ子経路 (S6 `bash -> zsh -> zsh`、S7 `dash -> dash -> dash`) も検証している。
    - 根拠: .agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh:14-15,451,453
    - 提案: 検証対象と方法と環境に中継 2 台の入れ子 (`bash → zsh → zsh`、`dash → dash → dash`) を反映する。
    - 照合: 妥当。`ssh-e2e.test.sh` は中継 2 台の S6 (bash → zsh → zsh) と S7 (dash → dash → dash) も確かめ、CI の `skills` ジョブで動きます。`reference.md` の 587 行目には中継 2 台が検証済と書いてあるため、830 行目の対象と方法の両方を提案のとおり合わせます。
    - 反映: 反映済み。中継 2 台の経路 (S6、S7) を対象と環境に加えました。
- `doc03-14` 誤り、重要度 中、832 行、英語版 832 行 (`doc03-15`)
    - 問題: 「中継 2 台以上の経路」が未検証と記載されているが、`ssh-e2e.test.sh` は中継 2 台の入れ子経路 (S6 `bash -> zsh -> zsh` と S7 `dash -> dash -> dash`) を検証している。
    - 根拠: .agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh:14-15,451,453
    - 提案: 未検証の対象を「中継 3 台以上の経路」などに修正し、中継 2 台の検証済み内容と矛盾しないようにする。
    - 照合: 妥当。中継 2 台の経路は `ssh-e2e.test.sh` の S6 と S7 が確かめており、`reference.md` の 587 行目 (検証済) と 607 行目 (3 台以上は未検証) に矛盾します。提案のとおり「中継 3 台以上の経路」に直し、doc03-12 と同時に変更します。
    - 反映: 反映済み。未検証の対象を中継 3 台以上の経路に直しました。

### docs/ja/vscode-remote-ssh.md

- `doc06-11` 不明瞭、重要度 低、195 行、英語版 192 行 (`doc06-18`)
    - 問題: remote-dns を使わない理由を「VS Code Server が LD_PRELOAD を除くため」とだけ書いているが、そもそも start.sh は内側の sshd の SetEnv に LD_PRELOAD や BACKSCRATCHER_DNS_* を渡さないため sshd の環境初期化時点で届かない。また remote-dns.md には LD_PRELOAD を使わない --remote-dns-configure (root による /etc/resolv.conf 書き換え) も存在する (glibc 接続先では未検証)。
    - 根拠: .agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/start.sh:54-59; docs/ja/remote-dns.md:133-141
    - 提案: 内側の sshd の SetEnv が DNS アダプターの環境変数を渡さないことと VS Code Server が LD_PRELOAD を除くことの両方を書き、/etc/resolv.conf 書き換え方式は対象外または未検証であることも添える。
    - 照合: 一部妥当。start.sh の SetEnv が渡すのは印、プロキシ、版の固定だけで、LD_PRELOAD と BACKSCRATCHER_DNS_* は渡さないため、理由の記述が不足している点は事実である。VS Code Server が LD_PRELOAD を除くという記述は誤りではなく、/etc/resolv.conf の方式が glibc 接続先で未検証であることは、リンク先の remote-dns.md に記載がある。SetEnv で渡さないことを理由に加えれば足りる。
    - 反映: 反映済み。start.sh が DNS アダプターの環境変数を渡さないことを理由に加えた (日英)。
- `doc06-12` 誤り、重要度 中、240 行、英語版 238 行 (`doc06-20`)
    - 問題: スキルのプロセスが使う Stable-* にラッパーのない版があれば必ず警告し終了コード 1 を返すように書かれているが、status.sh は cli=none のときのみ常に警告し、cli=unwrapped のときは start.sh --commit による pin ($c = $pin) と一致しなければ警告する。
    - 根拠: .agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/status.sh:57-58
    - 提案: CLI がない場合 (cli=none) に警告することと、CLI があるがラッパーでない場合は start.sh --commit の pin と一致しないときに警告することを区別して書く。
    - 照合: 妥当。status.sh は、ラッパーのない版について、CLI がなければ常に警告し、CLI があれば start.sh --commit の pin と一致しない場合だけ警告する。241 行目と同じ条件分岐のため、2 項目を「CLI がない」と「CLI がラッパーではなく、--commit でも固定されていない」に書き分けるとよい。英語版の対応する行は 238 ではなく 237 である。
    - 反映: 反映済み。CLI のない版の条件に書き直した (日英)。
- `doc06-13` 誤り、重要度 中、241 行、英語版 237 行 (`doc06-19`)
    - 問題: スキルのプロセスが使う版の code-&lt;COMMIT> が place.sh のラッパーでない場合に必ず警告するように書かれているが、status.sh は start.sh --commit の pin と一致する場合 ($c = $pin) は警告しない。
    - 根拠: .agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/status.sh:58
    - 提案: 「place.sh のラッパーではなく、start.sh --commit でも固定されていない」のように pin 一致の例外を明記する。
    - 照合: 妥当。CLI がラッパーでなくても、commit が start.sh --commit の pin と一致すれば status.sh は警告しない。提案のとおり例外を書くとよい。英語版の対応する行は 237 ではなく 238 である。
    - 反映: 反映済み。start.sh --commit で固定した版は警告しないことを書いた (日英)。
- `doc06-14` 誤り、重要度 中、294 行、英語版 291 行 (`doc06-21`)
    - 問題: coding-agents.md の手順で ~/.local/bin/copilot に配置すると書かれているが、coding-agents.md は ~/.local/share/backscratcher-coding-agents/&lt;CLI>/&lt;version>/ のような専用ディレクトリに配置し PATH を変えず絶対パスで実行する手順であり、~/.local/bin/copilot の記載はない。
    - 根拠: docs/ja/coding-agents.md:71-72
    - 提案: coding-agents.md を参照しつつ、VS Code の copilot-shim より PATH で先に見つかる ~/.local/bin/copilot に配置またはリンクする必要があることは本書の要件として明記し、coding-agents.md 自体がその配置先を指定しているようには書かない。
    - 照合: 妥当
    - 反映: 反映済み。~/.local/bin/copilot への配置かリンクを、coding-agents.md の手順とは別の手順として書いた (日英)。
- `doc06-15` 誤り、重要度 中、341 行、英語版 338 行 (`doc06-22`)
    - 問題: 表ではラッパーのない版を印のあるプロセスが使う場合に必ず警告するように書かれているが、status.sh は start.sh --commit の pin と一致する場合 ($c = $pin、CLI がある場合) は警告しない。
    - 根拠: .agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/status.sh:57-58,81
    - 提案: 印のあるプロセスが使い、かつ start.sh --commit の pin と一致しない (または CLI がない) 場合だけ警告すると修正する。
    - 照合: 妥当。印のあるプロセスが使うラッパーのない版でも、CLI があり start.sh --commit の pin と一致すれば警告しない。「だけ警告する」は必要条件とも読めるが、pin の例外は書かれていないため、提案のとおり補うか 240-241 行目の条件へリンクするとよい。
    - 反映: 反映済み。表の警告の条件に、CLI の有無と --commit の固定を加えた (日英)。
- `doc06-16` 不明瞭、重要度 低、353 行、英語版 350 行 (`doc06-23`)
    - 問題: 検証済みの範囲の冒頭に「SSH の標準入出力 (ssh -T) を経由する接続は、この確認に含みません」とあるが、396 行目の行では ssh -T 経由での手順全体の検証が記載されている。冒頭が個別の環境指定がない行の基準環境であることを明示していないため矛盾して見える。
    - 根拠: docs/ja/vscode-remote-ssh.md:396
    - 提案: 冒頭の箇条書きが「個別の環境を書いていない行の基準環境」である旨を明記し、VS Code 本体を ssh -T 経由で接続する確認は未実施であることと区別して書く。
    - 照合: 一部妥当。396 行目は、別の環境で ssh -T を経由して検証したことと、VS Code の代わりに ssh で接続したことを明記しているため、冒頭と矛盾はしない。ただし、冒頭の環境がどの行に当たるかは書かれていないため、「個別の環境を書いていない行の環境」と明記する価値はある。VS Code 本体を ssh -T 経由で接続する確認が未実施かどうかは文書から確定できないため、提案のその部分は事実を確かめずに書かない。
    - 反映: 反映済み。冒頭の環境が、環境を書いていない行のものであることを書いた (日英)。
- `doc06-17` 不明瞭、重要度 低、402 行、英語版 399 行 (`doc06-24`)
    - 問題: 未検証の行の「方法と環境」欄に「macOS 環境での動作」とだけ書かれており、AGENTS.md のテンプレート (なし / 未確認の範囲) と合わず、何が未実施なのか曖昧になっている。
    - 根拠: AGENTS.md:44
    - 提案: 「なし」または「なし (macOS 実機で未確認)」のように表現を統一する。
    - 照合: 採用しない。AGENTS.md と開発ガイドのひな形は、未検証の行に「なし」または「未確認の範囲」を書くことを認めており、「macOS 環境での動作」は未確認の範囲に当たる。状態も未検証と明記されており、読者を誤らせないため、表記の好みの範囲である。

### docs/README.md

- `mdx01-18` 食い違い、重要度 低、17 行
    - 問題: 英語表の client.md の説明に、docs/ja/client.md が定義している profile と register が抜けている。
    - 根拠: docs/ja/client.md:6; docs/ja/client.md:14-15
    - 提案: docs/ja/client.md に合わせて profile と register を追記する。
    - 照合: 妥当。client.md は `profile` と `register` も定義していますが、この行の列挙にありません。提案どおり追記し、README.md と docs/README.md の日英 4 か所を同時に直します。
    - 反映: 反映済み。docs/README.md の英語の表に profile と register を加えた。
- `mdx01-19` 食い違い、重要度 低、45 行
    - 問題: 日本語表の client.md の説明に、docs/ja/client.md が定義している profile と register が抜けている。
    - 根拠: docs/ja/client.md:6; docs/ja/client.md:14-15
    - 提案: docs/ja/client.md に合わせて profile と register を追記する。
    - 照合: 妥当。client.md は `profile` と `register` も定義していますが、この行の列挙にありません。提案どおり追記し、README.md と docs/README.md の日英 4 か所を同時に直します。
    - 反映: 反映済み。docs/README.md の日本語の表に profile と register を加えた。

### internal/audit/audit.go

- `src01-02` 古い記述、重要度 中、1 行
    - 問題: パッケージコメントがターゲット上の操作記録のみと説明しているが、実際には OpenLocal と DefaultLocalFile によりローカルの bridge / session の操作も記録する。
    - 根拠: internal/audit/audit.go:107-145; internal/bridge/audit.go:37; internal/session/cmd.go:355
    - 提案: "on the target and, via OpenLocal, for local bridge and session operations" など、ローカル監査ログにも使われることを記載する。
    - 照合: 妥当。audit パッケージは OpenLocal と DefaultLocalFile で、接続元の bridge と session の操作も記録するため、on the target だけでは不足です。提案は正しい内容です。
    - 反映: 反映済み。OpenLocal による bridge と session の記録を加えました。
- `src01-03` 不明瞭、重要度 低、82 行
    - 問題: "older than keepDays" は現在日から keepDays 暦日より古いファイルを削除すると読めるが、prune の実装は今日以外でログが存在する直近 keepDays 日分を残し、それ以前の日のファイルを削除する。
    - 根拠: internal/audit/audit.go:29-30,443-444,471-480
    - 提案: prune のコメントに合わせ、"retains the keepDays most recent days before today" のように記述する。
    - 照合: 妥当。prune は暦日の差ではなく、今日を除いてログ ファイルがある日のうち新しい 5 日分を残します。提案の文でも暦日と読めるため、"keeps the files of the keepDays most recent days before today that have files" のように、ファイルがある日を数えることを明記します。
    - 反映: 反映済み。今日より前で、ファイルがある日のうち新しい keepDays 日分を残すと書きました。
- `src01-04` 誤り、重要度 低、122 行
    - 問題: Windows で LOCALAPPDATA が空のときは switch を抜けて os.UserHomeDir() 配下の .local/state/backscratcher/bridge-audit.log を返すが、コメントにはそのフォールバックが記載されていない。
    - 根拠: internal/audit/audit.go:127-143
    - 提案: Windows で LOCALAPPDATA が未設定のときは ~/.local/state へフォールバックする旨をコメントに追記する。
    - 照合: 妥当。Windows で LOCALAPPDATA が空のときは switch を抜け、ホームの .local/state/backscratcher/bridge-audit.log を返しますが、コメントにありません。提案は正しい内容です。config.go の defaultLogFile のコメントにも、同じ代替の説明がありません。
    - 反映: 反映済み。LOCALAPPDATA がないときの代替のパスを、audit.go と config.go の両方に書きました。
- `src01-05` 誤り、重要度 中、284 行
    - 問題: コメントは string キーもマスクすると書いているが、slog.Attr の v.Key も、キー/値ペアを構成する文字列キー（i+1 &lt; len(attrs) のときの v）もマスクされない。マスクされるのは末尾に値なしで残った単独の文字列だけである。
    - 根拠: internal/audit/audit.go:289-297
    - 提案: コメントを "masks the values of slog key/value pairs and slog.Attr items (and a trailing unpaired string)" に合わせるか、キーもマスクする意図なら実装を修正する。
    - 照合: 妥当。キーと値の組のキーと slog.Attr のキーはマスクせず、マスクするのは値と、末尾に残った組にならない文字列だけです。確認した Event の呼び出し元のキーはコード内の固定の文字列なので、実装ではなくコメントを直します。
    - 反映: 反映済み。マスクするのは値と、末尾に残った値のない文字列で、キーはマスクしないと直しました。

### internal/bridge/bridge_test.go

- `tst01-03` 誤り、重要度 中、218 行
    - 問題: 転送のデータ フレーム サイズ xfer.ChunkBytes は 1 MiB ではなく 256 KiB (256 * 1024) であるため、2&lt;&lt;20+12345 バイトは 1 MiB チャンク 3 個ではなく 256 KiB チャンク 9 個にまたがる。
    - 根拠: internal/transfer/proto.go:43, internal/transfer/client.go:325, internal/transfer/target.go:403
    - 提案: 現在の xfer.ChunkBytes (256 KiB) に合わせてコメントを修正する (例: spans nine 256 KiB chunks)。
    - 照合: 妥当。転送のデータ フレームは push も pull も ChunkBytes (256 KiB) で、2 MiB + 12345 バイトは 9 個になる。1 MiB は受信側の上限 maxDataFrame の値で、送る大きさではない。修正案は正しい。
    - 反映: 反映済み。256 KiB のチャンク 9 個にまたがる、に直した。
- `tst01-04` 誤り、重要度 中、374 行
    - 問題: transfer_pull が MCP ツールの fs_manifest を呼び出し、ターゲットが bridge からの呼び出しを MaxOutputBytes から除外していると書かれているが (375 行目へ継続)、実際のコードは転送プロトコルの OpManifest ストリーム (t.client.Manifest) を使用し、Target.manifest は出力サイズ上限なしで frameEntry をストリーム送信する。
    - 根拠: internal/bridge/transfer.go:387, internal/transfer/proto.go:29, internal/transfer/target.go:252
    - 提案: transfer_pull が転送プロトコルの manifest 操作でツリーをストリーム取得するため、ターゲットの MaxOutputBytes の影響を受けない旨にコメントを書き換える。
    - 照合: 妥当。transfer_pull は fs_manifest ツールではなく転送プロトコルの manifest を使い、internal/transfer は MaxOutputBytes を参照しない。bridge からの呼び出しを除外する処理ではなく、経路そのものに上限がないため、修正案は正しい。テストの検査内容は名前のとおりで問題ない。
    - 反映: 反映済み。転送プロトコルの manifest を使い、出力の上限が適用されない、に直した。
- `tst01-05` 誤り、重要度 中、389 行
    - 問題: transfer_pull が fs_manifest に exclude_dirs: [] を渡していると書かれているが、実際には t.client.Manifest に ExcludeDirs を設定せず (nil) に呼び出しており、転送プロトコルの仕様でディレクトリは既定で除外されない。
    - 根拠: internal/bridge/transfer.go:387, internal/transfer/proto.go:78, internal/transfer/proto.go:81, internal/transfer/target.go:318
    - 提案: transfer_pull は転送プロトコルの manifest 操作で ExcludeDirs を指定せず、既定では .git などのディレクトリが除外されない旨にコメントを修正する。
    - 照合: 妥当。transfer_pull は ExcludeDirs を渡さず、転送プロトコルの manifest は既定でどのディレクトリも除外しない。.git を既定で除外するのは別の fs_manifest ツールなので、修正案は正しい。
    - 反映: 反映済み。転送プロトコルの manifest が既定でディレクトリを除外しない、に直した。

### internal/bridge/bridge.go

- `src01-06` 古い記述、重要度 低、4 行
    - 問題: パッケージコメントが中継対象をツール・リソース・進捗・キャンセル・elicitation・ログに限り、追加ツールも transfer_push と transfer_pull しか挙げていない。実際にはプロンプト・リソーステンプレート・補完も中継し、proxy_*・dns_status・forward_* の各ツールも追加する。
    - 根拠: internal/bridge/bridge.go:580-605; internal/bridge/features.go:12-54; internal/bridge/dns.go:13-14; internal/bridge/forward.go:34-54; internal/bridge/proxy.go:13-29
    - 提案: プロンプト・リソーステンプレート・補完の中継と、プロキシ・remote-dns・ポートフォワードのツール追加もパッケージコメントに含める。
    - 照合: 妥当。bridge はプロンプト、リソース テンプレート、補完も中継し、オプションに応じて proxy、remote-dns、ポート フォワードのツールも加えます。提案は正しく、これらのツールはオプションで有効にした場合だけであることも書きます。
    - 反映: 反映済み。中継の対象と、オプションで加わるツールを補った。
- `src01-07` 誤り、重要度 低、132 行
    - 問題: 再接続時の既定トランスポートは Command(Options.Command)（detached=false）ではなく commandTransport(command, true)（制御端末を切り離して起動）であり、コメントが実際の呼び出しと一致していない。
    - 根拠: internal/bridge/reconnect.go:201-204; internal/bridge/process.go:23-28
    - 提案: "When nil, commandTransport(Options.Command, true) is used" のように実際の関数と detached 動作を説明する。
    - 照合: 採用しない。コメントは次の行で「制御端末なしで起動し直す」と説明しており、commandTransport(command, true) の動作と一致します。commandTransport は Command に detached を加えたものなので、読み手を誤らせません。
- `src01-08` 誤り、重要度 中、565 行
    - 問題: r.newRemoteClient().Connect 時点で ToolListChangedHandler と LoggingMessageHandler が登録され、607 行の setTargetLogLevel が Open 完了前にログ通知を有効化するため、「ツール呼び出し前はリモート通知が来ない」という前提は成り立たない。さらに relayTools（585 行）と toolsFetched（590 行）の間で tools/list_changed が届くと、toolsFetched が古いツール一覧を最新として記録しうる。
    - 根拠: internal/bridge/bridge.go:585-607,759
    - 提案: 通知が来ないという記述を見直し、tools/list_changed が relayTools と toolsFetched の間に届く競合を避ける設計または正確な前提説明に改める。
    - 照合: 一部妥当。通知のハンドラーは接続の時点で有効で、remote-dns の障害のようにツールの呼び出しと関係なく送る通知もあるため、「ツール呼び出し前に通知は来ない」は保証されません (Open 中のログは、接続元のセッションがないため破棄されます)。relayTools と toolsFetched の間に tools/list_changed が届くと古い一覧を最新と記録する順序はコード上ありますが、現在の接続先はツールを起動時にだけ登録するため、実際には起きません。コードを直すなら、refreshTools と同じく toolsMu を一覧の取得から記録まで保持します。
    - 反映: 反映済み。通知が接続の時点から届きうることと、ローカルの接続前のログは破棄することに直した (競合は既存のコミットで修正済み)。
- `src01-09` 古い記述、重要度 低、732 行
    - 問題: コメントが参照している引数名 o が実際の仮引数名 channelOpt と一致していない。
    - 根拠: internal/bridge/bridge.go:733
    - 提案: "registers it on o" を "registers it on channelOpt" に修正する。
    - 照合: 妥当。仮引数の名前は channelOpt で、o は存在しません。提案どおりに直します。
    - 反映: 反映済み。引数名を channelOpt に直した。

### internal/bridge/transfer_push.go

- `src01-10` 不明瞭、重要度 低、327 行
    - 問題: 部分ファイルのサイズと更新時刻を保持して使うように読めるが、sendFile が resume から使用するのは resume.Size のみで、ModTime には常にローカルファイルの f.modTime を送っている。
    - 根拠: internal/bridge/transfer_push.go:329-336,375-380
    - 提案: "keeps the partial file entry (used for its resume offset) only if its contents..." のように実際の用途に合わせて記述する。
    - 照合: 妥当。resumablePart は部分ファイルの項目全体を返し、呼び出し元が使うのは Size (再開の位置と ResumedBytes) だけで、更新時刻はローカルのファイルの値を送ります。"returns the partial file's entry, whose size is the resume offset, only if ..." のように直します。
    - 反映: 反映済み。部分ファイルの項目を返し、サイズを再開の位置に使う、に直した。

### internal/channel/channel.go

- `src01-11` 誤り、重要度 中、12 行
    - 問題: 片側だけ有効にした場合に起動が失敗する機能として HTTP proxy しか挙げていないが、remote_dns（--remote-dns）を片側だけ有効にした場合も双方の起動が失敗する。
    - 根拠: internal/channel/hello.go:34,51-59; internal/channel/negotiation.go:167-172
    - 提案: "an HTTP proxy or remote DNS enabled on one side only" のように remote DNS も明記する。
    - 照合: 妥当。match は、remote DNS を接続先だけで有効にした場合も、HTTP プロキシと同じくエラーにします。提案どおり remote DNS を加えます。
    - 反映: 反映済み。remote DNS を加えました。

### internal/channel/compress.go

- `src02-01` 参照切れ、重要度 低、10 行
    - 問題: docs/ja/development.md 内の実際の見出しは「チャネルの圧縮と量の数え方」であり、「チャネルの圧縮」という見出しは存在しない。
    - 根拠: docs/ja/development.md:675
    - 提案: 参照先の見出し名を "チャネルの圧縮と量の数え方" に更新する。
    - 照合: 妥当。docs/ja/development.md の該当の見出しは「チャネルの圧縮と量の数え方」で、「チャネルの圧縮」だけの見出しはない (似た見出しに「チャネルの圧縮の計測」がある)。修正案は正しい。
    - 反映: 反映済み。見出しの名前を「チャネルの圧縮と量の数え方」に直しました。

### internal/channel/connection.go

- `src02-02` 誤り、重要度 低、148 行
    - 問題: NotAllowed() bool を実装するのは policy の Control 関数が返す notAllowedError だけではなく、--deny-unresolved や --proxy-deny-unresolved で宛先名を解決できないときに UnresolvedDenyError が返す unresolvedError も実装している。
    - 根拠: internal/policy/hosts.go:452-461
    - 提案: policy の Control 関数による接続拒否に加え、UnresolvedDenyError による名前未解決時の拒否にも使われる旨を追記する。
    - 照合: 妥当。UnresolvedDenyError の unresolvedError も NotAllowed を実装し、bridge の --proxy-deny-unresolved では接続の前に返されて DialCode に届く。接続先の --deny-unresolved のエラーは net_request_http が返すもので、DialCode の呼び出し元 3 か所は通らないため、追記では --proxy-deny-unresolved だけを挙げるのがよい。
    - 反映: 反映済み。--proxy-deny-unresolved による、名前を解決できないときの拒否を加えました。

### internal/channel/control_test.go

- `tst01-06` 誤り、重要度 中、167 行
    - 問題: データ フレーム サイズが 16 KiB と書かれているが、frameSize は 32 KiB (32 * 1024) であり、直後の 168 行目も frameSize で割っている。
    - 根拠: internal/channel/protocol.go:17, internal/channel/control_test.go:168
    - 提案: (16 KiB) を (32 KiB) に修正する。
    - 照合: 妥当。データ フレームの最大のペイロードは frameSize = 32 KiB で、次の行の計算も frameSize を使う。16 KiB を 32 KiB に直す修正案は正しい。
    - 反映: 反映済み。16 KiB を 32 KiB に直しました。

### internal/channel/flight.go

- `src02-03` 不明瞭、重要度 低、15 行
    - 問題: 先頭コメントでは ACK 対象をフレーム単位と説明しているが、flightAdd のコメントでは message と書かれており、分割された MCP_PART や制御フレーム・データフレームも 1 件ずつ数える実装と食い違って誤解を招く。
    - 根拠: internal/channel/flight.go:8-11, internal/channel/channel.go:406-409
    - 提案: a message を a frame (ACK・ping・pong 以外) に変更し、先頭コメントの用語に揃える。
    - 照合: 妥当。flightAdd は write から ACK、ping、pong 以外のフレームごとに 1 回呼ばれ、MCP メッセージの単位ではない。a frame に変える修正案は正しい。
    - 反映: 反映済み。message を frame (ACK、ping、pong 以外) に直しました。
- `src02-04` 不明瞭、重要度 低、24 行
    - 問題: flightAck のコメントでも数えている単位を messages と書いているが、実際は ACK・ping・pong 以外のフレーム数であり、MCP メッセージ数ではない。
    - 根拠: internal/channel/flight.go:8-11, internal/channel/channel.go:577-579
    - 提案: messages を frames に変更し、先頭コメントの用語に揃える。
    - 照合: 妥当。ACK の値は ACK、ping、pong を除いて読んだフレームの数で、MCP メッセージの数ではない。frames に変える修正案は正しい。
    - 反映: 反映済み。messages を frames に直し、channel.go のフィールドの説明もそろえました。

### internal/channel/options.go

- `src02-05` 誤り、重要度 中、14 行
    - 問題: Meter 未指定時に各書き込みを 1 単位および 1 ステップの進捗として数えるという記述は現在の実装と異なる。実際には write がフレームの回線バイト数 (wireSize) を c.sent[class] に加算し、c.writing は書き込み開始時に現在時刻を入れて完了時に 0 へ戻すだけで進捗完了時刻を記録しない。
    - 根拠: internal/channel/channel.go:407-419, internal/channel/channel.go:436-447
    - 提案: Meter が nil のときはフレームの回線バイト数で公平な分配を行い、書き込み停滞監視は書き込み開始時刻・ゲート待機開始時刻・ACK 受信時刻だけで判定する旨に修正する。
    - 照合: 一部妥当。「1 単位」は誤りで、Meter がなくても wireSize のバイト数を加算する。「1 ステップの進捗」はほぼ正しく、書き込みごとに開始時刻が更新されるため停滞の計測はフレームごとにやり直しになる。Meter がないときは回線のバイト数で配分し、1 回の書き込みの途中の進捗は見えない、と書けば足りる。
    - 反映: 反映済み。Meter がないときは回線のバイト数で配分し、1 回の書き込みの途中の進捗は見えないと書きました。

### internal/channel/protocol.go

- `src02-06` 古い記述、重要度 低、163 行
    - 問題: v3 の open_result はストリーム ID を 16 バイトのヘッダーに持ち、Error と Reason がともに空のときは wire.go:228 の分岐によって JSON ペイロード自体を省略する。omitempty によってストリーム ID だけのフレームと同一になるという説明は現在のエンコード処理と合わない。
    - 根拠: internal/channel/wire.go:228-231
    - 提案: Error と Reason が空の open_result はペイロードを持たないヘッダーのみのフレームとして送信されることを正確に記述する。
    - 照合: 一部妥当。注記のない成功の open_result がヘッダーだけのフレームになるという結果は正しい。誤りは理由で、omitempty ではなく newFrame が Error と Reason がともに空のときに JSON のペイロードを省く。修正では理由を newFrame の分岐に直す。
    - 反映: 反映済み。注記のない成功の結果は、newFrame がペイロードを省いて送ると書きました。

### internal/channel/relay.go

- `src02-07` 食い違い、重要度 低、221 行
    - 問題: 同じファイル内の EndReason (162 行) は context.Canceled もこの側で閉じられた扱い ("") にするが、abortive (223〜224 行) は os.ErrDeadlineExceeded・net.ErrClosed・io.ErrClosedPipe のみを除外し、context.Canceled を切断 (true) と判定する。
    - 根拠: internal/channel/relay.go:162, internal/channel/relay.go:223-224
    - 提案: abortive でも context.Canceled を除外して EndReason と揃えるか、差異が意図的であれば理由をコメントに明記する。
    - 照合: 一部妥当。EndReason は context.Canceled をこの側の終了とし、abortive は切断とみなすので、2 つの関数の判定が違うことは事実。ただし abortive の呼び出し元は Relay だけで、そこで読み書きするストリームと TCP/TLS 接続が context.Canceled を返す経路は見つからず、実害は確認できない。そろえるならコメントではなく abortive に context.Canceled の除外を足す。
    - 反映: 反映済み (動作の変更に含む)。abortive が context.Canceled を除外するようになり、コメントも合っています。

### internal/channel/status.go

- `src02-08` 古い記述、重要度 低、11 行
    - 問題: 共有先の状態ツールとして proxy_status と forward_status のみ挙げているが、dns_status (internal/remotedns/resolver.go) も ReasonLimit・EventHead・Recent・PageInput・NewEventHead・Snapshot・Peer を共有している。
    - 根拠: internal/remotedns/resolver.go:33, internal/remotedns/resolver.go:47, internal/remotedns/resolver.go:63, internal/remotedns/resolver.go:160
    - 提案: 対象ツールの一覧に dns_status を追加する。
    - 照合: 妥当。dns_status も EventHead、Recent、PageInput、Snapshot、Peer、ReasonLimit を使っているが、共有先の列挙にない。dns_status を足す修正案は正しい。
    - 反映: 反映済み。dns_status を加えました。

### internal/channel/stream.go

- `src02-09` 食い違い、重要度 低、130 行
    - 問題: コメントでは相手の close が CodeAborted を運んだことを示すとしているが、handleClose (557 行) は s.aborted = f.Error != "" と判定しており、CodeAborted 以外の非空エラーコードでも true になる。
    - 根拠: internal/channel/stream.go:557, internal/channel/protocol.go:103-106
    - 提案: コメントを「相手の close が非空の Error を運んだ」に合わせるか、handleClose で f.Error == CodeAborted を判定するよう揃える。
    - 照合: 妥当。handleClose は Error が空でなければ aborted を true にする。現在の送信側は空か CodeAborted しか送らないので動作の差はなく、handleClose のコメント (エラーを運ぶ close なら ErrAborted) とも合うため、コードではなくフィールドのコメントを直すのがよい。
    - 反映: 反映済み。相手の close がエラーを運んだことを示す、と直しました。

### internal/channel/wire.go

- `src02-10` 誤り、重要度 低、129 行
    - 問題: bufio.Writer のバッファーは ioBufferSize (64 KiB) で分割しきい値 splitSize も 64 KiB のため、65,521〜65,536 バイトのペイロードを持つ非分割 frameMCP は 16 バイトのヘッダー書き込み後に空き容量を超え、ヘッダーとペイロードが別の Write 呼び出しに分かれる。常に 1 フレームが 1 回の書き込みになるとは限らない。
    - 根拠: internal/channel/protocol.go:17, internal/channel/protocol.go:24, internal/channel/protocol.go:39, internal/channel/channel.go:158
    - 提案: ioBufferSize - frameHeaderSize 以下のフレームが 1 回の書き込みにまとまる旨に表現を改める (またはバッファーにヘッダー分の余裕を持たせる)。
    - 照合: 一部妥当。ペイロードが 65,521 から 65,536 バイトの分割されない MCP フレームは 64 KiB のバッファーに収まらず、2 回の書き込みになることは事実。ただし分かれる位置はヘッダーとペイロードの間ではなく、bufio.Writer が先頭 64 KiB (ヘッダーとペイロードの大部分) を書き、残りの最大 16 バイトを Flush で書く。コメントには、ヘッダーを含めて ioBufferSize 以下のフレームが 1 回の書き込みになると書けばよい。
    - 反映: 反映済み。ヘッダーを含めて ioBufferSize 以下のフレームが 1 回の書き込みになると書きました。

### internal/cli/args.go

- `src02-11` 古い記述、重要度 低、1 行
    - 問題: パッケージコメントは backscratcher call と backscratcher tools のみ挙げているが、同じパッケージに backscratcher completion と隠しコマンド __complete も実装されている。
    - 根拠: internal/cli/completion.go:58, internal/cli/completion.go:95
    - 提案: パッケージコメントに backscratcher completion (および補助コマンド __complete) を追記する。
    - 照合: 妥当。同じパッケージに Completion (backscratcher completion) と Complete (隠しコマンド __complete) があり、パッケージ コメントにない。修正案は正しい。
    - 反映: 反映済み。パッケージの説明に completion と __complete を加えた。
- `src02-12` 不明瞭、重要度 低、228 行
    - 問題: コメントは JSON オブジェクトを読み込むとしか書かれていないが、242 行の (!ok && v != nil) によりファイルや標準入力の内容が JSON の null である場合はエラーにせず nil マップを返す。
    - 根拠: internal/cli/args.go:240-245
    - 提案: null を空の引数として許容する意図であればコメントに明記し、意図しないのであれば v != nil の例外を外してエラーにする。
    - 照合: 妥当。内容が JSON の null のとき、readArgsFile はエラーにせず nil の map を返し、引数なしと同じ扱いになる。コメント、エラー文、docs/ja はどれも JSON オブジェクトを求めており、テストに null の例はないため、許容が意図かは判断できない。意図ならコメントに書き、そうでなければ v != nil の条件を外す。
    - 反映: 反映済み (動作の変更に含む)。null をエラーにする変更がコミット済みで、コメントは正しい。

### internal/cli/cli.go

- `src02-13` 誤り、重要度 低、331 行
    - 問題: 実装では *usageError を exitUsage (2) として返す分岐 (338〜339 行) を最初に評価するが、コメントはツールエラー (1) と接続失敗 (4) のみ説明している。
    - 根拠: internal/cli/cli.go:335-343
    - 提案: *usageError は終了コード 2 (exitUsage) になる旨をコメントに追記する。
    - 照合: 妥当。report は最初に *usageError を判定して exitUsage を返し、findTool の未知のツールがこれに当たる。「それ以外は接続の失敗」は誤りなので、修正案のとおり終了コード 2 の場合を足す。
    - 反映: 反映済み。usageError (未知のツール) が使い方の誤りになることを加えた。

### internal/cli/completion.go

- `src02-14` 誤り、重要度 中、142 行
    - 問題: 除外コマンドの例に ssh と scp しか挙げておらず、175 行の passThrough に含まれる connect が抜けている。また routeproxy.Main は --help・help・-h を解釈して終了するため、「ヘルプを要求するとプログラムを実行してしまう」という説明は connect に当てはまらない。
    - 根拠: internal/cli/completion.go:175, internal/routeproxy/routeproxy.go:140, internal/routeproxy/routeproxy_test.go:500
    - 提案: 対象として ssh・scp・connect を列挙し、除外理由もコマンドごとの実態 (ssh/scp は外部プログラム実行、connect は FlagSet 形式でない独自ヘルプ) に合わせて書き直す。
    - 照合: 妥当。ヘルプを要求しないコマンドには connect も含まれ、connect --help は使い方を表示して終わるだけなので、「プログラムを実行してしまう」は当てはまらない。connect の使い方には helpOf が読む options: の見出しがなく、要求しても候補は得られない、という理由の書き分けが正しい。
    - 反映: 反映済み。ヘルプを要求しない理由を、ssh・scp と connect で書き分けた。
- `src02-15` 誤り、重要度 低、174 行
    - 問題: passThrough には connect も含まれているが、connect は別プログラムへ引数をそのまま渡すラッパーではなく、internal/routeproxy で HTTP CONNECT ProxyCommand を自己実装している。
    - 根拠: internal/cli/completion.go:175, internal/routeproxy/routeproxy.go:1-6, cmd/backscratcher/main.go:97-99
    - 提案: cmdline を使わず独自に引数を解析するコマンド群 (ssh・scp は外部コマンド呼び出し、connect は独自実装) であることを示すコメントに直す。
    - 照合: 妥当。connect は引数を別のプログラムに渡さず、routeproxy が自分で解析して HTTP CONNECT を行う。修正案の「cmdline を使わず」は不正確で、routeproxy も cmdline の IO、Usage、終了コードを使うため、「cmdline.Flags を使わず」とする。
    - 反映: 反映済み。cmdline.Flags を使わないコマンドの説明に直した。

### internal/clientproxy/gateway.go

- `src02-16` 不明瞭、重要度 低、66 行
    - 問題: GatewayOptions は 1 秒未満の正の IdleTimeout をそのまま保持する仕様 (CLI 経由では 1 秒以上または 0 のみだが NewGatewayWith は任意の正値を受け入れる) であるため、1 ミリ秒未満の正値を設定すると g.idle.Milliseconds() (260 行) が 0 に切り捨てられ、有効な値なのに「0 means it is disabled」と誤解を招く値になる。
    - 根拠: internal/clientproxy/gateway.go:108-111, internal/clientproxy/gateway.go:142-149, internal/clientproxy/gateway.go:260
    - 提案: NewGatewayWith で 1 ミリ秒未満の正値を拒否するか、コメントに 1 ミリ秒未満の正値は 0 に切り捨てられる制約を明記する。
    - 照合: 採用しない。1 ミリ秒未満の正の値が 0 に切り捨てられる計算は事実だが、製品で値を渡す経路は bridge だけで、1 秒未満の正の値は checkProxyIdleDuration が拒否する。実際の出力で 0 になるのは無効のときだけなので、コメントは読み手を誤らせない。
- `src02-17` 誤り、重要度 低、278 行
    - 問題: プレーン HTTP で Dial が返った時点に行うのは channel.OpenReason(c) の読み取り (target.go:525) であり、proxy_connect の監査記録は tr.RoundTrip(r) 完了後 (target.go:331・338・343) に書き込まれる。Dial 完了直後に記録されるのは CONNECT (target.go:191) のみ。
    - 根拠: internal/clientproxy/target.go:191, internal/clientproxy/target.go:331-343, internal/clientproxy/target.go:520-525
    - 提案: ターゲットが Dial の戻り時に OpenReason を読み取り、その値を proxy_connect の記録に使う旨に書き直す。
    - 照合: 妥当
    - 反映: 反映済み。接続先は Dial が戻ったときに注記を読み、proxy_connect の記録に使うと直しました。

### internal/clientproxy/idle_test.go

- `tst01-07` 不明瞭、重要度 低、277 行
    - 問題: floors 200ms to 1s は動詞 floor が通常「切り捨て」を意味するため、1 秒未満の正の値が最小値 1 秒に引き上げられる (secs &lt; 1 のとき 1 にする) 挙動と誤読されやすい。
    - 根拠: internal/channel/options.go:76, internal/channel/options.go:77
    - 提案: raises 200ms to the 1s minimum など、下限の 1 秒へ引き上げる動作が明確な表現に改める。
    - 照合: 採用しない (floor は下限の意味でも使い、表現の好みの範囲)

### internal/clientproxy/keepalive_test.go

- `tst01-08` 不明瞭、重要度 低、361 行
    - 問題: floors the target to 1s は動詞 floor が通常「切り捨て」を意味するため、300ms が最小値 1 秒に引き上げられる挙動が伝わりにくい。
    - 根拠: internal/channel/options.go:76, internal/channel/options.go:77
    - 提案: raises the target to the 1s minimum など、下限の 1 秒へ引き上げる動作が明確な表現に改める。
    - 照合: 採用しない (`tst01-07` と同じ)

### internal/forward/bridge.go

- `src03-01` 誤り、重要度 中、163 行
    - 問題: 常設転送は許可・拒否規則のどちらとも照合されないと述べていますが、open は常設ローカル転送を含むすべての KindForward・KindSOCKS 接続に m.denyLocal.CIDRSpecs() を送り、接続先 (target.go) がこれを強制します。
    - 根拠: internal/forward/bridge.go:195-198, internal/forward/bridge.go:477-478, internal/forward/target.go:106-109
    - 提案: 接続元 (bridge) では常設転送を照合しないことと、denyLocal に含まれる CIDR (--forward-local-deny-host の CIDR と --forward-local-deny-private) は接続先に送られて常設ローカル転送でも強制されることを明記する。
    - 照合: 妥当。open は常設ローカル転送でも denyLocal の CIDR を接続先へ送り、接続先が強制します。docs/ja/port-forward.md:88-89 と PinLocalPrivateDeny のコメントもその仕様で、NewManager のコメントだけが食い違います。bridge では照合しないことに加え、常設ローカル転送には CIDR の拒否規則だけが接続先で適用され、常設リモート転送には何も適用されない、と書くのが正確です。
    - 反映: 反映済み。常設ローカル転送には接続先が CIDR の拒否規則を適用し、常設リモート転送には制限がないと書きました。
- `src03-02` 誤り、重要度 低、207 行
    - 問題: 任意の転送または規則が指定されたかを返すと述べていますが、Enabled は m.forwards と m.Tools() (allowLocal と allowRemote のみ) しか確認しないため、拒否規則 (denyLocal・denyRemote・localDenyPrivate) だけを指定した場合は false を返します。
    - 根拠: internal/forward/bridge.go:208, internal/forward/bridge.go:211
    - 提案: 常設転送または許可規則 (--forward-local-allow-host / --forward-remote-allow-host) が指定されているかを返すように、実際の条件に合わせてコメントを書き換える。
    - 照合: 妥当。Enabled は常設転送と許可規則だけを見るため、拒否規則だけの指定では false です。拒否規則だけでは転送を作れない仕様 (docs/ja/port-forward.md:85) なので、コードではなくコメントを「常設転送または許可規則」に直します。
    - 反映: 反映済み。常設転送または許可規則があるかを返し、拒否規則だけでは有効にならないと直しました。
- `src03-03` 不明瞭、重要度 低、373 行
    - 問題: other ends と them の指す対象が不明確で、文法上 them が other ends (相手側) を指すように読めます。実際の処理は、m.ended() または f.isClosed() が真なら、同時期に相手側が閉じた場合でも理由を session_ended または forward_closed で上書きします。
    - 根拠: internal/forward/bridge.go:374-381, internal/channel/relay.go:69-72
    - 提案: 転送終了やセッション終了によるこちら側の切断を Relay は相手側の切断と区別できないため、その間に終わった接続も session_ended または forward_closed として記録する、という意味が明確な文に書き換える。
    - 照合: 一部妥当。other ends と them の指す対象があいまいなのは事実です (them は転送の終了とセッションの終了を指します)。ただし提案の「相手側の切断と区別できない」は不正確で、Relay はこちら側で閉じた接続に "" を返し、その原因 (転送の終了かセッションの終了か) を区別しません。「Relay は原因を区別できないためここで判定し、同じ時期に別の理由で終わった接続も session ended または forward closed として記録する」と書くのが正確です。
    - 反映: 反映済み。Relay は原因を区別しないためここで判定し、同じ時期の別の終了も同じ理由で記録すると書きました。
- `src03-04` 誤り、重要度 中、475 行
    - 問題: ホスト名の拒否規則は接続元で適用済みと無条件に述べていますが、serve は常設ローカル転送に対して m.denyLocal を照合しないため、ホスト名拒否規則が接続元で適用されるのは forward_open と SOCKS だけです。
    - 根拠: internal/forward/bridge.go:447-458, internal/forward/bridge.go:197-198, internal/forward/target.go:106-109
    - 提案: forward_open と SOCKS のホスト名拒否規則は接続元で適用済みであることと、常設ローカル転送は接続元で照合せず CIDR だけを送って接続先で強制することを明記する。
    - 照合: 妥当。serve は常設ローカル転送を照合せずに open を呼ぶため、ホスト名の拒否規則が接続元で適用済みなのは forward_open と SOCKS だけです。常設ローカル転送にはホスト名の拒否規則がどこでも適用されないことも書くと正確です (docs/ja/port-forward.md:88-89 の仕様どおり)。
    - 反映: 反映済み。接続元で適用済みなのは forward_open と SOCKS だけで、常設ローカル転送には CIDR だけが接続先で適用されると書きました。

### internal/forward/connections_test.go

- `tst02-01` 不明瞭、重要度 低、85 行
    - 問題: go back の戻り先が明示されておらず、アクティブ接続数が 0 に戻ることが読み取りにくい。
    - 根拠: internal/forward/connections_test.go:154-160 (len(st.Connections) == 0 && active == 0 && st.ActiveConnections == 0 を検証している)
    - 提案: // listed and the active connection count returns to zero. のように具体的に書く。
    - 照合: 妥当。テストは st.Connections が空で、ActiveConnections が 0 に戻ることを確かめており、「the active connections go back」だけでは戻り先が分からない。提案どおり the active connection count returns to zero とすればよい。
    - 反映: 反映済み。アクティブな接続の数が 0 に戻ると書きました。

### internal/forward/deny_test.go

- `tst02-02` 不明瞭、重要度 中、51 行
    - 問題: although '*' allows everything の逆接が前後の論理と合っておらず、なぜ拒否されないのか誤解を招く。
    - 根拠: internal/forward/deny_test.go:32-34,52-56 (allowLocal/allowRemote は "*"、denyLocal/denyRemote は 127.0.0.1:&lt;port+1> のみ拒否しており、"*" が全許可であることは拒否されないことと逆接にならない)
    - 提案: // Another port of the same host is not denied, so '*' allows it. のように論理に合う表現に直す。
    - 照合: 妥当。許可は "*"、拒否は port+1 だけなので、別のポートが通ることと「although '*' allows everything」は逆接にならない。逆接が合うのは、"*" でも拒否規則が優先される 39-50 行目の側である。提案の内容で正しい。
    - 反映: 反映済み。逆接をやめ、'*' により許可されると直しました。

### internal/forward/target.go

- `src03-05` 誤り、重要度 中、118 行
    - 問題: 実接続アドレスを --allow-host が拒否したときだけ denied になり、それ以外は failed になると述べていますが、dialDestination は接続先ポリシーの拒否規則 (--deny-private など) と接続元から渡された bridgeDeny.DenyControl() も適用し、これらも CodeNotAllowed 経由で denied になります。
    - 根拠: internal/forward/target.go:141-150, internal/policy/policy.go:647, internal/channel/connection.go:157-158, internal/channel/status.go:43-44
    - 提案: 接続先ポリシー (--allow-host や拒否規則) または接続元から渡された拒否 CIDR が実接続アドレスを拒否したときに denied、それ以外は failed と書き換える。
    - 照合: 妥当。接続時の検査は --allow-host のほか、接続先の --deny-private と、bridge から受け取った拒否 CIDR も行い、どれも CodeNotAllowed を経て denied になります。提案どおりで正しいです。
    - 反映: 反映済み。--deny-private と、bridge から受け取った CIDR による拒否を加えました。

### internal/jobs/jobs.go

- `src03-08` 食い違い、重要度 低、389 行
    - 問題: Windows で送る EOF シーケンスを Ctrl-Z のみと述べていますが、実際の pty.EOF は "\x1a\r" (Ctrl-Z に続けて CR) です。
    - 根拠: internal/pty/pty_windows.go:214-215
    - 提案: Ctrl-Z followed by CR on Windows のように pty_windows.go のコメントと合わせる。
    - 照合: 一部妥当。Windows の pty.EOF が Ctrl-Z と CR であることは事実で、コメントは CR を省いています。ただし実際の値は pty.EOF の定義とコメントに正しく書かれており、影響は軽微です。直す場合は提案の表現で正しいです。
    - 反映: 反映済み。Windows の EOF を Ctrl-Z と CR に直した。
- `src03-09` 不明瞭、重要度 低、440 行
    - 問題: 実行中ジョブだけを終了し SSH 切断時に呼ばれるように読めますが、実際には server.New の終了処理からセッション経路を問わず呼ばれ、終了済みジョブも含めて m.jobs 全体に j.terminate() を実行して残存プロセスも強制終了します。
    - 根拠: internal/jobs/jobs.go:445-452, internal/jobs/jobs_leftover_unix_test.go:69-70, internal/server/server.go:106
    - 提案: セッション終了時に呼ばれることと、終了済みジョブがプロセス グループに残したプロセスも終了させることを追記する。
    - 照合: 一部妥当。StopAll が終了済みジョブにも terminate を実行し、プロセス グループに残ったプロセスを終了させることは事実で、コメントの all running jobs は不足です。一方、呼び出しの時期 (server exit or SSH disconnect) はセッション終了の例として誤りではなく、「セッションの終了時」とまとめれば十分です。
    - 反映: 反映済み。終了済みジョブが残したプロセスも終了させることと、セッションの終了時に呼ぶことを書いた。

### internal/ownerdir/ownerdir_windows.go

- `src03-07` 誤り、重要度 中、75 行
    - 問題: 所有者が現在のユーザーであることだけを述べていますが、check が呼ぶ ownerOnly は BUILTIN\Administrators が所有するディレクトリも許容します (owner_windows_test.go:115 で検証済み)。すぐ下の OpenPrivate のコメントには (or Administrators) と記載されており記述が揃っていません。
    - 根拠: internal/ownerdir/ownerdir_windows.go:86, internal/ownerdir/ownerdir_windows.go:96-97, internal/ownerdir/ownerdir_windows.go:129, internal/ownerdir/owner_windows_test.go:115
    - 提案: OpenPrivate のコメントと同様に owned by the current user (or Administrators) と明記する。
    - 照合: 妥当。check が呼ぶ ownerOnly は所有者が Administrators のディレクトリも受け入れ、TestEnsureAcceptsAdministratorsAsOwner もそれを確認します。提案どおり (or Administrators) を加えます。
    - 反映: 反映済み。所有者に (or Administrators) を加えました。

### internal/ownerdir/ownerdir.go

- `src03-06` 誤り、重要度 中、9 行
    - 問題: 利用者本人だけが使えることを検証し、用途も backscratcher が書き出すファイル (ssh-pass) のみのように述べていますが、Windows の ownerOnly は所有者に BUILTIN\Administrators、ACL に SYSTEM・Administrators・CREATOR OWNER を許容します。また、routeproxy の readPasswordFile が利用者の用意したパスワード ファイルの読み込みにも OpenPrivate を使用しています。
    - 根拠: internal/ownerdir/ownerdir_windows.go:129-138, internal/routeproxy/passwordfile.go:22
    - 提案: Windows では Administrators (所有者と ACL)、SYSTEM、CREATOR OWNER が許容されることを補い、用途の説明も ssh-pass やプロキシのパスワード ファイルなど利用者限定のファイル全般に合わせる。
    - 照合: 妥当。OpenPrivate は ssh-pass のほかに、利用者が用意する connect --password-file の読み込みにも使われ、Windows では Administrators、SYSTEM、CREATOR OWNER も認めます。提案に加えて、同じコメントの 6-8 行目も誤りです: OpenTrusted の用途を connect --password-file としていますが、実際の呼び出し元は接続プロファイル (internal/profile) だけなので、OpenTrusted の例をプロファイルに、connect --password-file を OpenPrivate の例に移す必要があります。
    - 反映: 反映済み。OpenTrusted の用途を接続プロファイルに、connect --password-file を OpenPrivate の用途に直し、Windows で認めるアカウントを加えました。

### internal/policy/hosts.go

- `src00-07` 古い記述、重要度 低、51 行
    - 問題: HostRules を使う bridge 側オプションの列挙に、--forward-local-deny-host、--forward-remote-deny-host、--remote-dns-allow-host、--remote-dns-deny-host が抜けている。
    - 根拠: internal/bridge/bridge.go:280-283, internal/bridge/bridge.go:298-302, internal/bridge/bridge.go:481-484, internal/forward/bridge.go:165-177
    - 提案: 不足している 4 つのオプションを追記するか、代表例であることを明示して現状に合わせる。
    - 照合: 妥当。bridge は --forward-local-deny-host、--forward-remote-deny-host、--remote-dns-allow-host、--remote-dns-deny-host の値も ParseHostRules で HostRules にするが、列挙にない。4 つを足すか、例示と分かる書き方にする。
    - 反映: 反映済み。--proxy、--forward-local、--forward-remote、--remote-dns の allow-host と deny-host をまとめて挙げました。
- `src00-08` 誤り、重要度 中、55 行
    - 問題: 56 行目と合わせて CIDR 規則が「名前解決した全アドレスが範囲内のときに一致する」と説明しているが、それは許可規則（Match）の仕様であり、同じコメントで挙げている拒否規則（Touches）では 1 つでも範囲内に入れば一致する。
    - 根拠: internal/policy/hosts.go:56, internal/policy/hosts.go:377-379, internal/policy/hosts.go:399-400
    - 提案: 許可規則（Match）では全アドレスが範囲内であること、拒否規則（Touches）ではいずれか 1 つのアドレスが範囲内であれば一致することの両方を明記する。
    - 照合: 妥当。名前に対する CIDR 規則は、Match では全アドレスが範囲内のとき、Touches (拒否規則) では 1 つでも範囲内のとき一致する。型のコメントは拒否規則も挙げながら前者だけを書いているので、修正案は正しい。
    - 反映: 反映済み。許可規則は全アドレス、拒否規則は 1 つ以上のアドレスで一致すると書き分けました。
- `src00-09` 誤り、重要度 中、75 行
    - 問題: コメントは制御文字がトリムされずエラーになると説明しているが、parseHostRule は非 unix: 規則で \r・\n・\t・空白・@ を検査するだけで \v・\f・\x00 などの制御文字を拒否しない。また unix: 規則では制御文字を一切検査していない。
    - 根拠: internal/policy/hosts.go:89-99
    - 提案: 実際に拒否している文字集合と unix: 規則での扱いに合わせてコメントを修正するか、parseHostRule ですべての制御文字を拒否するようにする。
    - 照合: 妥当
    - 反映: 反映済み (動作の変更に含む)。unix: を含めて制御文字をすべて拒否するコードになり、コメントも合っています。

### internal/policy/policy.go

- `src00-02` 食い違い、重要度 中、4 行
    - 問題: パッケージコメントは既定で何も制限されないと述べる一方で、同じ段落の次文で CLI オプション --tools に言及している。接続先 CLI の既定は読み取り専用（--allow-write 未指定時に ReadOnly: true）であり、Options.ReadOnly や docs/en/operations.md の記述と食い違う。
    - 根拠: cmd/backscratcher/main.go:228, cmd/backscratcher/main.go:313, internal/policy/policy.go:33, internal/policy/policy.go:188-189, docs/en/operations.md:87
    - 提案: New(Options{}, nil) や Unrestricted() の既定では制限なしであることと、接続先 CLI は --allow-write 未指定時に ReadOnly: true を設定することを書き分ける。
    - 照合: 妥当。package は Options のゼロ値なら制限しないが、接続先 CLI は --allow-write がないと ReadOnly: true を渡すので、起動オプションの既定は「制限なし」ではない。修正案のとおり、ゼロ値の既定と CLI の既定を書き分けるのが正しい。
    - 反映: 反映済み。Options のゼロ値の既定と、--allow-write がない接続先の既定 (ReadOnly) を書き分けました。
- `src00-06` 不明瞭、重要度 低、33 行
    - 問題: ReadOnly のコメントは変更系ツールを隠すとだけ説明しているが、実際には net_request_http と net_exchange は非表示にならず読み取り専用用途に限定して公開され、またファイル転送の書き込み拒否にも使われる。
    - 根拠: internal/tools/tools.go:89-90, internal/tools/tools.go:178, internal/transfer/target.go:158-159, cmd/backscratcher/main.go:228
    - 提案: 呼び出し側で読み取り専用モード（一部ネットワークツールは読み取り専用用途に限定して公開、書き込み転送は拒否）を表すフラグである旨を補足する。
    - 照合: 妥当。読み取り専用でも net_request_http は GET、HEAD、OPTIONS (save_to なし)、net_exchange は send なしに限って公開され、書き込みの転送は ReadOnly で拒否される。「隠す」だけでは足りず、修正案の補足は正しい。
    - 反映: 反映済み。net_request_http と net_exchange の制限と、書き込みの転送の拒否を加えました。
- `src00-01` 誤り、重要度 高、64 行
    - 問題: ゼロ値 Policy{} では tools が空の selector となり、Enabled が全ツールに対して false を返すため、制限なしではなく全ツール無効になる。また Summary でも p.tools.spec != "all" が真になり、空の Tool selection 項目が出力される。
    - 根拠: internal/policy/policy.go:164, internal/policy/policy.go:177, internal/policy/policy.go:185, internal/policy/policy.go:275-284
    - 提案: ゼロ値が無制限になる旨の記述を改め、無制限にするには Unrestricted() または New(Options{}, nil) を使うことと、ゼロ値では Enabled が常に false になることを明記する。
    - 照合: 妥当
    - 反映: 反映済み。ゼロ値ではツールが 1 つも選ばれないことと、New か Unrestricted を使うことを書きました。
- `src00-05` 古い記述、重要度 低、393 行
    - 問題: resolveExisting は filepath.EvalSymlinks ではなく OS 別ヘルパー evalExisting を呼び、Windows ではディレクトリジャンクションも扱うようになっているが、コメントに EvalSymlinks とシンボリックリンクのみが残っている。
    - 根拠: internal/policy/policy.go:390, internal/policy/policy.go:402, internal/policy/resolve_other.go:10-11, internal/policy/resolve_windows.go:10-14
    - 提案: EvalSymlinks を evalExisting に改め、Windows のディレクトリジャンクションも含む記述にそろえる。
    - 照合: 妥当。resolveExisting は evalExisting を呼び、Windows の実装は EvalSymlinks を使わずジャンクションも解決する。手でたどる対象も isLink によりジャンクションを含むので、修正案は正しい。
    - 反映: 反映済み。EvalSymlinks を evalExisting に改め、Windows のジャンクションを含めました。
- `src00-03` 誤り、重要度 高、622 行
    - 問題: CheckHost のコメントは CIDR 規則だけで許可される接続のみ DialContext または Control が必要と述べているが、--deny-private 有効時はホスト名許可規則で通った接続や --allow-host 未指定の接続でも Control が拒否検査を行うため、同じく DialContext または Control が必要になる。
    - 根拠: internal/policy/policy.go:640-647
    - 提案: CIDR 規則のみの場合に限らず、--deny-private が有効な場合も接続先アドレスの再検証のため DialContext または Control を使う必要がある旨に修正する。
    - 照合: 妥当
    - 反映: 反映済み。--deny-private のときはすべての接続で DialContext か Control が必要と書きました。
- `src00-04` 説明不足、重要度 中、650 行
    - 問題: Policy.DialContext は net.SplitHostPort と strconv.Atoi の両方が成功した場合にだけ Control を設定するため、ポートがサービス名（例: "127.0.0.1:http"）などの非数値や分割不能な形式では control が nil のまま接続し、CIDR 規則や --deny-private を素通りする。この前提がコメントに書かれていない。
    - 根拠: internal/policy/policy.go:652-660
    - 提案: addr は数値ポート付き host:port でなければならない制約をコメントに明記するか、解析に失敗した場合は接続を拒否する（fail closed）ようにする。
    - 照合: 妥当
    - 反映: 反映済み (動作の変更に含む)。数値のポートの制約と、それ以外を拒否することは、コードとコメントに反映済みです。

### internal/policy/program_path_test.go

- `src00-10` 古い記述、重要度 低、14 行
    - 問題: コメントでは仮のプログラム名を "tool" と記しているが、直後のコードでは "rhtool" を使用している。
    - 根拠: internal/policy/program_path_test.go:15
    - 提案: コメントの "tool" を "rhtool" に合わせる。
    - 照合: 妥当。コメントの "tool" という名前は使われておらず、コードの名前は "rhtool" (Windows では rhtool.exe) である。修正案は正しい。
    - 反映: 反映済み。"tool" を "rhtool" に直しました。
- `src00-11` 誤り、重要度 中、55 行
    - 問題: TestAllowedProgramThroughLink はシンボリックリンクを作成も確認もせず、exec.LookPath("git") が返したパスをそのまま CheckCommand に渡しているため、git が通常ファイルの環境ではリンク経由の解決を検証できていない。
    - 根拠: internal/policy/program_path_test.go:56-67
    - 提案: 一時ディレクトリに実体とシンボリックリンクを作成して PATH に置き確実にリンク経由をテストするか、現在のテスト内容に合わせてコメントを修正する。
    - 照合: 妥当
    - 反映: 反映済み (動作の変更に含む)。テストがシンボリックリンクを作って確かめるようになり、コメントと合っています。

### internal/proc/proc_windows.go

- `src03-11` 誤り、重要度 低、149 行
    - 問題: 親より後に起動した子プロセスだけが対象と述べていますが、実装は created >= killed[parent] で同時刻も対象に含めます。
    - 根拠: internal/proc/proc_windows.go:290
    - 提案: started at or after its parent に修正する。
    - 照合: 妥当。判定は created >= killed[parent] で、親と同じ作成時刻の子も対象です。提案どおり started at or after its parent (または not before) に直します。
    - 反映: 反映済み。親と同時刻に起動した子も対象に含む表現に直した。
- `src03-12` 誤り、重要度 低、251 行
    - 問題: 親より後に起動したプロセスだけと述べていますが、実装は created >= killed[parent] で同時刻も対象に含めます。
    - 根拠: internal/proc/proc_windows.go:290
    - 提案: started at or after that parent に修正する。
    - 照合: 妥当。src03-11 と同じ判定の説明で、同じ作成時刻の子も対象です。両方のコメントを同じ表現に直します。
    - 反映: 反映済み。src03-11 と同じ表現に直した。

### internal/proc/proc.go

- `src03-10` 誤り、重要度 低、196 行
    - 問題: 常に完了まで実行し開始失敗時のみエラーを返す (197 行目) と述べていますが、Command の検証エラーでもエラーを返し、leftRunning または orphaned の場合は完了を待たずに LeftRunning: true、ExitCode: -1、err == nil で返ります。
    - 根拠: internal/proc/proc.go:197, internal/proc/proc.go:202-205, internal/proc/proc.go:245-248, internal/proc/proc.go:254-257
    - 提案: コマンド構築・起動失敗時にエラーを返すことと、終了しないプロセスがある場合に LeftRunning: true・ExitCode: -1 で早期に返ることを明記する。
    - 照合: 妥当。Command の構築エラーもエラーとして返り、タイムアウトまたは取り消しの後も終わらないコマンドは LeftRunning: true、ExitCode: -1、err == nil で返ります。早期に返るのは ctx の終了後に限られるため、「タイムアウトまたは取り消しの後に終了させられなかった場合」という条件も書きます。
    - 反映: 反映済み。構築の失敗もエラーになることと、終了させられない場合の戻り値を書いた。

### internal/remotedns/assets/preload.c

- `scr03-01` 不明瞭、重要度 低、4 行
    - 問題: bridge が ERR NONAME を返した名前を再解決するとのみ書かれており、接続元のホスト許可・拒否規則 (--remote-dns-allow-host / --remote-dns-deny-host) による拒否応答も ERR NONAME を返すことや、接続先側で不正宛先 (ValidDestination 違反) に対して ERR NONAME を返すことも含まれる点が読み取りにくい。
    - 根拠: internal/remotedns/resolver.go:240-241,259-260; internal/remotedns/target.go:336; docs/ja/remote-dns.md:95
    - 提案: ERR NONAME には接続元のホスト規則による拒否や接続先側の不正宛先応答も含まれ、アダプターはそれらを名前が存在しない場合と区別せず本来の getaddrinfo で再解決することをコメントに明記する。
    - 照合: 一部妥当。ホスト規則による拒否も ERR NONAME になり再解決されることは事実ですが、コメントの記述と矛盾せず、docs/ja/remote-dns.md の 95 行目と 111 行目に記載済みです。不正な宛先には bridge ではなく接続先自身が ERR NONAME を返すため、「the bridge answers」だけでは足りない点は事実です。直すなら、拒否と接続先が返す場合を含むことを短く加えます。
    - 反映: 反映済み。ホスト規則による拒否と、接続先が不正な名前に返す場合を含むことを加えた。
- `scr03-02` 不明瞭、重要度 低、7 行
    - 問題: 古いソースからビルドされたアダプターは起動時に拒否されると書かれているが、起動自体がエラーで停止するかのように読める。実際には --remote-dns-require 未指定の場合、接続先は読み込みを拒否したうえで警告を出してアダプターなしで起動を続行する。
    - 根拠: internal/remotedns/target.go:105-113; internal/remotedns/native_linux.go:81; docs/ja/remote-dns.md:61
    - 提案: refused at startup を、古いアダプターの読み込みを拒否する (起動自体をエラーにするのは --remote-dns-require 指定時のみ) ことが明確な表現に改める。
    - 照合: 採用しない。文の主語はアダプターで、起動時に validateLibrary がその読み込みを拒否するという事実と一致します。backscratcher の起動が止まるとは書いておらず、続行と --remote-dns-require の扱いは docs/ja/remote-dns.md 61 行目に記載済みです。
- `scr03-03` 説明不足、重要度 低、38 行
    - 問題: ソケットの送受信タイムアウトが 4 秒に設定されているが、internal/remotedns/resolver.go の timeout (3 秒) より長くしておかないと bridge からの ERR AGAIN 応答を受ける前にソケット側が先にタイムアウトしてしまう制約がコメントにない。
    - 根拠: internal/remotedns/resolver.go:19; docs/ja/remote-dns.md:531
    - 提案: ターゲット・bridge 側の問い合わせタイムアウト (3 秒) より長くなるよう設定している旨の短いコメントを添える。
    - 照合: 一部妥当。4 秒が接続先と bridge の 3 秒より長いことの説明がないのは事実です。ただし先に時間切れになっても query() の失敗は EAI_AGAIN になり、ERR AGAIN を受けた場合と結果は同じなので、問題文の理由は正しくありません。コメントには「3 秒の期限の間際に届く応答を捨てないため、それより長くする」と書きます (この値は送受信 1 回ごとの上限です)。
    - 反映: 反映済み。4 秒が 3 秒の期限より長い理由をコメントに加えた。
- `scr03-04` 食い違い、重要度 低、81 行
    - 問題: BACKSCRATCHER_DNS_TRACE を getenv の非 NULL 判定のみで有効化しているため、空文字や "0" でもトレース出力が行われる。stub.go は != "" で判定しており、同ファイル 84 行目の BACKSCRATCHER_DNS_FALLBACK は "1" との一致で判定している。また 80 行目で query() が失敗して EAI_AGAIN を返す場合はトレース行が出力されない。
    - 根拠: internal/remotedns/stub.go:67; internal/remotedns/assets/preload.c:80,84; docs/ja/remote-dns.md:437
    - 提案: stub.go に合わせて空文字等を無効として扱うか、現在の判定条件と query() 失敗時はトレースされないことをコメントに明記する。
    - 照合: 妥当。空文字列のとき、アダプターは記録し、DNS サーバー (stub.go) は記録しません。"0" は両方とも有効と扱うため不一致ではなく、合わせるのは空文字列だけです。query() が失敗した問い合わせ (時間切れや中継不能) は記録されず、docs/ja/remote-dns.md 437 行目の「フックを通った問い合わせ」を記録するという説明と合わないため、記録を query() の前に移すか、文書に書く必要があります。
    - 反映: 反映済み (動作の変更に含む)。空文字列の扱いと記録の位置の変更、およびその説明がコミット済み。

### internal/remotedns/cleanup_windows.go

- `src03-13` 古い記述、重要度 低、25 行
    - 問題: matching the previous cleanup という表現が過去の実装との比較になっており、現在の振る舞いだけを記述する方針に合っていません。
    - 根拠: internal/remotedns/cleanup_windows.go:25, internal/remotedns/osconfig_windows.go:128-130
    - 提案: // cleanStale ignores it; the explicit cleanup reports it. のように現在の仕様だけを記述する。
    - 照合: 妥当。matching the previous cleanup は過去の実装との比較で、現在の仕様の説明に不要です。cleanStale は errVolatileDelete を無視し、cleanupResolver は返すため、提案の文で正しいです。
    - 反映: 反映済み。過去の実装との比較を削った。
- `src03-14` 古い記述、重要度 低、76 行
    - 問題: as cleanStale used to skip it という表現が過去の振る舞いに言及しており、現在の仕様だけの記述になっていません。
    - 根拠: internal/remotedns/cleanup_windows.go:76, internal/remotedns/cleanup_windows.go:92-95
    - 提案: // opened is skipped. のように現在の挙動だけを記述する。
    - 照合: 妥当。as cleanStale used to skip it は過去の挙動への言及です。開けないサブキーは continue で飛ばすため、提案の文で正しいです。
    - 反映: 反映済み。過去の挙動への言及を削った。

### internal/remotedns/osconfig_windows.go

- `src03-15` 食い違い、重要度 低、115 行
    - 問題: 所有プロセスが終了した規則だけを削除すると述べていますが、実装は pid= の形式が不正な ruleMalformed の規則も削除します (cleanup_windows.go:55-56 の説明と食い違っています)。
    - 根拠: internal/remotedns/osconfig_windows.go:119-120, internal/remotedns/cleanup_windows.go:55-56
    - 提案: pid= の形式が不正な ruleMalformed の規則も削除することをコメントに追記する。
    - 照合: 妥当。cleanStale は ruleStale のほかに ruleMalformed (pid= の値を解釈できない規則) も削除しますが、コメントにはありません。明示的な cleanup が ruleMalformed を残す違いは classifyComment のコメントに書かれた仕様で、提案どおり追記します。
    - 反映: 反映済み。pid を解釈できない規則 (ruleMalformed) も削除することを加えた。

### internal/routeproxy/passwordfile.go

- `src04-01` 誤り、重要度 低、18 行
    - 問題: Windows の DACL 検証がユーザー、SYSTEM、Administrators のみ許可すると書かれているが、実際の ownerdir.OpenPrivate は許可 ACE で CREATOR OWNER (WinCreatorOwnerSid) も許可し、所有者としても Administrators を受け入れる。
    - 根拠: internal/ownerdir/ownerdir_windows.go:129, internal/ownerdir/ownerdir_windows.go:136
    - 提案: ownerdir.OpenPrivate の実装に合わせて、CREATOR OWNER (許可 ACE) と所有者 Administrators も受け入れる旨を記載するか、詳細は ownerdir.OpenPrivate に委ねる。
    - 照合: 妥当。OpenPrivate は DACL の CREATOR OWNER も認めるため、nobody but the user, SYSTEM and Administrators は誤りです。所有者が Administrators でもよいことは docs/ja/ssh-proxy.md:177 に記載済みで、コメントには CREATOR OWNER を加え、所有者の条件は ownerdir.OpenPrivate に委ねれば足ります。
    - 反映: 反映済み。CREATOR OWNER を加え、所有者の条件は ownerdir.OpenPrivate を参照する形にしました。

### internal/server/features_test.go

- `tst02-03` 参照切れ、重要度 低、74 行
    - 問題: 現行コードと現行文書に存在しない旧ツール名 sys_help が併記されている。
    - 根拠: docs/prompts/past/261217-default-read-only-design.md:46 (sys_help は過去の設計書のみに存在し、現行コードと現行文書では help_get である)
    - 提案: sys_help を削除し、// help_get shows the default read-only mode in its restrictions table. にする。
    - 照合: 妥当。テストが呼ぶツールは help_get だけで、sys_help は docs/prompts を除くリポジトリ内でこのコメントにしか現れない。提案どおり sys_help を削る。
    - 反映: 反映済み。sys_help を削った。

### internal/server/manifest_dirs_test.go

- `tst02-04` 古い記述、重要度 低、48 行
    - 問題: 過去の設計書の項目番号 (D1) が残っており、設計書を参照しないと意味が分からない。
    - 根拠: docs/prompts/past/261211-backlog-iteration7-design.md:254 (D1 は過去の設計書の項目番号で、現行コード・文書には存在しない)
    - 提案: (D1) を削除する。
    - 照合: 妥当。(D1) は過去の設計記録のテスト番号で、コード内に定義がない。提案どおり削る。
    - 反映: 反映済み。(D1) を削った。
- `tst02-05` 古い記述、重要度 低、49 行
    - 問題: 過去の設計書の項目番号 (D2) が残っており、設計書を参照しないと意味が分からない。
    - 根拠: docs/prompts/past/261211-backlog-iteration7-design.md:255 (D2 は過去の設計書の項目番号で、現行コード・文書には存在しない)
    - 提案: (D2) を削除する。
    - 照合: 妥当。(D2) は過去の設計記録のテスト番号で、コード内に定義がない。提案どおり削る。
    - 反映: 反映済み。(D2) を削った。
- `tst02-06` 古い記述、重要度 低、116 行
    - 問題: 過去の設計書の項目番号 (D4) が残っており、設計書を参照しないと意味が分からない。
    - 根拠: docs/prompts/past/261211-backlog-iteration7-design.md:257 (D4 は過去の設計書の項目番号で、現行コード・文書には存在しない)
    - 提案: (D4) を削除する。
    - 照合: 妥当。(D4) は過去の設計記録のテスト番号で、コード内に定義がない。提案どおり削る。
    - 反映: 反映済み。(D4) を削った。

### internal/server/server.go

- `src04-02` 誤り、重要度 低、167 行
    - 問題: 起動時初期化のトリガーを「initialize またはツール呼び出し」と説明しているが、middleware は notifications/ 以外のすべてのリクエスト (例: tools/list) で s.start() を呼ぶ。
    - 根拠: internal/server/server.go:201
    - 提案: 「initialize または notifications/ で始まらない最初のリクエスト」など、実際の条件に合わせて修正する。
    - 照合: 妥当。middleware は notifications/ で始まらないどの要求でも start を呼ぶため、ツール呼び出しに限りません (tools/list などでも始まります)。「通知を除く最初の要求。initialize は応答を作った後、ほかの要求は処理する前に開始する」とすると middleware のコメントとも合います。
    - 反映: 反映済み。開始の契機を、通知を除く最初の要求に直した。

### internal/server/session_env_startup_test.go

- `tst02-07` 古い記述、重要度 中、208 行
    - 問題: 削除済みの --read-only フラグが現行オプションのように書かれている。
    - 根拠: cmd/backscratcher/main.go:193 (--read-only was removed: the target is read-only by default; use --allow-write), cmd/backscratcher/main.go:313 (ReadOnly: !*allowWrite)
    - 提案: 既定の読み取り専用モード (--allow-write なし)、または --tools でどちらも指定しない場合、と現行仕様に合わせて書き直す。
    - 照合: 妥当。--read-only は削除済みで、指定すると起動エラーになる。提案の「--tools でどちらも指定しない場合」も不正確で、テストは all,-env_init,-env_clear で両方を除いているため、(read-only mode, the default, or --tools that leaves both out) とするのがよい。同じ古い名前が internal/server/prompts_test.go:65 の失敗メッセージ "--read-only: %d prompts" にも残っている。
    - 反映: 反映済み。既定の読み取り専用モード、または両方を除く --tools、に直した (prompts_test.go の失敗時の文も直した)。

### internal/server/stage3_ext_test.go

- `tst02-08` 古い記述、重要度 低、272 行
    - 問題: the new offset argument という過去の変更経緯を表す表現が残っている。
    - 根拠: internal/server/stage3_ext_test.go:272-280 (現在の仕様に対する説明であり、offset 引数の追加時点を指す new が残っている)
    - 提案: new を削って with the offset argument とする。
    - 照合: 妥当。「still list with the new offset argument」は引数を追加した時点の表現である。new だけでなく still も経緯を表すので、list with and without the offset argument のように、278-279 行目の 2 つの呼び出しに合わせるとよい。
    - 反映: 反映済み。offset 引数がある場合とない場合の一覧、に直した。
- `tst02-09` 誤り、重要度 中、320 行
    - 問題: 後方読み取りチャンク (64 KiB) より長い末尾をテストすると書いてあるが、実際にはファイル全体でも約 8.9 KiB しかなく tail_lines: 1 の戻り値も 10 バイトである。
    - 根拠: internal/server/stage3_ext_test.go:301-306,321-324 (ファイル全体が line 1 から line 1000 の約 8.9 KiB で tail_lines: 1 の戻り値は 10 バイト)、internal/tools/files_read.go:315 (const chunk = 64 &lt;&lt; 10)
    - 提案: コメントを実際のテスト内容に合わせるか、64 KiB を超える末尾を作るテストへ書き換える。
    - 照合: 妥当。ファイル全体が約 8.9 KiB、取得する末尾は 10 バイトで、64 KiB のチャンクを超える走査は起きない。このテストはコメントを直し (例: A single line is returned whole.)、チャンクをまたぐ確認は tst02-10 のテストに任せるのがよい。既定の出力上限も 64 KiB なので、64 KiB を超える末尾は fs_read では必ず切り詰められ、このテストの行数を増やすだけでは確かめられない。
    - 反映: 反映済み。1 行がそのまま返ることを確かめる、に直した。
- `tst02-10` 誤り、重要度 中、349 行
    - 問題: 末尾が複数の後方読み取りチャンク (各 64 KiB) にまたがると書いてあるが、1,500 行 × 37 バイト = 55,500 バイトは 1 チャンク未満に収まる。
    - 根拠: internal/server/stage3_ext_test.go:351-355 (1 行 37 バイトで tail_lines: 1500 は 55,500 バイト)、internal/tools/files_read.go:315 (const chunk = 64 &lt;&lt; 10 = 65,536 バイト)
    - 提案: 行数または行長を増やして末尾が 64 KiB を超えるようにするか、ファイル全体が複数チャンクにわたる旨へコメントを直す。
    - 照合: 妥当。末尾 1500 行は 55,500 バイトで 1 チャンク (65,536 バイト) に収まり、複数チャンクの走査は確かめていない。fs_read で行数だけを増やすと出力上限の切り詰めで開始位置の誤りが隠れるので、internal/tools に tailStart を直接呼ぶテストを足すのが簡単である (同じ 20000 行のファイルで n=5000 なら、開始位置は 15000*37=555000、capped は false)。既存のテストはコメントを「長いファイルの末尾と行番号」に直す。なお行番号付きでは 1500 行が 66,000 バイトになって切り詰められ、357 行目の条件はその場合の行数を検査しない。
    - 反映: 反映済み (動作の変更に含む)。コメントの修正とテストの追加がコミット済み。

### internal/server/sudo_kill_test.go

- `tst02-11` 古い記述、重要度 中、116 行
    - 問題: 115〜117 行目でセッション終了時の停止は sudo -n のみとし「パスワード付きの場合はプロセスが残り得る (文書化された制限)」と述べているが、現在はパスワードを保持して sudo -A で終了させる仕様に変わっており記述が食い違っている。
    - 根拠: internal/proc/groups.go:76-78, internal/proc/proc.go:233, internal/server/sudo_test.go:288-291, docs/ja/development.md:797, docs/en/development.md:797 (保持したパスワードで sudo -A により終了させる仕様)
    - 提案: 保持したパスワードがあれば sudo -A で終了させる現行仕様に合わせて直し、このテスト自体は needSudo を使うためパスワード不要の環境でのみ動く旨を記す (パスワード付きは internal/server/sudo_test.go の TestSudoLeftoverAtConnectionEnd が検証する)。
    - 照合: 妥当。接続の正常な終了では、保持したパスワードを使い sudo -A で残ったプロセスを終了させるので、「パスワード付きでは残り得る」という括弧内の記述は古い。パスワードを渡さないこのテストが sudo -n で終了させ、needSudo で実行条件を絞る点は正しいので残す。パスワード付きで残る制限は、backscratcher が突然終了した場合だけである。
    - 反映: 反映済み。パスワードを渡さないため sudo -n で終了させる、に直し、パスワード付きのテストを示した。

### internal/session/approve.go

- `src04-03` 説明不足、重要度 低、54 行
    - 問題: approve 接続のワイヤー フォーマット説明に、重複起動時やフォアグラウンド セッションに対する拒否応答 {"error":"..."} が含まれていない。approveRun はこのフィールドを解釈して終了する。
    - 根拠: internal/session/approve.go:160, internal/session/start.go:342, internal/session/approve.go:302
    - 提案: セッションが承認接続を拒否する場合に {"error":"..."} を 1 行返して閉じる旨をワイヤー フォーマットのコメントに追加する。
    - 照合: 妥当。セッションは、別の approve が接続中のときと、確認の質問を保持しないセッション (フォアグラウンド) のときに、ready の代わりに {"error":"..."} を 1 行返して閉じますが、形式の説明にありません。提案どおり追加します。
    - 反映: 反映済み。接続を拒否するときの error の行を形式の説明に加えた。

### internal/session/os_windows.go

- `src04-04` 不明瞭、重要度 低、30 行
    - 問題: fallbackDir が存在しない理由を「Windows のソケット パス上限は他 OS と異なるため」と説明しているが、Windows の上限は Linux と同じ 108 バイト (104 バイトは macOS のみ) で、paths は Windows でも maxSocketPath (103 バイト) を検査している。
    - 根拠: internal/session/session.go:42, internal/session/session.go:129
    - 提案: Windows では %LOCALAPPDATA% を使い、長いパス用の別ディレクトリを用意していない (上限 108 バイトは Linux と同じで、paths が 103 バイト上限を検査する) といった正確な説明に改める。
    - 照合: 妥当。session.go のコメントでは Windows の上限は Linux と同じ 108 バイトで、paths は OS によらず 103 バイトを検査するため、上限が異なるという理由は誤りです。「Windows には代わりのディレクトリを用意せず、長すぎるパスは paths がエラーにして BACKSCRATCHER_SESSION_DIR の指定を促す」と書くのが正確です。
    - 反映: 反映済み。Windows には代わりのディレクトリがなく、長すぎるパスは paths がエラーにする、に直した。

### internal/session/session.go

- `src04-05` 誤り、重要度 中、7 行
    - 問題: パッケージ概要が制御リクエストとして "status" と "stop" だけを挙げ「JSON を 1 行返す」としているが、実際には "approve" も制御リクエストとして扱われ、複数行の双方向 JSON 接続になる。
    - 根拠: internal/session/start.go:293, internal/session/approve.go:268, internal/session/approve.go:52
    - 提案: 制御リクエストに "approve" を含め、"status"/"stop" は 1 行応答、"approve" は承認用の継続接続になる旨を記載する。
    - 照合: 妥当。handle は approve も制御要求として扱い、1 行の応答では終わらず、質問と回答を複数行でやり取りする接続になります。提案どおり approve を加え、形式の詳細は approve.go のコメントを参照させます。
    - 反映: 反映済み。制御要求 approve が質問と回答のために接続を保つことを加えた。

### internal/sessionenv/sessionenv.go

- `src04-06` 不明瞭、重要度 低、6 行
    - 問題: 行末の "The diff" が次行先頭の "The diff" と重複しており、文章が崩れている。
    - 根拠: internal/sessionenv/sessionenv.go:7
    - 提案: 6 行目末尾の重複した "The diff" を削除する。
    - 照合: 妥当。6 行目の末尾と 7 行目の先頭で The diff が重複しています。6 行目の末尾を削除します。
    - 反映: 反映済み。重複した The diff を削った。

### internal/sshpass/cli.go

- `src04-07` 不明瞭、重要度 低、21 行
    - 問題: 保存パスワードを SSH_ASKPASS で渡すコマンドとして bridge・ssh・scp だけが挙げられており、内部で bridge.Command を呼ぶ backscratcher session start が書かれていない。
    - 根拠: internal/session/cmd.go:362
    - 提案: backscratcher bridge (および内部でそれを使う backscratcher session start) と明記する。
    - 照合: 妥当。session start も bridge.Command で COMMAND を起動し、保存したパスワードを SSH_ASKPASS で渡しますが、ヘルプは bridge、ssh、scp だけを挙げています。ヘルプに backscratcher session start を加え、同じ漏れがある docs/ja/ssh-password.md:8-13、200 と docs/ja/reference.md:52 (および docs/en の対応箇所) も合わせて直します。
    - 反映: 反映済み。ヘルプに backscratcher session start を加えた (文書の同じ漏れは outside に記載)。

### internal/sshpass/env.go

- `src04-08` 不明瞭、重要度 低、74 行
    - 問題: SSH_ASKPASS がすでに backscratcher を指していれば environ をそのまま返すと説明しているが、実装は BACKSCRATCHER_SSH_ASKPASS (markerEnv) も非空であることを条件としている。
    - 根拠: internal/sshpass/env.go:89
    - 提案: BACKSCRATCHER_SSH_ASKPASS が設定されており、かつ SSH_ASKPASS が backscratcher を指している場合にそのまま返す旨を明記する。
    - 照合: 妥当。そのまま返す条件は BACKSCRATCHER_SSH_ASKPASS が空でなく、かつ SSH_ASKPASS が backscratcher を指すことで、コメントは前者を書いていない。前者がなければ環境を組み立て直す。提案のとおりでよい。
    - 反映: 反映済み。BACKSCRATCHER_SSH_ASKPASS が設定済みであることも条件に加えた。

### internal/sshpass/ppid_windows.go

- `src04-09` 不明瞭、重要度 低、12 行
    - 問題: processes 関数のドキュメント コメントが type procEntry struct の直上に置かれており、go doc では誤った型に紐付く。
    - 根拠: internal/sshpass/ppid_windows.go:13, internal/sshpass/ppid_windows.go:18
    - 提案: コメントを func processes() の直上へ移動する。
    - 照合: 妥当。processes の説明が type procEntry の直前にあり、関数 processes には説明がない。提案のとおり関数の直前へ移す。
    - 反映: 反映済み。コメントを関数 processes の直前へ移した。

### internal/sshpass/ssh.go

- `src04-10` 誤り、重要度 低、146 行
    - 問題: モード判定は「PATH にある ssh」に従うと書かれているが、実際には BACKSCRATCHER_SSH_PATH が設定されていると findTool はそちらを優先して使う。
    - 根拠: internal/sshpass/ssh.go:165
    - 提案: BACKSCRATCHER_SSH_PATH (未設定時は PATH) の ssh に従う旨を記載する。
    - 照合: 妥当。モードは findTool が返す ssh で決まり、BACKSCRATCHER_SSH_PATH があれば PATH より優先し、PATH では自身を除く。後半の「scp が起動する ssh と同じ」も、scp の引数に -S を足していないためコードからは保証されない。提案に加えて、後半も削るか弱める。
    - 反映: 反映済み。findTool が返す ssh に従う、に直し、scp が起動する ssh についての記述を削った。

### internal/sshpass/sshpass_test.go

- `tst03-01` 古い記述、重要度 中、215 行
    - 問題: 直後のコメント(216-217行目)と重複した古いdocコメントが残っており、内容も実装と矛盾している。storeDirはディレクトリを作成せず権限0755対策もしないため、実際の「Setがownerdir.Ensureで作成するパスを返す」挙動と食い違う。
    - 根拠: internal/sshpass/sshpass_test.go:216-221
    - 提案: 215行目の古いコメントを削除し、216-217行目のdocコメントだけを残す。
    - 照合: 妥当。storeDir は t.TempDir() の下のまだ作られていないパスを返すだけで、215 行目の「empty password directory を返す」は 216-217 行目の説明と食い違う古い行である。提案どおり 215 行目を削る。
    - 反映: 反映済み。古い行を削った。

### internal/sshpass/store.go

- `src04-11` 不明瞭、重要度 低、3 行
    - 問題: パッケージ概要の利用元が bridge と ssh ラッパーのみになっており、scp ラッパーおよび session start が抜けている。
    - 根拠: internal/sshpass/cli.go:22, internal/session/cmd.go:362
    - 提案: ssh/scp ラッパーおよび session start (bridge 経由) も含めて記載する。
    - 照合: 妥当。scp ラッパーも RunTool で同じ仕組みを使うが、パッケージの説明は ssh ラッパーだけを挙げている。scp を加え、session start は bridge と同じ接続処理を使うことを短く添えれば足りる。
    - 反映: 反映済み。scp ラッパーと session start を加えた。
- `src04-12` 誤り、重要度 低、110 行
    - 問題: ディレクトリとファイルは「現在のユーザー専用でなければならない」とあるが、Windows の ownerdir.Verify と ownerdir.OpenPrivate は許可 ACE で Administrators・SYSTEM・CREATOR OWNER も、所有者として Administrators も受け入れる。
    - 根拠: internal/ownerdir/ownerdir_windows.go:76, internal/ownerdir/ownerdir_windows.go:97, internal/ownerdir/ownerdir_windows.go:129, internal/ownerdir/ownerdir_windows.go:136
    - 提案: Windows では ownerdir.Verify と ownerdir.OpenPrivate が Administrators・SYSTEM・CREATOR OWNER も許容する旨を添える。
    - 照合: 採用しない。Windows で Administrators、SYSTEM、作成者所有者を許すのは事実だが、コメントは条件の定義先として ownerdir.Verify と ownerdir.OpenPrivate を示しており、その側のコメントと ssh-password.md に例外が書かれている。ここで繰り返す必要はない。

### internal/testutil/testutil.go

- `src04-13` 説明不足、重要度 低、38 行
    - 問題: Main の説明が exec_sudo の askpass ヘルパーのみに言及しており、実際には sessionenv.Serve() も呼んで環境変数キャプチャ ヘルパーを兼ねる点が抜けている。
    - 根拠: internal/testutil/testutil.go:44
    - 提案: sessionenv のキャプチャ ヘルパーとしても動作する旨をコメントに追加する。
    - 照合: 妥当。Main は askpass.Serve に続けて sessionenv.Serve も呼ぶが、コメントは askpass だけを書いている。sessionenv の補助プロセスとしても動くことと、RunIsolated で実行することを書く。
    - 反映: 反映済み。sessionenv の補助プロセスと RunIsolated を加えた。

### internal/textenc/decode.go

- `src04-14` 誤り、重要度 中、91 行
    - 問題: 「不正な UTF-8 は呼び出し側で置換するためそのまま残す」と書かれているが、l.c.Auto が true でフォールバックが UTF-8 のときは DecodeLine -> UTF8.DecodeUnlessUTF8 -> UTF8.Decode が不正バイトを U+FFFD へ置換し、charset に "utf-8" を返して l.used も "utf-8" にする。そのまま残るのは !l.c.Auto && l.c.Enc.IsUTF8() の場合だけ。
    - 根拠: internal/textenc/decode.go:95, internal/textenc/decode.go:57, internal/textenc/decode.go:101, internal/textenc/textenc.go:58, internal/textenc/textenc.go:47
    - 提案: !l.c.Auto && l.c.Enc.IsUTF8() のときだけ不正な UTF-8 を残し、自動判定モードかつ UTF-8 フォールバックでは U+FFFD に置換して charset="utf-8" を返す旨を正確に記述する (または実装を揃える)。
    - 照合: 妥当。自動判定でフォールバックが UTF-8 のとき、不正な UTF-8 の行は U+FFFD に置換され、charset は "utf-8" になる。そのため search_grep の matches の charset に "utf-8" が付き、UTF-8 以外から変換した場合に返すという tools.md の説明と合わない。コメントだけでなく、フォールバックが UTF-8 のときに charset を "" にするようコードを直すのが自然で、この組み合わせのテストはない。
    - 反映: 反映済み (動作の変更に含む)。UTF-8 として読む行の charset が空になるコードになり、不正な UTF-8 をそのまま返すという説明と合っています。

### internal/textenc/writer.go

- `src04-15` 誤り、重要度 低、20 行
    - 問題: 自動モードでは各行 (\n または \r まで) を妥当な UTF-8 なら素通し、そうでなければフォールバックでデコードするとあるが、フォールバックが UTF-8 のときは NewWriter が auto を false にするため不正 UTF-8 も変換されず素通しされる。また maxPending (4096 バイト) を超えた行は改行を待たずに出力される。
    - 根拠: internal/textenc/writer.go:39, internal/textenc/writer.go:107
    - 提案: フォールバックが UTF-8 の場合は UTF-16 検出後そのまま素通しになること、および maxPending を超えた未改行データが途中でフラッシュされることをコメントに明記する。
    - 照合: 一部妥当。フォールバックが UTF-8 のとき、UTF-16 でなければ不正な UTF-8 も変換せず流す点は事実で、コメントに足すとよい。4096 バイトを超えた未改行データを途中で出す点は maxPending のコメントに上限として書かれているため、追記は必須ではない。
    - 反映: 反映済み。フォールバックが UTF-8 のときは、UTF-16 以外の出力を変換せずに流すと書きました。

### internal/tools/admin_host.go

- `src05-03` 誤り、重要度 中、25 行
    - 問題: runToolFor のコメントは sudo が Linux 専用であると述べていますが、ファイルは linux と windows の両方でビルドされ、29 行目の条件 sudo && os.Geteuid() != 0 は runtime.GOOS を確認していません。Windows では os.Geteuid() が -1 を返すため、将来 Windows 側から sudo=true で呼ぶと sudo -n -- が付加されます。
    - 根拠: internal/tools/admin_host.go:1, internal/tools/admin_host.go:29
    - 提案: 条件に runtime.GOOS == "linux" を加えるか、Windows の呼び出し側が sudo に false を渡す必要があることをコメントに明記します。
    - 照合: 採用しない。runToolFor に OS の判定がないのは事実だが、Windows の proc_kill、サービス操作、log_query は sudo を先にエラーにし、ほかの Windows の呼び出しは false を渡す。sudo が Linux だけに適用されるという説明は現在の動作と合っており、将来の呼び出しへの備えは任意である。

### internal/tools/admin_linux.go

- `src05-04` 不明瞭、重要度 低、192 行
    - 問題: controlService のコメントは状態変更コマンドを実行する前提のみで書かれていますが、svcStatus からも action が "status" で呼ばれ、その場合はコマンド実行をスキップして照会のみを行います。
    - 根拠: internal/tools/admin.go:219, internal/tools/admin_linux.go:197
    - 提案: action が "status" の場合は変更コマンドを実行せず、show と status の取得だけを行う旨を追記します。
    - 照合: 妥当。svc_status は action を "status" として呼び、この場合は操作の systemctl を実行せず、show と status だけを実行する。wait も使わない。提案のとおりでよい。
    - 反映: 反映済み。status は状態を読むだけで wait を使わないことを加えた。

### internal/tools/admin_windows.go

- `src05-05` 不明瞭、重要度 低、153 行
    - 問題: controlService のコメントは操作を適用して状態遷移を待つと説明していますが、svcStatus から "status" で呼ばれる場合や enable/disable の場合は状態遷移を待たず、wait を使わずに照会または設定更新のみを行います。
    - 根拠: internal/tools/admin.go:219, internal/tools/admin_windows.go:200
    - 提案: status は照会のみ、enable と disable は起動設定の更新のみで wait を使わないことを明記します。
    - 照合: 妥当。status は照会だけ、enable と disable は起動設定の更新だけで、wait を使わない。別の問題として、restart は停止と開始のそれぞれで wait まで待つため最大で 2 倍になり、停止の待ちが時間切れになると開始を実行せずに in_progress を返す。これは「サービスの管理機構が操作を続ける」という説明と合わない。
    - 反映: 反映済み。status、enable、disable は wait を使わないことと、restart の参照先を加えた。

### internal/tools/admin.go

- `src05-01` 不明瞭、重要度 低、155 行
    - 問題: SvcListInput.State の jsonschema 説明が running、stopped、failed、all しか挙げていませんが、実装は任意の state 文字列と完全一致で比較しており、starting、stopping、paused などでも絞り込めます。
    - 根拠: internal/tools/admin.go:164, internal/tools/admin.go:191, internal/tools/admin_windows.go:74
    - 提案: Service.State および Windows の paused 状態と合わせて、starting、stopping、paused やネイティブ状態も指定できることを説明に補足します（ツール説明文も同様）。
    - 照合: 妥当。state は検査なしの完全一致で、starting、stopping、paused なども使える。一方、つづりを誤った値もエラーにならず 0 件になる。使える値を説明に足すなら tools.md の svc_list の引数 (日英) とツールの説明文も同時に直し、未知の値をエラーにするかは別に決める。
    - 反映: 反映済み。引数の説明は修正済みのため、ツールの説明文に starting、stopping、paused を、Service.State の説明に paused を加えた。
- `src05-02` 不明瞭、重要度 中、290 行
    - 問題: LogQueryInput.Cursor の説明が、cursor 再利用時に同じ値を渡すべきフィルタとして unit、since、until、priority、log、grep のみを挙げており、event_id、case_sensitive、user が欠けています。
    - 根拠: internal/tools/admin.go:282, internal/tools/admin.go:286, internal/tools/admin.go:289, internal/tools/admin_linux.go:415, internal/tools/admin_windows.go:379
    - 提案: event_id、case_sensitive、user も含め、前回と同じ対象とフィルタ条件をすべて再度渡す旨を明記します。
    - 照合: 妥当。event_id、case_sensitive、user も結果の範囲を変えるが、cursor の説明の列挙にない。個別に列挙するより、対象と絞り込みの引数をすべて同じにすると書くほうが漏れにくい。ツールの説明文は same filters、tools.md は「など」としており、誤りではない。
    - 反映: 反映済み。ログと項目を選ぶ引数をすべて同じにして渡すと書き、event_id と user を例に加えた。

### internal/tools/archive.go

- `src05-06` 不明瞭、重要度 低、53 行
    - 問題: formatComp の構造体は comp、tar、single の 3 フィールドしかありませんが、コメントの列挙が「their compression: the tar kind, the single-file kind and the format's name」となっており、4 項目あるかのように読めて対応関係が不明確です。
    - 根拠: internal/tools/archive.go:55
    - 提案: 圧縮形式名（comp）、圧縮 tar 形式（tar）、単一圧縮ファイル形式（single）の 3 項目を対応付けて書き直します。
    - 照合: 一部妥当。コメントが挙げるのも 3 項目で、4 項目に読めるという指摘は当たらない。ただし順序がフィールド (comp、tar、single) と違い、the format's name が comp を指すことが分かりにくいため、フィールド順に対応付けて書き直すとよい。
    - 反映: 反映済み。フィールドの順 (comp、tar、single) に対応付けて書き直した。
- `src05-07` 誤り、重要度 中、171 行
    - 問題: archiveStream.tr のコメントは tar と tar.gz のみを挙げていますが、実際には tar.bz2、tar.zst、tar.xz でも使用されます。
    - 根拠: internal/tools/archive.go:195, internal/tools/archive.go:208
    - 提案: コメントを tar および圧縮 tar 全形式（tar.gz、tar.bz2、tar.zst、tar.xz）に修正します。
    - 照合: 妥当。tr は tar と、gzip、bzip2、zstd、xz で圧縮した tar のすべてで使う。提案のとおりでよい。
    - 反映: 反映済み。圧縮 tar の全形式を挙げた。
- `src05-08` 誤り、重要度 中、172 行
    - 問題: archiveStream.gz のコメントは tar.gz の gzip リーダーと述べていますが、実際には tar.gz、tar.bz2、tar.zst、tar.xz のいずれの展開リーダーも保持します。
    - 根拠: internal/tools/archive.go:195, internal/tools/archive.go:207
    - 提案: コメントを「圧縮 tar の展開リーダー（gzip/bzip2/zstd/xz）」に修正します（必要に応じてフィールド名の見直しも検討します）。
    - 照合: 妥当。gz は 4 種類の圧縮 tar の展開リーダーを保持し、gzip に限らない。コメントを直す。フィールド名も zc などにすると合うが、必須ではない。
    - 反映: 反映済み。圧縮 tar の展開リーダー (4 種類) と書いた。フィールド名は変えていない。
- `src05-09` 誤り、重要度 中、182 行
    - 問題: openArchive のコメントが引数名を path としていますが実際の引数は f *os.File であり、maxArchiveScanBytes による上限と ctx キャンセル停止の対象も .tar.gz だけでなく .tar.bz2、.tar.zst、.tar.xz に適用されます。
    - 根拠: internal/tools/archive.go:184, internal/tools/archive.go:195, internal/tools/archive.go:208
    - 提案: 引数名 f に合わせて書き直し、制限対象を圧縮 tar 全形式（.tar.gz、.tar.bz2、.tar.zst、.tar.xz）に修正します。
    - 照合: 妥当。引数は path ではなく f で、展開量の上限と ctx による停止は 4 種類の圧縮 tar すべてに適用される。提案のとおりでよい。
    - 反映: 反映済み。引数名を f に直し、上限と停止の対象を圧縮 tar の全形式にした。

### internal/tools/arg_ranges_test.go

- `tst03-02` 古い記述、重要度 低、410 行
    - 問題: 「the cases of the report」という過去の報告やタスク文書を指す語が説明なしで残っており、コードだけを読む読者にはどの報告か分からない。
    - 根拠: internal/tools/arg_ranges_test.go:410
    - 提案: 「the cases of the report」をやめ、上限超過・負値のエラーと負のoffsetおよび上限値の受理を検証するテストだと直接書く。
    - 照合: 妥当。「the report」が何かはコード内に説明がない。提案どおり、範囲外の値のエラー、負の offset の受理、上限ちょうどの値の受理を確かめると書く。
    - 反映: 反映済み。範囲外の値のエラー、負の offset と上限の値の受理を確かめると書いた。

### internal/tools/args_test.go

- `tst03-03` 誤り、重要度 低、127 行
    - 問題: 「Without a limit of the output」とあるが、直後の128行目ではd.Cfg.MaxOutputBytesを8 MiBに設定している。args.goのlineBytesArgでは--max-outputの半分(4 MiB)がhardMax(1 MiB)未満でないためにhardMaxが設定名なしで適用されている。
    - 根拠: internal/tools/args_test.go:128; internal/tools/args.go:51-56
    - 提案: 出力上限が未設定なのではなく、--max-outputの半分がhardMax以上の場合にhardMaxが設定名なしで適用される旨に書き換える。
    - 照合: 妥当。MaxOutputBytes は 8 MiB に設定されており、「出力の上限がない」は誤りである。提案どおり、--max-output の半分 (4 MiB) が hardMax (1 MiB) 以上のときは hardMax が設定名なしで適用されると書く。
    - 反映: 反映済み。--max-output の半分が hardMax 以上のときに hardMax が設定名なしで適用されると書いた。

### internal/tools/atomic.go

- `src05-10` 誤り、重要度 中、16 行
    - 問題: replaceAtomically のコメントは既存の権限・所有者・グループを常に保持すると説明していますが、Windows では Chmod がスキップされ keepOwner も no-op（親ディレクトリの ACL を継承）になります。
    - 根拠: internal/tools/atomic.go:55, internal/tools/atomic_windows.go:8
    - 提案: 権限・所有者・グループの保持および umask の適用が非 Windows 環境向けであることを明記し、Windows では親ディレクトリの ACL を継承する旨を追記します。
    - 照合: 妥当。Windows では Chmod を飛ばし、keepOwner は何もしないため、所有者とグループは引き継がれず、ACL は親ディレクトリから継承する。同じ説明が tools.md の「原子的な置き換え」の手順 3 (日英) にもあるため、合わせて直す。
    - 反映: 反映済み。Windows では権限と所有者を引き継がず、ディレクトリの ACL を継承すると書いた。help/files.md も直した。

### internal/tools/batch.go

- `src05-11` 誤り、重要度 低、81 行
    - 問題: batchCall のコメントは複製した Deps の違いが出力上限だけと述べていますが、実際にはリクエスト内イベントを親セッションへ届けるため logSession も上書きしています。
    - 根拠: internal/tools/batch.go:112, internal/tools/tools.go:44, internal/tools/tools.go:361
    - 提案: 出力上限に加えて logSession を親セッションに設定する旨をコメントに追記します。
    - 照合: 妥当。複製した Deps は出力の上限に加えて logSession も変え、イベントを batch_call の元のセッションへ送る。whose only difference を、出力の上限とイベントの送り先が違うという説明に直す。
    - 反映: 反映済み。出力の上限とイベントの送り先 (logSession) が違うと書いた。

### internal/tools/container_test.go

- `tst03-04` 重複、重要度 低、299 行
    - 問題: 直後の300-302行目のdocコメントに置き換えられた古い1行コメントがそのまま重複して残っている。
    - 根拠: internal/tools/container_test.go:300-302
    - 提案: 299行目を削除し、300-302行目のdocコメントだけを残す。
    - 照合: 妥当。299 行目は 300-302 行目の doc コメントと重複しており、関数名で始まる doc コメントの前に残っている。削ってよいが、エンジンがなければ skip することは 299 行目だけが明記しているので、300 行目に and skips otherwise と足すとよい。
    - 反映: 反映済み。重複した 1 行を削り、エンジンがなければ skip することを doc コメントに移した。

### internal/tools/container.go

- `src05-12` 誤り、重要度 中、248 行
    - 問題: ContainerLogsOutput.Truncated の説明は出力上限のために古い行を落としたとだけ述べていますが、Engine API の応答本文が 64 MiB（engineBodyLimit）を超えて末尾（最新側）が切られた場合にも true になります。
    - 根拠: internal/tools/container.go:341, internal/tools/container_engine.go:156
    - 提案: 出力上限で古い行を落とした場合に加え、Engine API 応答本文が 64 MiB を超えて末尾が切り詰められた場合にも true になることを明記します。
    - 照合: 妥当。応答の本文が 64 MiB を超えると先頭の 64 MiB だけを使うため、新しい側の行が失われ、truncated も true になる。末尾を読むツールとしては期待と逆で、container_list 側は同じ上限をエラーにしている。説明だけを直す場合は、ツールの説明文と tools.md の 2 か所 (日英) も対象になる。
    - 反映: 反映済み (動作の変更に含む)。64 MiB を超える応答はエラーになったため、truncated の説明は現在の動作と合っている。

### internal/tools/data_query.go

- `src05-13` 不明瞭、重要度 低、39 行
    - 問題: format auto が拡張子で判定すると述べていますが、具体的な拡張子対応が書かれていません。特に .ndjson が jsonl、.conf と .cfg が ini として解釈される点は形式名から予測しにくく、JSON/YAML へのフォールバックを期待すると誤解を招きます。
    - 根拠: internal/tools/data_query.go:72, internal/tools/data_query.go:73
    - 提案: .ndjson（jsonl）や .conf、.cfg（ini）を含む拡張子の対応をツール説明に追記します。
    - 照合: 採用しない。拡張子の対応は .ndjson、.conf、.cfg を含めて tools.md の data_query の format に書かれている。ツールの説明文も拡張子で決めると述べており誤りではなく、読んだ形式は出力の format で分かる。

### internal/tools/diff_test.go

- `tst03-05` 誤り、重要度 中、71 行
    - 問題: コメントはShift_JISとUTF-8の同じ文字列がデコード後に一致すると述べているが、実際のテストはfs_diffに単一のCharset: "shift_jis"を渡して両ファイルを読むため、UTF-8ファイル側をShift_JISとして読むと一致しないこと(out.Identicalが偽またはエラー)を検証している。
    - 根拠: internal/tools/diff_test.go:75-78
    - 提案: 単一のcharsetでShift_JISとUTF-8を読むと一致しないことを検証する旨のコメントに直す。
    - 照合: 妥当。charset は両方のファイルに同じものが使われるので、UTF-8 のファイルは文字化けし一致しない。コメントは検査と逆である。コメントを直したうえで、76 行目は err が返っても通る弱い条件なので、err != nil || out.Identical で失敗させ、Shift_JIS が復号されたことを out.Diff に "-日本語\n" が含まれるかで確かめるように簡単に強化できる。
    - 反映: 反映済み (動作の変更に含む)。コメントと検査の両方が修正済み。

### internal/tools/edit_diff_test.go

- `tst03-06` 誤り、重要度 低、61 行
    - 問題: 「Deleting everything but one line」(1行だけ残して全削除)とあるが、62行目のunifiedDiff("f", "x\n", "", -1)は唯一の行xを削除して空文字にしており、ヘッダーも@@ -1 +0,0 @@で0行になる。
    - 根拠: internal/tools/edit_diff_test.go:62-63
    - 提案: 「Deleting the only line」または「Deleting everything」のように実際の入力に合う表現に直す。
    - 照合: 妥当。入力は "x\n" から空への変更で、唯一の行を削除している。Deleting the only line keeps the header ranges valid. に直す。
    - 反映: 反映済み。Deleting the only line に直した。

### internal/tools/edit_diff.go

- `src05-15` 不明瞭、重要度 低、83 行
    - 問題: editHunkRange のコメントは長さ 1 の場合に長さを省略することしか述べておらず、n == 0 のときに max(start-1, 0),0 を返す特別な規則が記載されていません。
    - 根拠: internal/tools/edit_diff.go:88, internal/tools/edit_diff.go:89
    - 提案: diff.go の hunkRange のコメントと同様に、空の範囲（n == 0）では開始行を 1 行前（下限 0）にして ",0" を付ける旨を追記します。
    - 照合: 妥当。コメントは長さ 1 の省略だけを書き、長さ 0 のとき 1 行前の番号と ",0" を返す規則を書いていない。diff.go の hunkRange のコメントと同じ程度に 1 文を足せばよい。
    - 反映: 反映済み。空の範囲は 1 行前から始まり、長さが 0 になることを加えた。

### internal/tools/edit.go

- `src05-14` 誤り、重要度 中、37 行
    - 問題: FsEditInput.Atomic の jsonschema 説明が権限と所有者を保持すると無条件に述べていますが、Windows では replaceAtomically が Chmod をスキップし keepOwner も no-op です。
    - 根拠: internal/tools/atomic.go:55, internal/tools/atomic_windows.go:8
    - 提案: 権限と所有者の保持が非 Windows（Unix 系）環境に限られることを明記します。
    - 照合: 妥当。Windows では権限と所有者を引き継ぐ処理がないのに、説明は無条件に保持すると書いている。fs_write の atomic の説明も同じ文なので一緒に直し、tools.md の手順 3 (日英) も src05-10 と合わせて直す。
    - 反映: 反映済み。fs_edit と fs_write の atomic の説明に、Windows では権限と所有者を引き継がないことを加えた。

### internal/tools/exec.go

- `src06-01` 誤り、重要度 低、353 行
    - 問題: JobStartInput.AuditArgs の doc コメントには Stdin のみ伏せ字にすると書かれているが、実際には Env の値も伏せ字にしている。
    - 根拠: internal/tools/exec.go:355 で CommandSpec.AuditArgs を呼んでおり、同ファイル 287-297 行目で Stdin と Env の値の両方を伏せ字にしている。
    - 提案: コメントを「// AuditArgs redacts Stdin and the values of Env for audit logging.」のように実態に合わせて修正する。
    - 照合: 妥当。JobStartInput.AuditArgs は CommandSpec.AuditArgs を呼び、Stdin と Env の値の両方を伏せる。提案どおりでよい (287 行目の "(the names stay)" と揃えるとよい)。
    - 反映: 反映済み。Stdin と Env の値を伏せる (名前は残る) と書いた。

### internal/tools/file_resource.go

- `src06-02` 誤り、重要度 低、35 行
    - 問題: fileMIME のコメントは「テキストの MIME タイプ」の表と説明しているが、実際にはバイナリ拡張子も含みテキストとバイナリの両方の返却で使われている。
    - 根拠: internal/tools/file_resource.go:43-44 に .png/.jpg/.pdf/.zip/.gz/.tar などのバイナリ拡張子を含み、167 行目で blob 応答の MIME タイプ判定にも使用している。
    - 提案: コメントから「of text」を削除し、ファイルリソースのテキスト・バイナリ両方で使う MIME タイプ表であると明記する。
    - 照合: 妥当。fileMIME は画像、PDF、圧縮ファイルの型も持ち、blob の応答でも使う。提案どおり "of text" を外せばよい。
    - 反映: 反映済み。テキストとバイナリの両方の MIME タイプの表と書いた。

### internal/tools/files_read_bounds_test.go

- `tst03-07` 古い記述、重要度 低、200 行
    - 問題: 「the case of the report」という過去の報告やタスク文書を指す語が説明なしで残っており、コードだけを読む読者にはどの報告か分からない。
    - 根拠: internal/tools/files_read_bounds_test.go:200
    - 提案: 「is the case of the report:」を削り、既定上限を超えるmax_bytes 65537を10バイトのファイルに渡しても誤ったtruncatedやsha256欠落が起きずエラーになることを直接説明する。
    - 照合: 妥当。「the case of the report」が何かはコード内に説明がない。提案どおり、既定の上限を 1 超える max_bytes は小さいファイルでもエラーになる、と直接書く。201 行目の説明は残してよい。
    - 反映: 反映済み。既定の上限を 1 超える max_bytes は小さいファイルでもエラーになると書いた。
- `tst03-08` 食い違い、重要度 低、218 行
    - 問題: コメントは「at the limit」とあるが、219行目で渡している値はlimit / 4 * 3であり、base64では上限に一致するもののtextでは上限(limit)の3/4にすぎない。
    - 根拠: internal/tools/files_read_bounds_test.go:189-192; internal/tools/files_read_bounds_test.go:219
    - 提案: コメントを「at the base64 budget」(または上限以内)に合わせるか、テストでencに応じたmax変数を使うように直す。
    - 照合: 妥当。limit / 4 * 3 は base64 では上限だが、text では上限の 3/4 なので、text で max_bytes を上限ちょうどにした大きいファイルの読み取りは確かめていない。コメントは意図どおりなので、189-192 行目と同じく enc に応じた上限 (text は limit、base64 は limit / 4 * 3) を渡すようにテストを直すのが簡単でよい。
    - 反映: 反映済み (動作の変更に含む)。enc に応じた上限を渡すようにテストが修正済み。

### internal/tools/files_read.go

- `src06-05` 誤り、重要度 中、165 行
    - 問題: wholeFileRead の doc コメントは先頭バイトから EOF まで読んだかどうかを返すと述べるが、in.TailLines を見ていないため tail_lines 指定時でも EOF かつ未切り詰めなら true を返す。将来 readTail が out.sum を設定すると仕様違反になる。
    - 根拠: internal/tools/files_read.go:168-176 は in.TailLines を判定せず、61 行目の仕様（and not tail_lines）に依存している。現在は 366-472 行目の readTail が out.sum を設定しないため sha256 が空になっている。
    - 提案: wholeFileRead 内で in.TailLines > 0 の場合に false を返すようにするか、少なくとも doc コメントで tail_lines は呼び出し側で除外される前提であることを明記する。
    - 照合: 一部妥当。wholeFileRead が TailLines を見ず、tail_lines の指定時にも true を返し得ることは事実。ただし readTail は out.sum を設定しないので sha256 は空のままで、現在の出力は仕様どおりである。コメントに、tail_lines の読み取りは sum を設定しないため sha256 が出ないことを補えば足り、TailLines > 0 で false を返す変更は任意の予防策である。
    - 反映: 反映済み。tail_lines の読み取りは sum を設定しないため sha256 が出ないことを加えた。
- `src06-06` 誤り、重要度 中、232 行
    - 問題: コメントは「最後の改行以降のテキストは行として数えない」と述べているが実際は逆で、この分岐は末尾の改行の後にテキストがない（または空ファイル）場合に余分な空行を作らず EOF にする処理である。
    - 根拠: internal/tools/files_read.go:231 は len(b) == 0 && !lost && errors.Is(err, io.EOF) を判定しており、476-478 行目の readLine のコメントどおり末尾改行なしの最終行テキストは io.EOF と同時に len(b) > 0 で返される。
    - 提案: コメントを「末尾の改行の後にテキストがない場合は余分な行として数えない」旨（例: A trailing newline does not start another line.）に修正する。
    - 照合: 妥当。この分岐は、最後の改行の後に何もない場合 (または空のファイル) に EOF とする処理である。改行のない末尾のテキストは len(b) > 0 で返り、1 行として数えるので、コメントは逆の意味になっている。提案の "A trailing newline does not start another line." でよい。
    - 反映: 反映済み。末尾の改行は次の行を始めない、という説明に直した。

### internal/tools/files.go

- `src06-03` 誤り、重要度 中、82 行
    - 問題: fs_copy の説明文は無条件に権限と mtime を保持すると述べているが、ディレクトリは 0o700 を加えた権限のままになり mtime も保持されない。
    - 根拠: internal/tools/fsops.go:436 ではディレクトリに info.Mode().Perm()|0o700 を渡して元の権限へ戻さず、507 行目の os.Chtimes は copier.file 内でのみ呼ばれておりディレクトリには呼ばれない。
    - 提案: ファイルについては権限と mtime を保持する旨に限定して説明文を書き改めるか、実装側でディレクトリの権限と mtime も復元する。
    - 照合: 妥当。ディレクトリは権限に 0o700 を加えて作るだけで、元の権限にも mtime にも戻さない。既存のディレクトリに重ねる場合は既存の権限のままになる。通常ファイルも権限は作成時の umask の影響を受け、コピー後に Chmod しない。docs/ja/tools.md:1200 は「ファイルの」と限定しており、説明文だけを直すなら "file permissions (less the umask) and mtimes" とする。実装で復元するなら、中身を書き終えた後に深い階層から戻す必要があり、ファイル システムをまたぐ fs_move にも影響する。
    - 反映: 反映済み (動作の変更に含む)。コピー元の権限を設定する動作になり、説明文も file mtimes に限定されている。
- `src06-04` 古い記述、重要度 低、298 行
    - 問題: コメント末尾の「as it did before this check」が検査追加前の挙動への言及（変更履歴）になっている。
    - 根拠: internal/tools/files.go:297-303 のコメントに過去の変更前との比較（before this check）が含まれている。
    - 提案: 「as it did before this check」を削除し、「Chmod then follows the link.」のように現在の動作のみを記述する。
    - 照合: 妥当。"as it did before this check" は変更前の動作との比較であり、現在の仕様の説明ではない。302 行目にも Chmod がリンクをたどる説明があるので、298 行目は "that object matches." で終えてもよい。
    - 反映: 反映済み。変更前との比較を削った。

### internal/tools/fs_du_test.go

- `tst03-09` 不明瞭、重要度 低、93 行
    - 問題: 「never more than a multiple of 512」は意味が通らず(任意の数が512の倍数以下になり得る)、99行目のアサーション(out.Total.Bytes%512 != 0 || out.Total.Bytes == 0)が実際に確かめている「0でない512の倍数」を表せていない。
    - 根拠: internal/tools/fs_du_test.go:99
    - 提案: 「always a non-zero multiple of 512」のように実際のアサーション内容と合う表現に直す。
    - 照合: 妥当。「never more than a multiple of 512」は意味が通らず、検査は合計が 0 でない 512 の倍数であることを確かめている。so the total is a non-zero multiple of 512 のように直す。
    - 反映: 反映済み。合計が 0 でない 512 の倍数になると書いた。

### internal/tools/fsops_cancel_test.go

- `tst03-10` 誤り、重要度 中、62 行
    - 問題: コメントはfs_copyとfs_moveの両方を挙げているが、TestCopyChecksSpaceはfs_copyしか呼んでおらずfs_moveを検証していない。またfs_moveが空き容量を検査するのはファイルシステムをまたぐコピー時のみ(fsops.go:103-114)である。
    - 根拠: internal/tools/fsops_cancel_test.go:63-78; internal/tools/fsops.go:103-114
    - 提案: このテストが検証するfs_copyのみを書くか、実際にfs_moveのクロスファイルシステムケースのテストを追加する。
    - 照合: 妥当。テストが呼ぶのは fs_copy だけで、fs_move が空き容量を調べるのは別のファイル システムへコピーするときだけである。os.Rename は差し替えられず、別のファイル システムも要るので、テストの追加は簡単ではなく、コメントを fs_copy だけに直すのがよい。また make_dirs を指定すると空き容量の検査より先に親ディレクトリを作るので、before writing anything ではなく before copying anything とする。
    - 反映: 反映済み。fs_copy だけを挙げ、before copying anything に直した。

### internal/tools/gitignore.go

- `src06-07` 誤り、重要度 中、16 行
    - 問題: コードは .git/info/exclude を最初に評価して .gitignore に上書きさせているため、実効上の優先順位が Git 本来と逆になっており、「in git order」というコメントは誤りである。
    - 根拠: internal/tools/gitignore.go:75-83 で check(g.extra) を先に評価してから各ディレクトリの .gitignore を上から評価し、71 行目で ignored = !r.negate と後勝ちにしている。Git 本来（gitignore(5)）では .git/info/exclude は .gitignore より優先順位が高い。
    - 提案: 現在の挙動に合わせて「in git order」という記述を改めるか、Git と同じ優先順位にする場合は g.extra の評価を .gitignore の後へ移す。
    - 照合: 採用しない。Git の優先順位は .gitignore のほうが info/exclude より高く (https://git-scm.com/docs/gitignore)、指摘の前提が逆である。コードは info/exclude を先に、.gitignore を後に評価して後勝ちにするので Git と一致し、コメントも正しい。評価順を変えると Git と食い違う。

### internal/tools/help/admin.md

- `mdx01-20` 誤り、重要度 中、98 行
    - 問題: 出力上限の半分を超える値が data_truncated で切り詰められると書かれているが、バイナリ値 (REG_BINARY など) は base64 符号化前に limit / 4 * 3 (出力上限の 3/8) で切り詰められる。
    - 根拠: internal/tools/registry_windows.go:125; internal/tools/registry_windows.go:158
    - 提案: 文字列系は出力上限の半分、バイナリ値は base64 符号化前にその 3/4 (出力上限の 3/8) で切り詰められる旨を明記する。
    - 照合: 採用しない。バイナリ値は元のバイト列の上限が出力上限の 3/8 で、base64 にすると出力上限の半分になります。返すデータの長さで見れば「半分を超える値を切り詰める」は正しく、tools.md、入出力スキーマの説明、テストとも一致しています。

### internal/tools/help/overview.md

- `mdx01-21` 不明瞭、重要度 低、39 行
    - 問題: exec_sudo に NOPASSWD の sudoers 規則が必須のように書かれているが、commands.md の説明どおり、利用者がパスワードを明示した場合は password 引数 (sudo -A) でも実行できる。
    - 根拠: internal/tools/help/commands.md:23
    - 提案: NOPASSWD 規則または利用者指定の password 引数を使う旨が分かる表現に改める。
    - 照合: 妥当。`exec_sudo` は、利用者が明示したパスワードを `password` に渡せば NOPASSWD の規則がなくても実行できるため、「requires」は誤りです。提案どおり、NOPASSWD の規則または利用者が渡す `password` のどちらかが必要と書きます。
    - 反映: 反映済み。NOPASSWD の規則または利用者が渡す password のどちらかが必要と書いた。

### internal/tools/help/windows.md

- `mdx02-03` 不明瞭、重要度 低、5 行
    - 問題: 非表示 UTF-8 コンソールを共有する対象を shell が powershell または pwsh の場合だけと書いていますが、実装では proc.IsPowerShell により argv の先頭が powershell または pwsh（ディレクトリや .exe の有無、大文字・小文字を問わない）の場合も対象になります。同じ行の後半で argv の既定文字コード（utf-8）とフォールバックに触れているため、argv 指定時に共有コンソールを使うのか独自のコンソールを使うのかが読み取りにくくなっています。
    - 根拠: internal/tools/exec.go:153-154; internal/proc/proc.go:54; docs/ja/development.md:745; docs/en/development.md:745
    - 提案: 非表示 UTF-8 コンソールを共有する対象に、argv の先頭が powershell または pwsh の場合（.exe やディレクトリの有無を問わない）も含まれることを明記し、端末からの直接起動時や準備失敗時は PowerShell 自身のコンソールを使う点も合わせて記述してください。
    - 照合: 一部妥当。共有コンソールの対象に、先頭が `powershell` または `pwsh` の `argv` (ディレクトリや `.exe` の有無、大文字・小文字を問わない) が書かれていない点は事実です。端末からの直接起動時と準備の失敗時の動作は同じ行に既に書かれているため、提案のうち追記が必要なのは `argv` の条件だけです。
    - 反映: 反映済み。共有コンソールの対象に、先頭が powershell または pwsh の argv を加えた。
- `mdx02-02` 不明瞭、重要度 中、8 行
    - 問題: 非管理者の SSH ログオンで拒否されるコマンドに tasklist を挙げた直後に代替手段として net_list_listeners を勧めていますが、net_list_listeners の Windows 実装はプロセス名の解決に tasklist /fo csv /nh を呼び出します。tasklist が失敗してもエラーにはならず空のマップを返すため、ソケットと PID は返っても process が欠落する可能性がありますが、その注意書きがありません（net_list_connections も同様に tasklist を使います）。
    - 根拠: internal/tools/listen_windows.go:10-16,51-57; internal/tools/net_conn_windows.go:5-11; internal/tools/admin_host.go:27-43; docs/ja/tools.md:1981,2029
    - 提案: net_list_listeners は内部で tasklist を使ってプロセス名を補うため、非管理者の SSH ログオンで tasklist が拒否された場合はプロセス名が空になり得る旨を書き添えてください。
    - 照合: 妥当。`net_list_listeners` と `net_list_connections` は `tasklist` でプロセス名を補い、失敗すると理由を示さずに `process` を省きます。このため `tasklist` が拒否される接続では、ソケットと PID だけが返ると考えられます (実機では未確認)。文書への注記に加え、`tasklist` に頼らない名前の取得か、取得できなかった旨の通知をコード側で検討する余地があります。
    - 反映: 反映済み (動作の変更に含む)。プロセス名は Toolhelp で取得し、失敗時は note に理由を返すため、注記は不要になっている。
- `mdx02-01` 誤り、重要度 中、28 行
    - 問題: 強制終了時の挙動を「常に設定が残り、次回起動・backscratcher remote-dns cleanup・再起動まで片付かない」と説明していますが、実装では設定追加後に Job Object から離脱させた見張りプロセスを起動し、強制終了の直後に自セッションの NRPT 規則（ルート追加済みかつ他に稼働セッションがない場合はループバックのデフォルト ルートと空の揮発性 DnsPolicyConfig キーも）を削除して名前解決キャッシュを消去します。設定が残るのは見張りプロセスを起動できない場合だけです（実環境の NRPT 規則・ルートでの動作は未検証）。
    - 根拠: internal/remotedns/osconfig_windows.go:285-288; internal/remotedns/watch_windows.go:48,70; internal/remotedns/cleanup_windows.go:215-254; docs/ja/remote-dns.md:225,245,503; docs/en/remote-dns.md:225,245,503
    - 提案: 強制終了時は見張りプロセスが終了直後に片付け、見張りプロセスを起動できなかった場合（外側の Job Object が離脱を許さない環境など）にのみ次回起動・backscratcher remote-dns cleanup・再起動まで設定が残ることを明記してください。
    - 照合: 妥当
    - 反映: 反映済み。強制終了の直後に見張りプロセスが片付け、起動できなかった場合だけ設定が残ると書いた。

### internal/tools/log_file.go

- `src06-08` 誤り、重要度 中、52 行
    - 問題: path のスキーマ説明は path と paths のいずれかが必須と無条件に述べているが、cursor を指定する場合は両方省略できる。
    - 根拠: internal/tools/log_file.go:65 に「path and paths may then be omitted」とあり、231 行目でも in.Path == "" && len(in.Paths) == 0 && in.Cursor == "" のときのみエラーにしている。
    - 提案: 「at least one of path and paths is required unless cursor is set」のように cursor 指定時は省略可能であることを明記する。
    - 照合: 妥当。path と paths がともに空でエラーになるのは cursor もない場合だけである。提案どおり "unless cursor is set" を加えればよい。
    - 反映: 反映済み。path の説明に、cursor を指定した場合は省略できることを加えた。
- `src06-09` 誤り、重要度 低、92 行
    - 問題: skipped の説明は理由を binary、unreadable、corrupt に限定し参照先を warnings のみにしているが、実際には follow 非対応ファイル（events に記録）や時刻未検出ファイルも加算される。
    - 根拠: internal/tools/log_file.go:367-368 および internal/tools/log_follow.go:350-351、433-434 では follow 非対応ファイルで Skipped を増やしつつ warnings ではなく events に記録し、internal/tools/log_merge.go:288-290 では先頭 50 行に時刻がないファイルも Skipped に加算している。
    - 提案: follow 非対応や時刻未検出も含まれる旨と、参照先が warnings または events である旨を説明に追記する。
    - 照合: 妥当。追跡できないファイルは skipped に数えられ、理由は warnings ではなく events に入る。時刻を判定できないファイルも数えられるが、こちらの理由は warnings に入る。docs/ja/tools.md:2336 も時刻の件は書いているが、理由を warnings だけとしているので、events を英語版とともに補う。
    - 反映: 反映済み。skipped の説明に、時刻を判定できないファイルと追跡できないファイル、参照先の events を加えた。
- `src06-10` 誤り、重要度 低、94 行
    - 問題: truncated の説明は一律に offset=next_offset で続行するよう案内しているが、cursor モードでは offset が使えず cursor で続行する必要がある。
    - 根拠: internal/tools/log_file.go:240-241 は cursor と offset > 0 の併用をエラーにしており、cursor モード（followPass）では next_offset も設定されない。
    - 提案: 「continue with offset=next_offset (or cursor when following with cursor)」のように cursor モードでの続行方法を明記する。
    - 照合: 妥当。cursor を指定した呼び出しは offset を受け付けず、next_offset も設定しないので、続きは返された cursor で読む。初回の follow: true は next_offset を返すため、提案のように cursor 指定時に限定した書き方でよい。
    - 反映: 反映済み。truncated の説明に、cursor を指定した場合は返された cursor で続けることを加えた。

### internal/tools/log_follow.go

- `src06-11` 誤り、重要度 高、36 行
    - 問題: ヘッダコメントは max_matches や出力上限で停止した際にカーソルが最後に返した行の直後を指し読み飛ばさないと無条件に述べているが、それは cursor 指定時の followPass だけで、初回 follow: true では末尾を指して読み飛ばす。24-25 行目の「last complete line that was returned」も初回 follow: true や新規追加ファイルの実態と合わない。
    - 根拠: internal/tools/log_follow.go:154-168 の followLogFile は stopped が真でも pos.Off をファイル末尾 end にし pos.Line も countNewlines(ctx, f, 0, end) に設定する。また internal/tools/log_file.go:414-417 は未処理の後続ファイルも末尾から追跡し、96 行目の出力スキーマも「when truncated with cursor」と限定している。
    - 提案: 途中停止時の再開位置保証が cursor 指定時の followPass に限られること、および初回 follow: true と新規追加ファイルでは完了済み行の末尾がカーソルになることをヘッダコメントに明記する。
    - 照合: 妥当。最後に返した行の直後をカーソルにするのは cursor 指定時だけで、初回の follow: true は途中で止まっても、そのファイルと残りのファイルの完結した行の末尾をカーソルにする。初回に返しきれなかった行は、cursor ではなく offset=next_offset で読む。docs/ja/tools.md:2359 も限定がないので、英語版とともに直す。
    - 反映: 反映済み。先頭のコメントで、cursor 指定時と初回の follow のカーソルの位置を分けて書いた。

### internal/tools/log_merge.go

- `src06-12` 不明瞭、重要度 低、64 行
    - 問題: 「after the filters」と複数形で書かれているため grep フィルタも適用済みの行が入るように読めるが、実際には時刻フィルタ（および tail）適用後で非一致行もコンテキスト用に残る。
    - 根拠: internal/tools/log_merge.go:165-167 および 196-198 で queue に入る前に適用するのは s.opt.in(tl.t) の時刻フィルタ（と loadTail の tail）のみで、grep による tl.matched 判定は 242-244 行目の pop 後に行われる。
    - 提案: コメントを「// upcoming lines, after the time filter (and tail)」のように具体化する。
    - 照合: 妥当。queue に入る前に適用するのは時刻の絞り込みと tail だけで、grep に一致しない行も文脈用に残る。提案どおりでよい。
    - 反映: 反映済み。queue のコメントを、tail と時刻の絞り込みの後 (grep は適用前) に直した。

### internal/tools/net_config_linux.go

- `src07-01` 誤り、重要度 高、41 行
    - 問題: コメント (と 77 行目の呼び出し) では /proc/net/route の RTF_REJECT を 0x8 としていますが、Linux の include/uapi/linux/route.h では 0x0008 は RTF_REINSTATE で、RTF_REJECT は IPv4 でも 0x0200 です。この環境は Windows のためカーネル ヘッダー実物は未確認ですが、net_config_linux_test.go:54 も 0x8 が ! に変換されることは検証していません。
    - 根拠: internal/tools/net_config_linux.go:77; internal/tools/net_config_linux_test.go:54
    - 提案: Linux の include/uapi/linux/route.h で RTF_REJECT の値を確認したうえで、IPv4 側も 0x200 に修正して引数を共通化し、コメントとテスト (0x200 が ! になることの確認) を更新してください。
    - 照合: 妥当。Linux の include/uapi/linux/route.h では 0x0008 は RTF_REINSTATE、RTF_REJECT は 0x0200 で、net/ipv4/fib_trie.c の fib_flag_trans は unreachable と prohibit の経路に RTF_REJECT を付ける。現在のコードは IPv4 の拒否経路に "!" を付けない。IPv4 も 0x200 とし、引数 reject をなくしてコメントとテストを直す。parseProcRoute4 に 0201 の行を与えるテストも加えるとよい。
    - 反映: 反映済み (動作の変更に含む)。先行のコミットで 0x200 への変更、コメント、テストが直っている。
- `src07-02` 誤り、重要度 中、57 行
    - 問題: 同じファイルの hexIPv4 のコメント (82 行目) と実装 (90 行目の binary.NativeEndian.PutUint32) はホスト バイト オーダーの整数として復号していますが、parseProcRoute4 のコメントは little-endian hex addresses と書いており矛盾しています。
    - 根拠: internal/tools/net_config_linux.go:82; internal/tools/net_config_linux.go:90
    - 提案: hexIPv4 と同じ表現 (例: host-order hex addresses) に修正してください。
    - 照合: 妥当。hexIPv4 はホストのバイト順の整数として復号し、テストもビッグ エンディアンでは省いている。"host-order hex addresses" に直せばよい。
    - 反映: 反映済み。little-endian を host-order に直した。

### internal/tools/net_conn_linux.go

- `src07-03` 誤り、重要度 中、82 行
    - 問題: internal/tools/listen_linux.go:97-143 の socketOwners は wanted で対象 inode を絞り、procRoot を読み、PID を数値昇順に並べ、全所有プロセス (map[string][]sockOwner) を返します。一方 socketOwnersCtx は wanted を取らず、/proc/[0-9]* を辞書順で走査し、inode ごとに最初に見つけた 1 件だけ (map[string]sockOwner) を返すため、「socketOwners にキャンセル対応を加えたもの」という説明と異なります。
    - 根拠: internal/tools/listen_linux.go:97-143
    - 提案: 対象 inode を絞らないこと、/proc を直接読むこと、辞書順走査のため共有ソケットで最小 PID が保証されないこと、および 1 inode あたり 1 件だけ記録することを正確に記述してください。
    - 照合: 妥当。socketOwnersCtx は対象の inode を絞らず、inode ごとに 1 件だけを返すので、socketOwners に取り消しを加えただけのものではない。Glob の結果は辞書順なので、共有ソケットでは PID 10 が PID 9 より先に選ばれ、net_list_connections の pid が最小の PID とは限らない。コメントを直すだけでもよいが、PID を数値順にするかは動作の選択になる。
    - 反映: 反映済み。socketOwnersCtx のコメントを実際の動作に直し、net_list_connections の出力の pid に説明を加えた。

### internal/tools/net_exchange_read_test.go

- `tst03-11` 古い記述、重要度 低、208 行
    - 問題: 過去の設計記録のテストケース番号「T8」がコメントに残っており、コード内にはその定義がないため読者には番号の意味が分からない。
    - 根拠: docs/prompts/past/261211-backlog-iteration6-design.md:149
    - 提案: 先頭の「T8: 」を削除し、仕様の説明だけを残す。
    - 照合: 妥当。T8 は過去の設計記録のテスト番号で、コード内に定義がない。提案どおり「T8: 」を削り、文頭を A late rejection とする。
    - 反映: 反映済み。T8 を削った。
- `tst03-12` 古い記述、重要度 低、269 行
    - 問題: 過去の設計記録のテストケース番号「T9」がコメントに残っており、コード内にはその定義がないため読者には番号の意味が分からない。
    - 根拠: docs/prompts/past/261211-backlog-iteration6-design.md:150
    - 提案: 先頭の「T9: 」を削除し、仕様の説明だけを残す。
    - 照合: 妥当。T9 は過去の設計記録のテスト番号で、コード内に定義がない。提案どおり「T9: 」を削り、文頭を The server とする。
    - 反映: 反映済み。T9 を削った。

### internal/tools/net_exchange_unix_test.go

- `tst03-13` 古い記述、重要度 低、15 行
    - 問題: 過去の設計記録のテストケース番号「T10」がコメントに残っており、しかも直後のt.Chdir(t.TempDir())に関するパス長の説明に付いているため、元のT10(未読要求のまま切断)と対応がずれて分かりにくい。
    - 根拠: docs/prompts/past/261211-backlog-iteration6-design.md:151
    - 提案: 先頭の「T10: 」を削除し、一時ディレクトリが長くてもソケットパスを短く保つ理由だけを残す。
    - 照合: 妥当。T10 は過去の設計記録のテスト番号 (要求を読まずに閉じる場合) で、コード内に定義がなく、直後のソケット パスの説明とも対応しない。提案どおり「T10: 」を削り、文頭を Keep とする。
    - 反映: 反映済み。T10 を削った。

### internal/tools/net_http.go

- `src07-04` 不明瞭、重要度 低、677 行
    - 問題: openat が必要になる隙間を説明しているのは internal/tools/target.go:40-43 のファイル先頭コメント (および guardOpen の 387-391 行目) であり、bindTargets の doc コメント (103-104 行目) には記述がありません。
    - 根拠: internal/tools/target.go:40-43; internal/tools/target.go:103-104; internal/tools/target.go:387-391
    - 提案: bindTargets ではなく target.go 先頭のコメント (または guardOpen) を指すように表現を修正してください。
    - 照合: 妥当。bindTargets の doc コメントに隙間の説明はなく、説明は target.go の先頭のコメントにある。guardOpen の "the one noted above" もそこを指す。参照先を target.go の先頭のコメントに直せばよい。
    - 反映: 反映済み。参照先を target.go の先頭のコメントに直した。

### internal/tools/net_tls.go

- `src07-05` 古い記述、重要度 低、240 行
    - 問題: waitClientCertVerdict (clientCertVerdict 経由) は net_check だけでなく net_exchange (internal/tools/net_exchange.go:140) からも呼ばれていますが、コメントは net_check のみについて説明しています。
    - 根拠: internal/tools/net_check.go:210; internal/tools/net_exchange.go:140
    - 提案: net_check に限定せず、net_check と net_exchange の共通呼び出しであることに合わせて記述を更新してください。
    - 照合: 妥当。net_exchange も同じ条件 (TLS 1.3 かつ証明書の要求あり) で clientCertVerdict を呼ぶ。両方の呼び出し元の条件として書き、net_exchange では送信の前に待つ理由 (net_exchange.go:135-137) を参照させるとよい。
    - 反映: 反映済み。net_check と net_exchange の両方の条件として書き、送信の前に待つ理由の場所を示した。

### internal/tools/pager.go

- `src07-06` 古い記述、重要度 低、15 行
    - 問題: 括弧内のツール一覧 (fs_list, search_grep, search_find, fs_manifest, reg_read) が古いままです。newPager と pageSlice は svc_list、disk_list、archive_list、container_list、data_query、job_list、log_read_file、net_get_config、net_list_connections、net_list_listeners、net_list_interfaces、proc_inspect、proc_list、sched_list、sqlite_query など多数のツールでも使われています。
    - 根拠: internal/tools/admin.go:197; internal/tools/admin.go:552; internal/tools/archive.go:327; internal/tools/container.go:220; internal/tools/data_query.go:132; internal/tools/exec.go:777; internal/tools/log_file.go:292; internal/tools/log_follow.go:314; internal/tools/net_config.go:89; internal/tools/net_config.go:103; internal/tools/net_conn.go:75; internal/tools/net_system.go:75; internal/tools/net_system.go:176; internal/tools/proc_inspect.go:97; internal/tools/sched.go:122; internal/tools/sqlite_query.go:369; internal/tools/sqlite_query.go:441; internal/tools/system.go:445
    - 提案: 具体的なツール名の列挙は陳腐化しやすいため、一覧・検索・クエリ系ツールのように一般化するか、現在の利用箇所に合わせて更新してください。
    - 照合: 妥当。pager は列挙された 5 つ以外の多くのツールでも使われており、括弧内は全体の一覧に読める。ツール名を並べずに一般化するのがよい。
    - 反映: 反映済み。ツール名の列挙をやめ、一覧を返すツールとして一般化した。

### internal/tools/proc_inspect_linux.go

- `src07-07` 誤り、重要度 低、138 行
    - 問題: 実装 (148 行目) は parts[0] == "0" && parts[1] == "" のとき parts[2] (例: "/user.slice/...") を返しますが、コメントは "0::/user.slice/..." と接頭辞付きで返すかのように記述しています。
    - 根拠: internal/tools/proc_inspect_linux.go:148
    - 提案: 戻り値の例を "/user.slice/..." に修正し、0:: を除いたパス部分だけを返すことが分かるようにしてください。
    - 照合: 妥当。cgroup v2 では parts[2] だけを返すので、戻り値に "0::" は付かない。例を "/user.slice/..." とし、"0::" の行から取ることを書けばよい。
    - 反映: 反映済み。戻り値の例を /user.slice/... とし、0:: の行から取ることを書いた。

### internal/tools/processes_linux.go

- `src07-08` 不明瞭、重要度 低、16 行
    - 問題: clockTicks は起動時刻だけでなく、utime・stime からの CPU 時間計算 (processes_linux.go:39-40 および proc_inspect_linux.go:92-93) にも使われていますが、コメントは起動時刻のみに限定して書いています。
    - 根拠: internal/tools/processes_linux.go:39-40; internal/tools/proc_inspect_linux.go:92-93
    - 提案: used for CPU and start times in /proc/&lt;pid>/stat のように用途を正確に記述してください。
    - 照合: 妥当。clockTicks は utime と stime から CPU 時間を求める計算にも使う。"used for the CPU times and the start time in /proc/<pid>/stat" のように直せばよい。
    - 反映: 反映済み。clockTicks の用途に CPU 時間を加えた。

### internal/tools/prompts.go

- `src07-09` 誤り、重要度 高、181 行
    - 問題: net_get_config が返すのは経路表・DNS サーバー・検索ドメイン・hosts エントリーだけで、プロキシ設定は返しません。この手順に従うエージェントは存在しないプロキシ設定を探すか、未設定と誤認するおそれがあります。
    - 根拠: internal/tools/net_config.go:43-53; internal/tools/net_config_linux.go:16-38; internal/tools/net_config_windows.go:12-32
    - 提案: DNS servers, search domains, routes and hosts entries など実際の出力内容に合わせて修正してください。
    - 照合: 妥当。net_get_config の出力は経路、DNS サーバー、検索ドメイン、hosts で、プロキシの設定はない。"proxy settings" を "hosts entries" に直せばよい。
    - 反映: 反映済み。proxy settings を hosts entries に直した。
- `src07-10` 誤り、重要度 中、182 行
    - 問題: net_list_interfaces はインターフェースの flags・MTU・MAC・IP アドレス・統計情報のみを返し、経路 (route) は返しません。経路は手順 1 の net_get_config で取得します。
    - 根拠: internal/tools/net_system.go:82-90; internal/tools/net_system.go:160-174
    - 提案: and a route to the destination を削除するか、手順 1 で取得した経路と照合する旨に書き換えてください。
    - 照合: 妥当。net_list_interfaces の出力に経路はない。インターフェースの状態とアドレスだけを確かめる文にし、宛先への経路は手順 1 の net_get_config の結果で確かめる文に直す。
    - 反映: 反映済み。経路は手順 1 の結果で確かめる文に直した。
- `src07-11` 不明瞭、重要度 低、183 行
    - 問題: port 省略時 (port == 0) は target がホスト名だけになり、net_check (internal/tools/net_check.go:178-180) は DNS 解決だけを行って TCP 接続を試みません。同じファイルの引数説明 (61 行目) と異なり、本文は無条件で TCP 接続と TLS も確認するように指示しています。
    - 根拠: internal/tools/prompts.go:61; internal/tools/net_check.go:178-180
    - 提案: port > 0 の場合と port 省略時の場合で手順文を分け、省略時は名前解決のみを確認すると記述してください。
    - 照合: 妥当。port を省略すると targets はホスト名だけになり、net_check は名前解決の後に戻るので、tls=true を加えても接続も TLS の確認もしない。省略時は名前解決だけを確かめる文に分け、TCP の確認には host:port が必要なことを添えるとよい。
    - 反映: 反映済み。port の有無で手順 3 の文を分け、省略時は名前解決だけを確かめると書いた (文を分けるため、出力の文を既存の if の中へ移した)。
- `src07-12` 誤り、重要度 中、185 行
    - 問題: TIME_WAIT は能動クローズ後の通常の待機状態であり、多い場合は高頻度の接続開閉やエフェメラル ポート枯渇を示唆しますが、コネクション リークではありません (アプリによるクローズ漏れが疑われるのは CLOSE_WAIT)。
    - 根拠: internal/tools/prompts.go:185
    - 提案: CLOSE_WAIT (アプリ側のクローズ漏れ) と TIME_WAIT (高頻度の接続開閉・ポート枯渇の可能性) の説明を分けて記述してください。
    - 照合: 妥当。TIME_WAIT は先に閉じた側に残る通常の状態で、多くても閉じ忘れを意味しない。閉じ忘れの兆候は CLOSE_WAIT なので、提案どおり 2 つを分けて書く。
    - 反映: 反映済み。CLOSE_WAIT と TIME_WAIT の意味を分けて書いた。
- `src07-13` 誤り、重要度 中、188 行
    - 問題: 185 行目と同様に、TIME_WAIT が多いことをコネクション リークと説明しています。TIME_WAIT は能動クローズ後の通常状態であり、リークの兆候は CLOSE_WAIT です。
    - 根拠: internal/tools/prompts.go:188
    - 提案: CLOSE_WAIT と TIME_WAIT の意味を分けて記述してください。185 行目と説明文を共通化してもよいです。
    - 照合: 妥当。src07-12 と同じ誤りが port 省略時の文にもある。同じ説明に直せばよい。
    - 反映: 反映済み。src07-12 と同じ説明に直した。

### internal/tools/registry.go

- `src07-14` 不明瞭、重要度 低、25 行
    - 問題: internal/tools/registry_windows.go:100-109 では、REG_MULTI_SZ の先頭要素だけで上限 (limit) を超える場合に要素を削除せず、先頭文字列を UTF-8 文字境界で切り詰めます。スキーマ説明の by dropping trailing strings だけではこの挙動が分かりません。
    - 根拠: internal/tools/registry_windows.go:100-109
    - 提案: 先頭要素が単独で上限を超える場合は文字境界で切り詰める旨を補足してください。
    - 照合: 妥当。REG_MULTI_SZ は先頭の文字列だけで上限を超えると、その文字列を文字の境界で切って 1 件だけ返す。スキーマの説明に補い、同じ説明の docs/ja/tools.md:2589 と英語版も直す。
    - 反映: 反映済み。先頭の文字列だけで上限を超える場合は文字の境界で切ることを、スキーマの説明に加えた。

### internal/tools/sample.go

- `src07-15` 古い記述、重要度 低、9 行
    - 問題: sample_ms を使うツール一覧 (sys_get_info, proc_list, proc_inspect, disk_list) から net_list_interfaces (internal/tools/net_system.go:141, 156) が抜けています。
    - 根拠: internal/tools/net_system.go:141; internal/tools/net_system.go:156
    - 提案: 括弧内の一覧に net_list_interfaces を追加してください。
    - 照合: 妥当。net_list_interfaces も validateSampleMS と sampleTwice を使い、速度を測る。一覧に加えればよい。
    - 反映: 反映済み。一覧に net_list_interfaces を加えた。

### internal/tools/search_cursor_test.go

- `tst03-14` 誤り、重要度 低、114 行
    - 問題: 「(after hit b2 or in a/x.txt)」とあるが、cursorTreeではa/x.txtに2件、a.txtに2件あり走査順は決定的なので、MaxMatches: 4のカーソルは常にa.txtのhit b2の直後になり、124行目でもa.txtのhit b2を厳密に期待している。
    - 根拠: internal/tools/search_cursor_test.go:18-19; internal/tools/search_cursor_test.go:124-126
    - 提案: 「or in a/x.txt」を削除し、「(after hit b2)」と断定する。
    - 照合: 妥当。走査順は a/x.txt (2 件)、a.txt (2 件) で、MaxMatches が 4 なのでカーソルは必ず a.txt の hit b2 の直後になり、124 行目もそれを必須としている。提案どおり or in a/x.txt を削る。
    - 反映: 反映済み。or in a/x.txt を削った。

### internal/tools/search_grep.go

- `src08-02` 不明瞭、重要度 低、86 行
    - 問題: LongLineFiles の説明コメントに、複数行検索 (multiline) モードではファイル全体を読むため maxGrepLineBytes の制限が働かず、この値が加算されないことが書かれていない。
    - 根拠: internal/tools/search_grep.go:446 (nextLine に maxGrepLineBytes を渡す); internal/tools/search_grep.go:450 (opt.longLine()); internal/tools/search_grep.go:596 (grepFileMultilineStatus は io.ReadAll で全体を読み opt.longLine を呼ばない)
    - 提案: 行単位の検索でのみ数える (multiline モードでは対象外) 旨をコメントに追記する。
    - 照合: 妥当。longLine を呼ぶのは行単位の grepFileStatus だけで、multiline はファイル全体を照合するため数えません。multiline では 1 MiB より後ろも照合するので、動作は正しく、コメントに「行単位の検索だけ」と補えば足ります。docs/ja/tools.md の説明 (その行の 1 MiB より後ろを照合しなかったファイル数) は動作と合っています。
    - 反映: 反映済み。行単位の検索だけで数えることをコメントに加えた。
- `src08-01` 参照切れ、重要度 低、425 行
    - 問題: 存在しない識別子 DetectUTF16 を参照している。実際の関数は非公開の detectUTF16 であり、fileEncoding からは textenc.Choice.Detect 経由で呼ばれている。
    - 根拠: internal/textenc/textenc.go:124 (func detectUTF16); internal/textenc/textenc.go:306 (func (c Choice) Detect); internal/tools/search_grep.go:586 (ch.Detect(head))
    - 提案: (DetectUTF16) を (textenc.Choice.Detect / detectUTF16) など実在する名前に直すか、括弧ごと削る。
    - 照合: 妥当。DetectUTF16 という識別子はなく、実際の関数は非公開の detectUTF16 です。grepFileStatus は fileEncoding から textenc.Choice.Detect を呼びます。(see fileEncoding) のように、同じファイルの関数を指す書き方でも足ります。
    - 反映: 反映済み。存在しない DetectUTF16 を fileEncoding への参照に直した。

### internal/tools/sqlite_query.go

- `src08-03` 誤り、重要度 中、94 行
    - 問題: 関数呼び出し (AuthFunction) をすべて許可しているように読めるが、実際には load_extension だけを拒否している。
    - 根拠: internal/tools/sqlite_query.go:100 (case sqlite.AuthFunction:); internal/tools/sqlite_query.go:101 (if strings.EqualFold(arg2, "load_extension") { return sqlite.AuthorizerDeny })
    - 提案: functions except load_extension のように、load_extension を拒否することをコメントに明記する。
    - 照合: 妥当。AuthFunction は load_extension だけを拒否し、ほかの関数を許可します。コメントは関数をすべて許可するように読めるため、functions except load_extension と書くのが正しい内容です。docs/ja/tools.md は拒否することを説明済みです。
    - 反映: 反映済み。load_extension を除くことをコメントに加えた。

### internal/tools/sysinfo_linux.go

- `src08-04` 誤り、重要度 中、127 行
    - 問題: コメントは「このプロセスの cgroup のメモリ上限」と述べているが、実装は固定のルートパス 2 件しか読んでおらず、cgroup 名前空間がない環境や子 cgroup ではプロセスの cgroup の上限を取得できない。
    - 根拠: internal/tools/sysinfo_linux.go:130 (固定の /sys/fs/cgroup/memory.max と /sys/fs/cgroup/memory/memory.limit_in_bytes のみ読む); internal/tools/cgroup_linux.go:20 (readCgroupInfo は /proc/self/mountinfo と /proc/self/cgroup からプロセスの cgroup と親をたどる)
    - 提案: 固定の cgroup ルートパスを読む挙動に合わせてコメントを修正するか、readCgroupInfo の結果と整合させる。
    - 照合: 妥当。固定の 2 つのパスだけを読むため、プロセスが子の cgroup にいて cgroup namespace がない場合は、その cgroup の上限を返しません。同じ sys_get_info の cgroup.memory_max_bytes は、プロセスの cgroup から上の階層までの最小値を返すので、2 つの項目が食い違うことがあります。コメントは「/sys/fs/cgroup の最上位 (コンテナーの中ではそのコンテナーの cgroup) の上限」と直すのが正しく、動作を変えるなら readCgroupInfo の値から求める方法があります。
    - 反映: 反映済み。コメントとスキーマの説明を /sys/fs/cgroup の最上位の上限に直し、プロセスの cgroup の上限の項目を示した。

### internal/tools/system.go

- `src08-05` 不明瞭、重要度 低、68 行
    - 問題: user 引数で root 以外のユーザーを指定できるにもかかわらず、the root command と書かれている。
    - 根拠: internal/tools/system.go:70 (if in.User != "" { argv = append(argv, "-u", in.User) })
    - 提案: the root command を the elevated command または the command に直す。
    - 照合: 妥当。user を指定すると、コマンドは root ではなくそのユーザーで動きます。一方、停止に使う Elevation.Argv には -u が入らないため、kill は root として実行します。the command とし、kill は sudo で root として実行すると書くと正確です。
    - 反映: 反映済み。the command に直し、停止は常に root として行うことを書いた。
- `src08-06` 誤り、重要度 低、384 行
    - 問題: macOS などその他 OS で ps を使う経路と sort 引数による並べ替え (memory、cpu、cpu_percent、start_time) が反映されておらず、Linux と Windows だけで PID 順固定のように読める。
    - 根拠: internal/tools/processes_other.go:19 (listProcesses が ps を実行); internal/tools/system.go:450 (sortProcesses が pid 以外のキーでも並べ替える)
    - 提案: その他の OS では ps を使うことと、既定が PID 順で sort に従って並べ替えることを記述する。
    - 照合: 妥当。Linux と Windows 以外では ps を読み、結果は sort に従って並べ替えます。既定が pid 順です。
    - 反映: 反映済み。その他の OS の ps と、sort による並べ替え (既定は pid 順) を書いた。
- `src08-07` 古い記述、重要度 低、471 行
    - 問題: 実装は RFC 3339 をパースして ta.Compare(tb) で時刻順に比較しており、パースに失敗したときだけ文字列比較にフォールバックしている。コメント前半は実装と合っていない。
    - 根拠: internal/tools/system.go:481 (time.Parse(time.RFC3339, a.StartTime)); internal/tools/system.go:484 (strings.Compare はパース失敗時のみ); internal/tools/system.go:486 (ta.Compare(tb))
    - 提案: RFC 3339 としてパースして時刻順で比較し、パースできない場合だけ文字列比較にフォールバックする旨に書き直す。
    - 照合: 妥当。実装は両方を time.Parse で解釈して時刻で比べ、どちらかを解釈できないときだけ文字列で比べます。コメントの後半 (開始時刻のないプロセスは最後) は正しいので残します。
    - 反映: 反映済み。時刻として比べ、解釈できないときだけ文字列で比べると書いた。

### internal/tools/target.go

- `src08-08` 古い記述、重要度 低、17 行
    - 問題: 過去のバックログ管理番号 BL-003 がソースコードのコメントに残っている。
    - 根拠: docs/prompts/past/261223-symmetry-followup-validation.md:577 (BL-003 は過去の作業記録のバックログ番号)
    - 提案: (BL-003) を削除し、// Target binding has two layers. とする。
    - 照合: 妥当。BL-003 は案件ごとに振り直す残課題の番号で、過去の記録に同じ番号の別の課題が複数あり、コードからは特定できません。internal と cmd の Go コードで BL- の番号があるのはこの 1 か所だけなので、括弧ごと削るのが適切です。
    - 反映: 反映済み。(BL-003) を削った。

### internal/tools/textlines.go

- `src08-09` 古い記述、重要度 低、16 行
    - 問題: ヘルパーの共有先ツール一覧が古く、実際には fs_read、ファイルリソース、data_query、sqlite_query、container_logs、search_grep などからも使われている。
    - 根拠: internal/tools/files_read.go:78 (openRegular); internal/tools/file_resource.go:135 (openRegular); internal/tools/data_query.go:165 (openRegular); internal/tools/sqlite_query.go:273 (requireRegular); internal/tools/container.go:388 (clipBytes); internal/tools/search_grep.go:434 (ctxReader)
    - 提案: 限定的なツール名の列挙をやめて共通の読み取りヘルパーとして説明するか、現在の主な呼び出し元に合わせて更新する。
    - 照合: 妥当。openRegular、requireRegular、clipBytes、ctxReader は、列挙された 4 つのほかに fs_read、ファイル リソース、data_query、sqlite_query、container_logs、search_grep、edit.go からも使います。呼び出し元は増えるため、ツール名の列挙をやめる案が適切です。
    - 反映: 反映済み。ツール名の列挙をやめ、ファイルとストリームを読むツールの共通の処理とした。

### internal/tools/tools.go

- `src08-10` 古い記述、重要度 低、82 行
    - 問題: files グループの説明が fs_* のみになっており、同じグループに含まれる data_query、sqlite_query、archive_list、archive_read が抜けている (groups の説明文字列はコードからは参照されていない)。
    - 根拠: internal/tools/data_query.go:35 (groupFiles); internal/tools/sqlite_query.go:33 (groupFiles); internal/tools/archive.go:94 (groupFiles); internal/tools/archive.go:101 (groupFiles); internal/tools/system.go:332 (g[0] のみ参照)
    - 提案: data_query、sqlite_query、archive_* を含めた説明に更新する。未使用の説明文字列であればスライス構成を整理してもよい。
    - 照合: 妥当。files グループには data_query、sqlite_query、archive_list、archive_read も登録されています。groups を使うのは enabledGroups だけで、説明の文字列はどこにも出力しません。説明を直すより、名前だけの一覧にして説明を消すほうが、再び古くなりません。
    - 反映: 反映済み (動作の変更に含む)。先行のコミットで説明の文字列が削られ、名前だけの一覧になっている。
- `src08-11` 古い記述、重要度 低、85 行
    - 問題: net グループの説明に net_get_config (ルーティングテーブル、DNS 設定、hosts ファイル) が抜けている。
    - 根拠: internal/tools/register_sysinfo.go:16 (net_get_config を groupNet に登録)
    - 提案: ルーティング、DNS 設定、hosts ファイル取得 (net_get_config) を説明に加える。
    - 照合: 妥当。net グループの net_get_config (経路、DNS の設定、hosts) が説明にありません。この文字列も出力には使わないため、src08-10 とまとめて、説明を消すか直すかを決めるのが適切です。
    - 反映: 反映済み (動作の変更に含む)。先行のコミットで説明の文字列が削られ、名前だけの一覧になっている。

### internal/transfer/proto.go

- `src08-12` 不明瞭、重要度 低、12 行
    - 問題: パッケージコメントの manifest の説明に、除外されたエントリ (KindExcluded) の entry フレームが抜けている。
    - 根拠: internal/transfer/proto.go:54 (KindExcluded = "excluded"); internal/transfer/target.go:319 (send(Entry{Kind: KindExcluded, Path: rel}))
    - 提案: file, directory, link, excluded or other のように除外エントリも含める。
    - 照合: 妥当。除外した項目も KindExcluded の entry フレームとして送ります。除外したディレクトリは 1 件だけ送り、その下は送りません。提案のとおり excluded を加えます。
    - 反映: 反映済み。excluded を加えた。
- `src08-13` 不明瞭、重要度 低、112 行
    - 問題: pull 応答のヘッダーにも Offset が設定されるが、コメントでは push のフィールドとしてしか説明されていない。
    - 根拠: internal/transfer/target.go:400 (Header{Size: info.Size(), Mode: mode, ModTime: modTime, Offset: req.Offset})
    - 提案: pull の説明にも offset (再開位置) を加える。
    - 照合: 妥当。pull の応答のヘッダーにも、要求の Offset をそのまま入れます。なお、接続元の Pull はヘッダーの値を使わず、Push だけが Offset を照合します。コメントには、pull では要求の offset を返すと書けば足ります。
    - 反映: 反映済み。pull では要求の offset を返すことを加えた。
- `src08-14` 誤り、重要度 中、180 行
    - 問題: frameWriter のコメントは entry フレームと data フレームの両方がバッファリングされると述べているが、writeData は毎回 flush() を呼んでいる。バッファに残るのは entry フレームだけである。
    - 根拠: internal/transfer/proto.go:216 (writeData のコメント); internal/transfer/proto.go:221 (return fw.flush())
    - 提案: 制御フレームとデータフレームは毎回フラッシュされ、バッファリングされるのは entry フレームだけである旨に修正する。
    - 照合: 妥当。writeData はデータ フレームごとに flush します。flush しないのは manifest の entry フレームだけで、64 KiB のバッファーが埋まるか、次の制御フレーム (trailer) を書くまで残ります。提案のとおり直し、entry がいつ送られるかも書くと正確です。
    - 反映: 反映済み。バッファーに残るのは manifest の entry だけで、いつ送るかも書いた。

### Makefile

- `scr02-12` 誤り、重要度 低、139 行
    - 問題: ci.yml は vet と test のターゲットを呼ばず go vet ./... と go test -count=1 -v ./... を直接実行しています。また make check には cover、シェル補完の検査、engine-range.test.py などコンテナーや sudo を要しない Linux ジョブの検査も含まれていません。
    - 根拠: .github/workflows/ci.yml:35, 42, 63, 89, 273
    - 提案: CI が同じ検査を使うこと (vet と test は直接実行) と、cover・シェル補完・engine-range.test.py は make check に含まれないことが分かる表現に直してください。
    - 照合: 妥当。CI は go vet と go test を直接実行し (docs/ja/development.md 417 行目には記載済み)、シェル補完の確認、engine-range.test.py、cover は make check に入っていません。docs/ja/development.md の 33 行目と 62 行目、ci.yml 27 行目のコメントも同じ範囲の説明なので、合わせて直します。
    - 反映: 反映済み。Makefile、ci.yml 27 行目、development.md の 33、62、417 行目 (日英) で、make check の範囲と含まない検査を直した。

### README.md

- `mdx01-15` 食い違い、重要度 低、187 行
    - 問題: 日本語版 (415 行目) は dist/ と .agents/skills/backscratcher-connect/bin/ の両方に「実行ファイルと名前解決アダプターを同梱」と記載しているが、英語版はディレクトリ名だけで名前解決アダプターの同梱を省略している。
    - 根拠: README.md:415
    - 提案: 日本語版に合わせて、英語版でも prebuilt binaries and remote DNS adapters を含む旨を記載する。
    - 照合: 妥当。日本語版は 2 つのディレクトリの両方に実行ファイルと名前解決アダプターを同梱すると書いていますが、英語版はディレクトリ名だけです。`make dist` は両方をスキルの `bin/` へ複製するため、日本語版が正しく、英語版に補います。
    - 反映: 反映済み。英語版に、両方のディレクトリへの実行ファイルと名前解決アダプターの同梱を書いた。
- `mdx01-16` 食い違い、重要度 低、205 行
    - 問題: client.md の説明が bridge、connect、session、call、tools の 5 つだけで、docs/ja/client.md が仕様を定義している profile と register が抜けている。
    - 根拠: docs/ja/client.md:6; docs/ja/client.md:14-15
    - 提案: docs/ja/client.md に合わせて profile と register を追記する。
    - 照合: 妥当。client.md は `profile` と `register` も定義していますが、この行の列挙にありません。提案どおり追記し、README.md と docs/README.md の日英 4 か所を同時に直します。
    - 反映: 反映済み。README.md の英語の表に profile と register を加えた。
- `mdx01-17` 食い違い、重要度 低、433 行
    - 問題: 日本語版でも client.md の説明が bridge、connect、session、call、tools の 5 つだけで、docs/ja/client.md が定義している profile と register が抜けている。
    - 根拠: docs/ja/client.md:6; docs/ja/client.md:14-15
    - 提案: docs/ja/client.md に合わせて profile と register を追記する。
    - 照合: 妥当。client.md は `profile` と `register` も定義していますが、この行の列挙にありません。提案どおり追記し、README.md と docs/README.md の日英 4 か所を同時に直します。
    - 反映: 反映済み。README.md の日本語の表に profile と register を加えた。

### scripts/check-completion.sh

- `scr03-05` 規則違反、重要度 低、120 行
    - 問題: docs/ja/development.md および docs/en/development.md では # shellcheck disable=SCxxxx に理由コメントを添える規定だが、この行には理由がない (Makefile の check-shellcheck 自体は .agents/skills/*.sh のみが対象)。
    - 根拠: docs/ja/development.md:432; docs/en/development.md:432; Makefile:188; scripts/measure-forward-share.sh:150
    - 提案: $argv[1] は bash ではなく fish が展開する変数であることを示す理由コメントを同じ行に添える。
    - 照合: 妥当。無効化の指示に理由を添える規則は対象のフォルダーを限っておらず、この行には理由がありません。$argv[1] を展開するのは fish なので、提案のとおり同じ行に理由を加えます (make check-shellcheck は scripts/ を検査しません)。
    - 反映: 反映済み。shellcheck を無効にする理由を同じ行に加えた。

### scripts/measure-forward-share.sh

- `scr03-06` 不明瞭、重要度 低、5 行
    - 問題: transfer_push のファイルサイズが 64 MiB と固定のように書かれているが、実際には環境変数 BACKSCRATCHER_TEST_SIZE_MIB (既定 64) で変更できる。
    - 根拠: scripts/measure-forward-share.sh:23,57,320
    - 提案: 64 MiB が既定値であることを明記する (例: 64 MiB by default)。
    - 照合: 採用しない。同じ冒頭コメントの 23 行目に、BACKSCRATCHER_TEST_SIZE_MIB で変更でき、既定が 64 であることが書かれています。5 行目は既定の動作の説明として読めます。
- `scr03-07` 誤り、重要度 中、7 行
    - 問題: スクリプトは 1 行だけ出力すると書かれているが、実際には host / client / rate / sshd / ok の各行も出力する。さらに share: 行には 8 行目の項目に加えて size_mib / parallel / compress / forward_data が含まれ、BACKSCRATCHER_TEST_COMPRESS 指定時は別の compression: 行も出力される。
    - 根拠: scripts/measure-forward-share.sh:135-137,147,296,314,350-352
    - 提案: 環境・進捗行も出力されること、share: 行の実際の全項目、および BACKSCRATCHER_TEST_COMPRESS 指定時に別の compression: 行が出ることをコメントに反映する。
    - 照合: 妥当。実際には host、client、rate、sshd、ok の各行も標準出力に出し、share: の行には size_mib、parallel、compress、forward_data も含まれます。「結果は share: で始まる行に出す」とし、項目を実装に合わせます。
    - 反映: 反映済み。ほかの行も出力することと、share: の行の全項目、計測の範囲を書いた。
- `scr03-08` 誤り、重要度 中、25 行
    - 問題: BACKSCRATCHER_TEST_COMPRESS を指定すると share: 行の末尾に session status の圧縮合計が付くと説明しているが、実際の出力では share: 行とは別の次の行に compression: ... として出力される。
    - 根拠: scripts/measure-forward-share.sh:350-352; docs/ja/development.md:391
    - 提案: share: 行の末尾ではなく、share: 行の後に別の compression: 行として session status の圧縮合計を出力する旨に修正する。
    - 照合: 妥当。圧縮の合計は share: の行の末尾ではなく、次の行に compression: で始まる別の行として出力されます。提案のとおりに直します。
    - 反映: 反映済み。圧縮の合計は share: の次の行に出ると書き直した。
- `scr03-09` 古い記述、重要度 低、90 行
    - 問題: このスクリプトでは BACKSCRATCHER_SSH_OPTS を設定も参照もしていない (ssh-e2e.test.sh のコメントがそのまま残っている)。ここでは ssh -F "$T/ssh_config" を用い、設定ファイル内のパスも引用符で囲まれている。
    - 根拠: scripts/measure-forward-share.sh:260,264,269,291,310; .agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh:92,281
    - 提案: BACKSCRATCHER_SSH_OPTS への言及を削除するか、別の理由で空白なしのパスが必要ならその理由に書き換える。
    - 照合: 妥当。このスクリプトは BACKSCRATCHER_SSH_OPTS を使わず、$T を使うパスは引数でも ssh の設定ファイルでも引用符で囲まれています。空白を避ける別の理由は見当たらないため、コメントを削除します。
    - 反映: 反映済み。BACKSCRATCHER_SSH_OPTS のコメントを削った。
- `scr03-10` 誤り、重要度 中、326 行
    - 問題: 転送を開始してからベースラインを取ると書かれているが、実際にはベースライン (link0、sink0、t0) を先に取得してから transfer_push を開始しており、直後の 327 行目 (ベースライン前は送信側だけが負荷) とも矛盾する。
    - 根拠: scripts/measure-forward-share.sh:327,331-334
    - 提案: 送信側を先に起動して接続を受け付けさせ、ベースラインを取得してから転送を開始するという実際の順序に合わせてコメントを修正する。
    - 照合: 妥当。実際の順序は、送信側の起動、3 秒の待機、基準値の取得、transfer_push の開始です。提案のとおり、基準値を取ってから転送を始めると書きます。
    - 反映: 反映済み。基準値を取ってから転送を始めると書き直した。
- `scr03-11` 誤り、重要度 中、336 行
    - 問題: コメントは sink を先に読むと述べているが、直後のコードでは link1=$(up_bytes) を先に読み、次に sink1=$(sink_bytes) を読んでいる (link0/sink0 も同様)。なお更新間隔は relay.py が 0.5 秒、sink.py が 0.2 秒のため「最大 0.5 秒遅れ」自体は成立する。
    - 根拠: scripts/measure-forward-share.sh:200,222,331-332,338-339
    - 提案: コメントを実際の読み取り順に合わせる。もしコンテナー exec の遅延を避けて sink を先に読むのが意図であれば、338-339 行目 (および 331-332 行目) の順序を入れ替える。
    - 照合: 妥当。コードは転送の前も後も link、sink の順に読み、コメントの「sink を先に」と逆です。前後で順序が同じため読み取りの遅れはほぼ打ち消し合うので、コードは変えずコメントを直せば足ります。別に、転送後の sleep 1 の間は送信側だけが動き、その分も両方の値に入るため、9-10 行目の「over the time the transfer took」も正確ではなく、転送が短いほど forward が大きめに出ます。
    - 反映: 反映済み。読み取りの順を link、sink と書き直した。

### scripts/skill-lib/posix.sh

- `scr03-12` 誤り、重要度 低、35 行
    - 問題: plain word と空白だけからなる文字列はそのまま出力され、ssh の結合により次のホストが同じテキストを受け取ると書かれているが、(1) 空文字列や空白のみの文字列は 39-44 行目の分岐で sh_quote されて単一引用符で囲まれる、(2) 先頭・末尾の空白や連続した空白はそのまま出力されるため、中継のシェルの語分割と ssh の単一空白結合で空白が失われ、同じテキストは届かない。
    - 根拠: scripts/skill-lib/posix.sh:39-48; .agents/skills/backscratcher-connect/tests/remote.test.sh:99
    - 提案: 空文字列や空白のみの文字列は sh_quote すること、およびそのまま出力して同じテキストが保たれるのは非空の plain word を単一の空白で区切った場合のみであることをコメントに明記する。
    - 照合: 一部妥当。空文字列と空白だけの文字列を引用符で囲むこと、連続する空白や前後の空白が中継のシェルと ssh の結合で 1 つになるか消えることは事実で、「the same text」は文字どおりには成り立ちません。ただし対象は引用符を含まない語だけで、最後のシェルでも空白で分割されるため、届く語の並びは変わりません。「同じ語の並びが届く」と直し、空白だけの場合を加えます。変更は scripts/skill-lib/posix.sh で行い、各スキルの写しにも反映します。
    - 反映: 反映済み。同じ語の並びが届くことと空白だけの場合を書き、写し 3 つにも同じ変更を入れた。
