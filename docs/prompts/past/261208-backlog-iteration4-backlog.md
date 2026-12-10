<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-10 18:19 JST
最終更新エージェント: claude code (back-main-wsl、session_01KJc53QAim6qMCffmtcktoD)
稼働 OS: Linux (WSL)
上流文書: 261208-backlog-iteration4-overview.md (全体管理文書)、261208-backlog-iteration4-discussion.md (検討用 Markdown)、261208-backlog-iteration4-lightadr.md (簡易 ADR)、261208-backlog-iteration4-design.md (最終仕様)、261208-backlog-iteration3-backlog.md (対策元の残課題一覧)。未作成の場合や、削除されている場合があります。
下流文書: 継続案件 `261210-backlog-iteration5` の 261210-backlog-iteration5-overview.md (全体管理文書)、261210-backlog-iteration5-discussion.md (検討用 Markdown)、261210-backlog-iteration5-design.md (最終仕様)、261210-backlog-iteration5-backlog.md (転記先の残課題一覧)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。この文書は、案件の終わり (作業 WBS の 4.26) に、対策元の未対処の項目の転記を含めて再構築し、整理済みです。
-->

# 261208 残課題対策 4 残課題一覧

ファイル名: `261208-backlog-iteration4-backlog.md`

## 案件の識別

案件名: `261208-backlog-iteration4`  
作成日: `2026-12-08`  
整理状態: 整理済み

この文書は、案件 `261208-backlog-iteration4` の残課題 12 件を記録します。この案件の作業中に見つけた事項と、対策元 [261208-backlog-iteration3-backlog.md](261208-backlog-iteration3-backlog.md) のうち対象にしなかった項目と未対処の項目を、案件の終わりに転記して整理しました。この案件の作業中に解消した事項は含みません。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-152 | 転送の、更新時刻による比較、往復の削減、空のディレクトリなどの扱い (BL-045 の残り) | 対策元からの再編 / 機能追加 | 低 | 一部を次フェーズへ転記 |
| BL-153 | ネットワーク ツールの STARTTLS と UDP (BL-048 の残り) | 対策元からの再編 / 機能追加 | 低 | 容認 (文書に記載) |
| BL-154 | シェルに依存しない起動オプションの渡し方 | 検討時見送り / 機能追加 | 中 | 対応済み |
| BL-155 | 遅い SSH の経路での MCP の送信の割合 (送信の先読み) | 過去 backlog からの転記 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-156 | mTLS のサーバーへのクライアント証明書なしの `net_exchange` がエラーにならない | 作業中摘出 / 不具合 | 低 | 対応済み |
| BL-157 | Windows で PATH の先頭に別の ssh があると Remote - SSH が別の設定を読む | 作業中摘出 / 文書 | 中 | 対応済み |
| BL-158 | Copilot CLI を接続先に入れるときの宛先が、VS Code スキルの許可の一覧にない | 作業中摘出 / 文書 | 中 | 対応済み |
| BL-159 | code-server のターミナルに NO_PROXY がない | 作業中摘出 / 不具合 | 中 | 対応済み |
| BL-160 | Windows の接続先で Copilot Chat がターミナルのコマンドで取得すると HTTP がプロキシを通らない | 作業中摘出 / 文書 | 低 | 対応済み |
| BL-161 | ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19) | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-162 | 中継のシェルが評価する入れ子の経路 (W-13) が未検証 | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-163 | Windows の接続先での `winget` の `--proxy` (W-15) が未検証 | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |

## BL-152 転送の、更新時刻による比較、往復の削減、空のディレクトリなどの扱い (BL-045 の残り)

### 概要と問題点

- **現状の事象**: `transfer_push` と `transfer_pull` について、次の 3 点は、この案件では実施しません。
    - 更新時刻を保持しないこと。変更のないファイルの判定は、両端で全体の SHA-256 を計算して行います。変更のない大きなツリーの再同期でも、両端のディスクの全体を読みます (回線は使いません)。
    - 小さなファイルが多い場合に、ファイルごとに往復が要ること。
    - 空のディレクトリとシンボリック リンクを転送しないことと、転送先の余分なファイルを削除しないこと (文書化された制限です)。
- **本来あるべき姿**: 未定です。需要があれば、範囲を決めます。

### 経緯と見送り理由

- **摘出契機**: 対策元 [261208-backlog-iteration3-backlog.md](261208-backlog-iteration3-backlog.md) の BL-045 のうち、再開のほかの範囲です。
- **今回の見送り理由**: Q-010 の回答で、再開 (A、B) だけを実施すると決まったためです。更新時刻による比較は、節約できるのがディスクの読み取りだけで、内容が違うのに「変更なし」と判定する場合があり、接続先のツールの入力と出力も変わります。ほかの 2 点は、転送の仕様を広げる変更です。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象外です。残課題に残すかを Q-003 で確認中です ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、Q-003 の回答で、点 1 (更新時刻) と点 3 (空のディレクトリ、シンボリック リンク、転送先にだけあるファイル) を継続案件の残課題一覧へ転記し、点 2 (ファイルごとの往復) は容認として閉じると決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、案件 `261210-backlog-iteration5` の終わりに、点 1 と点 3 を BL-164 として [261210-backlog-iteration5-backlog.md](../current/261210-backlog-iteration5-backlog.md) へ転記し、点 2 は容認として閉じました。状態を「一部を次フェーズへ転記」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/wire/wire.go` の `ManifestEntry`、`internal/tools/search.go` の `fs_manifest`、`internal/tools/files.go` の `fs_write`
- **放置した場合のリスク**: 大きなツリーの再同期に、両端のディスクの読み取りの時間がかかります。小さなファイルが多いツリーの転送に、往復の時間がかかります。

### 推奨される対応策

- **恒久対応案**: 需要が確かめられた点から、仕様を決めます。更新時刻による比較は、既定を SHA-256 のままにし、引数で選ぶ形が考えられます。
- **参考情報**: 検討用 Markdown の Q-010、簡易 ADR の LADR-007

## BL-153 ネットワーク ツールの STARTTLS と UDP (BL-048 の残り)

### 概要と問題点

- **現状の事象**: `net_exchange` と `net_check` は、STARTTLS (SMTP、IMAP、PostgreSQL などの、平文で始めて TLS に切り替える手順) と、UDP に対応していません。
- **本来あるべき姿**: 未定です。対策元は、「需要に応じて検討します」としています。

### 経緯と見送り理由

- **摘出契機**: 対策元 [261208-backlog-iteration3-backlog.md](261208-backlog-iteration3-backlog.md) の BL-048 のうち、TLS の引数と接続先の指定のほかの範囲です。
- **今回の見送り理由**: Q-004 の回答で、A、B、C だけを実施すると決まったためです。STARTTLS は、プロトコルごとの手順の仕様が要ります。UDP は、応答の待ち方の仕様が要ります。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象外です。残課題に残すかを Q-004 で確認中です ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、Q-004 の回答で、容認として閉じ、継続案件の残課題一覧へ転記しないと決まりました。対応しないことを文書の制限に書くかを、継続案件の Q-013 で確認中です。2026-12-10、Q-013 の回答で、継続案件の作業で文書の制限に書くと決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、PR-03 (#222) で、`net_exchange` と `net_check` が UDP と STARTTLS に対応しないことを文書に書きました。 2026-12-10、案件 `261210-backlog-iteration5` の終わりに、容認として閉じました。状態を「容認 (文書に記載)」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_exchange.go`、`internal/tools/net_check.go`
- **放置した場合のリスク**: STARTTLS のサービスの証明書と、UDP のサービスの到達性を、ネットワーク ツールでは確かめられません。`exec_run` で、接続先のコマンド (`openssl s_client -starttls` など) を使う必要があります。

### 推奨される対応策

- **恒久対応案**: 需要が確かめられたプロトコルから、仕様を決めます。
- **参考情報**: 検討用 Markdown の Q-004、簡易 ADR の LADR-004

## BL-154 シェルに依存しない起動オプションの渡し方

### 概要と問題点

- **現状の事象**: 接続先の `backscratcher` の起動オプションは、接続先のログイン シェルを経て渡ります。値に空白や引用符を含む場合、シェルごとに引用の仕方が違い (`probe.sh` の `BACKSCRATCHER_PROBE_QUOTE`)、Windows PowerShell 5.1 では値の中の `"` が子プロセスに残らないため、利用者が `\"` と書く必要があります (`session-env.md`)。CI の `ssh-windows` ジョブ (PR-05) で、Windows PowerShell 5.1 だけ `"q"` が `q` で届くことを確かめました。
- **本来あるべき姿**: どの接続先のシェルを経ても、同じ書き方で同じ値が届きます。利用者が環境ごとに引数の与え方を変えずに済みます。

### 経緯と見送り理由

- **摘出契機**: PR-05 の CI の結果から Q-017 を追加し、ユーザーの回答「そもそもの話、外部から環境ごとに違う引数の与え方をすることは避けたいが、backscratcher内部でエスケープするなどして差異を吸収することはできないのか」を受けて、Q-018 で扱いを確認しました。
- **今回の見送り理由**: Q-018 の回答 (B: 残課題にする) によります。backscratcher の内部でのエスケープでは吸収できません (Windows PowerShell 5.1 が組んだコマンド ラインは、元の値に戻せない場合がある)。渡し方を変える機能の追加は、形式、互換性、補助のコマンドの設計の判断を含むため、次の案件で決めます。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象に決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、最終仕様 ([261210-backlog-iteration5-design.md](../current/261210-backlog-iteration5-design.md)) を作成し、対応中にしました。 2026-12-10、PR-01 (#223) で `--args-b64` と `backscratcher args` を、PR-02 (#224) で `probe.sh` の `--args-b64` への切り替えをマージしました。状態を対応済みにしました。

### 影響範囲とリスク

- **影響対象**: `cmd/backscratcher` の起動オプションの解析、connect スキルの `probe.sh`、MCP クライアントの設定の手順 (`user-guide.md`、`session-env.md`)
- **放置した場合のリスク**: Windows PowerShell 5.1 が既定のシェルの接続先で、利用者が `\"` の書き分けを忘れると、オプションの値が黙って変わります。

### 推奨される対応策

- **恒久対応案**: 起動オプション全体を Base64 (URL 安全、パディングなし) にした 1 つの引数 (例: `--args-b64 <文字列>`) を受け付け、手元で文字列を作り、また元に戻す補助のコマンドを付けます。`probe.sh` はこの形で渡し、`BACKSCRATCHER_PROBE_QUOTE` を不要にします。従来の個別のオプションは残します。
- **参考情報**: 検討用 Markdown の Q-017、Q-018。CI の `ssh-windows` ジョブ (PR #213)

## BL-155 遅い SSH の経路での MCP の送信の割合 (送信の先読み)

### 概要と問題点

- **現状の事象**: 帯域を絞った SSH の経路 (1[MiB/s]) で、大きな `transfer_push` と MCP の要求を同時に送ると、MCP の送信の割合は 6.5[%] で、最終仕様の基準 2 (20[%] 以上) を満たしませんでした (PR-08、検証の記録)。`bridge` が公平に分けるのは自身が SSH の標準入力へ書く順序で、その先の `ssh` の送信のバッファーと TCP のバッファーに、先に書いたファイル転送のデータが溜まることが原因の候補です。
- **本来あるべき姿**: 遅い経路でも、ファイル転送の最中の MCP の応答が、大きく遅れません。

### 経緯と見送り理由

- **摘出契機**: 対策元 `261208-backlog-iteration3-backlog.md` の BL-111 を、PR-08 (PR #205) で計測した結果、基準 2 を満たさなかったため、次フェーズへ転記しました。
- **今回の見送り理由**: 対策 (送信の先読み、または書き込みの量の制御) は、この案件の範囲外です (最終仕様の 2.9 節)。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象外で、継続案件の残課題一覧へ転記すると決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、案件 `261210-backlog-iteration5` の終わりに、BL-165 として [261210-backlog-iteration5-backlog.md](../current/261210-backlog-iteration5-backlog.md) へ転記しました。状態を「次フェーズへ転記」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/bridge` のチャネルの送信、`docs/*/port-forward.md` の検証済みの範囲 (「未検証」の行と制限)
- **放置した場合のリスク**: 遅い回線で大きなファイルを転送している間、MCP の操作の応答が遅れます。

### 推奨される対応策

- **恒久対応案**: SSH の標準入力へ書く量を、送信の待ち (書き込みの遅れ) に応じて絞るか、データのチャネルの書き込みを小さく分けて、MCP のフレームが先に出られるようにします。同じ中継 (検証の記録の「中継のプログラム」) で計測し直します。
- **参考情報**: PR #205、`261208-backlog-iteration4-validation.md` の「PR-08」

## BL-156 mTLS のサーバーへのクライアント証明書なしの `net_exchange` がエラーにならない

### 概要と問題点

- **現状の事象**: クライアント証明書を求めるサーバーに、`client_cert` なしで `net_exchange` を送ると、TLS 1.3 では手元のハンドシェイクが完了し、サーバーがその後に接続を閉じるため、エラーではなく空の `received` (`closed_by_peer`) が返ります。最終仕様の 4.2 節は「失敗」としています。
- **本来あるべき姿**: クライアント証明書が拒否されたことが、エラーまたは明示の結果として分かります。

### 経緯と見送り理由

- **摘出契機**: PR-10 (PR #197) の実装で kiro-cli が報告しました。テストは、サーバーのデータが届かないことだけを確かめています。
- **今回の見送り理由**: TLS 1.3 では、サーバーの拒否は最初の読み取りで初めて分かるため、読み取りの扱いの仕様の判断が要ります。PR-10 では変えていません。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象に決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、最終仕様 ([261210-backlog-iteration5-design.md](../current/261210-backlog-iteration5-design.md)) を作成し、対応中にしました。 2026-12-10、PR-03 (#222) でマージしました。`net_exchange` と `net_check` が、クライアント証明書の拒否を誤りとして報告します。状態を対応済みにしました。

### 影響範囲とリスク

- **影響対象**: `internal/tools` の `net_exchange` (TLS の読み取り)、`help/network.md`
- **放置した場合のリスク**: 証明書の設定の誤りが、空の応答として見過ごされます。

### 推奨される対応策

- **恒久対応案**: TLS のハンドシェイクの後の最初の読み取りで、`tls: unknown certificate` などのアラートを受けた場合は、エラーとして返します。`net_check` も同じ扱いにするかを決めます。
- **参考情報**: PR #197、kiro-cli の報告 (PR-10)

## BL-157 Windows で PATH の先頭に別の ssh があると Remote - SSH が別の設定を読む

### 概要と問題点

- **現状の事象**: ユーザーの確認 (M-01) で、Windows の PATH の先頭に Git for Windows の `ssh.exe` があると、VS Code の Remote - SSH がそれを使い、そのホーム (`C:\ProgramData\...`) の `~/.ssh/config` を読むため、`Could not resolve hostname` で接続できませんでした。`remote.SSH.path` に `C:\Windows\System32\OpenSSH\ssh.exe` を指定すると接続しました。
- **本来あるべき姿**: VS Code スキルの手順で、Remote - SSH が使う `ssh` と、読む設定ファイルが明示されています。

### 経緯と見送り理由

- **摘出契機**: ユーザーの確認 (M-01) で見つかりました。
- **今回の見送り理由**: 文書の手順の変更で、この案件の最終仕様にありません。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象に決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、最終仕様 ([261210-backlog-iteration5-design.md](../current/261210-backlog-iteration5-design.md)) を作成し、対応中にしました。 2026-12-10、PR-04 (#220) でマージしました。Windows の手順に `ssh -G` での確認と `remote.SSH.path` の指定を加えました。状態を対応済みにしました。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md` の Windows の手順と制限
- **放置した場合のリスク**: Windows の利用者が、スキルの手順どおりに設定しても接続できません。

### 推奨される対応策

- **恒久対応案**: Windows の手順に、`remote.SSH.path` の指定と、`ssh -G <ホスト>` で設定が読まれているかを確かめる手順を加えます。
- **参考情報**: 検証の記録の「確認で見つかったこと」

## BL-158 Copilot CLI を接続先に入れるときの宛先が、VS Code スキルの許可の一覧にない

### 概要と問題点

- **現状の事象**: VS Code の「新しい Copilot CLI セッション」が接続先に Copilot CLI を入れるとき、`gh.io`、`raw.githubusercontent.com`、`release-assets.githubusercontent.com` (いずれも 443) が要ります。VS Code スキルの許可の一覧にないため、`curl: (22) ... 403` で失敗しました。
- **本来あるべき姿**: スキルの許可の一覧で、Copilot CLI のセッションが使えます。

### 経緯と見送り理由

- **摘出契機**: ユーザーの確認 (M-11 の準備) で見つかりました。宛先を足してセッションを開き直すと成功しました。
- **今回の見送り理由**: 文書とスキルの変更で、この案件の最終仕様にありません。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象に決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、最終仕様 ([261210-backlog-iteration5-design.md](../current/261210-backlog-iteration5-design.md)) を作成し、対応中にしました。 2026-12-10、PR-04 (#220) でマージしました。VS Code スキルと文書の許可の一覧に、3 つの宛先を加えました。状態を対応済みにしました。

### 影響範囲とリスク

- **影響対象**: VS Code スキルの許可の一覧 (`SKILL.md`、`vscode-remote-ssh.md`、`coding-agents.md`)
- **放置した場合のリスク**: Copilot CLI のセッションが、理由の分かりにくい 403 で失敗します。

### 推奨される対応策

- **恒久対応案**: 許可の一覧に 3 つの宛先を加え、用途 (Copilot CLI の取得) を書きます。
- **参考情報**: 検証の記録の「確認で見つかったこと」

## BL-159 code-server のターミナルに NO_PROXY がない

### 概要と問題点

- **現状の事象**: code-server のスキルで起動したターミナルとプロセスに `NO_PROXY` がなく、接続先の `127.0.0.1` への http の要求がプロキシに送られて 403 になります。ユーザーの確認 (M-17) では、`NO_PROXY=127.0.0.1,localhost` を手で設定して通しました。VS Code スキルの `start.sh` は `NO_PROXY` を設定します。
- **本来あるべき姿**: code-server のターミナルからも、接続先の自身への要求が直接届きます。

### 経緯と見送り理由

- **摘出契機**: ユーザーの確認 (M-17) で見つかりました。
- **今回の見送り理由**: スキルの変更で、この案件の最終仕様にありません。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象に決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、最終仕様 ([261210-backlog-iteration5-design.md](../current/261210-backlog-iteration5-design.md)) を作成し、対応中にしました。 2026-12-10、PR-05 (#221) でマージしました。code-server の起動の環境で、プロキシの設定がある場合に `NO_PROXY` へ `127.0.0.1`、`localhost`、`::1` を加えます。状態を対応済みにしました。

### 影響範囲とリスク

- **影響対象**: code-server スキルの起動のスクリプト、`docs/*/code-server.md`
- **放置した場合のリスク**: 接続先で動かすローカルのサービス (BYOK のエンドポイントなど) に、code-server から届きません。

### 推奨される対応策

- **恒久対応案**: code-server の起動の環境に `NO_PROXY=127.0.0.1,localhost,::1` を加え (利用者の値があれば足し合わせ)、テストで確かめます。
- **参考情報**: 検証の記録の「確認で見つかったこと」

## BL-160 Windows の接続先で Copilot Chat がターミナルのコマンドで取得すると HTTP がプロキシを通らない

### 概要と問題点

- **現状の事象**: ユーザーの確認 (M-12) で、Windows の接続先 (test-bed) の Copilot Chat は、組み込みの取得ではなく PowerShell の `Invoke-WebRequest` で取得し、プロキシのイベントが出ませんでした。Windows PowerShell 5.1 の `Invoke-WebRequest` は `HTTPS_PROXY` を使わないため、HTTP は test-bed のデフォルト ゲートウェイから直接出たと考えられます。名前解決は NRPT 規則で中継されました。
- **本来あるべき姿**: クライアント経由のプロキシを使う構成で、エージェントの HTTP の通信の経路が文書で分かります。

### 経緯と見送り理由

- **摘出契機**: ユーザーの確認 (M-12) で見つかりました。
- **今回の見送り理由**: 文書の制限の追加で、この案件の最終仕様にありません。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象に決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、最終仕様 ([261210-backlog-iteration5-design.md](../current/261210-backlog-iteration5-design.md)) を作成し、対応中にしました。 2026-12-10、送信方向を遮断した test-bed で、プロキシを通る `curl.exe` は成功し、`-Proxy` なしの Windows PowerShell 5.1 の `Invoke-WebRequest` は失敗することを確かめ、PR-06 (#225) で制限と検証済みの範囲を文書に書きました。状態を対応済みにしました。

### 影響範囲とリスク

- **影響対象**: `docs/*/client-proxy.md`、`docs/*/coding-agents.md` の制限
- **放置した場合のリスク**: 外部へ直接出られる Windows の接続先で、プロキシの許可の一覧が効かない通信があることに、利用者が気付きません。

### 推奨される対応策

- **恒久対応案**: 制限に、環境変数のプロキシを使わないコマンド (Windows PowerShell 5.1 の `Invoke-WebRequest` など) の通信はプロキシを通らないことを書きます。外部へ出られない接続先で同じ操作を確かめます。
- **参考情報**: 検証の記録の「M-12 の名前解決」

## BL-161 ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19)

### 概要と問題点

- **現状の事象**: ユーザーの確認で、次が確かめられていません。M-02: VS Code 1.149.0 で agent host の supervisor が起動する条件が作れず、supervisor がある場合の `status.sh` の検査が未確認。M-03: VS Code のすべてのウィンドウを閉じる再起動の後に、更新の待機中の版が当たらないこと。M-04: 版の更新を求める通知。M-07: Linux と macOS の VS Code。M-19: 実際の Azure OpenAI のリソース。
- **本来あるべき姿**: 各項目が確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: ユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」「vscodeを全部閉じるのはかなり後になるので、backlogでもいいです」によります。
- **今回の見送り理由**: ユーザーの時間と環境 (すべての VS Code の終了、Linux と macOS の機械、Azure の契約) が要ります。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象外で、継続案件の残課題一覧へ転記すると決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、案件 `261210-backlog-iteration5` の終わりに、BL-166 として [261210-backlog-iteration5-backlog.md](../current/261210-backlog-iteration5-backlog.md) へ転記しました。状態を「次フェーズへ転記」にしました。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md`、`docs/*/coding-agents.md` の「未検証」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: 検証の記録の手順で、ユーザーの都合のよい時期に実施します。M-02 は、supervisor が起動する VS Code の版と操作を先に調べます。
- **参考情報**: 検証の記録の「PR-19 ユーザーの確認」

## BL-162 中継のシェルが評価する入れ子の経路 (W-13) が未検証

### 概要と問題点

- **現状の事象**: connect スキルの入れ子の経路 (`HOST1,HOST2`) で、中継のシェル (WSL 2 の bash、Windows の cmd と PowerShell) が値を評価する組み合わせを確かめていません。最終仕様の 3.3 節の W-13 は、test-bed の WSL 2 を使う予定でしたが、test-bed に WSL がインストールされていませんでした。
- **本来あるべき姿**: 2 つの組み合わせ (中継が WSL 2 で接続先が Windows、中継が Windows で接続先が WSL 2 の sshd) で、配置と `probe.sh` が成功し、値がそのまま届くことが確かめられています。

### 経緯と見送り理由

- **摘出契機**: PR-18 で、test-bed の前提を確かめたときに見つかりました。
- **今回の見送り理由**: 最終仕様の 3.3 節のとおり、前提がない項目は実施していません。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象外で、継続案件の残課題一覧へ転記すると決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、案件 `261210-backlog-iteration5` の終わりに、BL-167 として [261210-backlog-iteration5-backlog.md](../current/261210-backlog-iteration5-backlog.md) へ転記しました。状態を「次フェーズへ転記」にしました。

### 影響範囲とリスク

- **影響対象**: `docs/*/user-guide.md` の「中継のシェルが評価する入れ子の経路」の行
- **放置した場合のリスク**: WSL などを中継にする経路で、オプションの値が変わって届く場合に気付けません。

### 推奨される対応策

- **恒久対応案**: test-bed に WSL 2 とディストリビューションを入れ、その中で sshd を起動してから、W-13 の手順で確かめます。WSL の導入は、test-bed の利用の範囲 (Q-015) で、ユーザーに確かめてから行います。
- **参考情報**: 検討用 Markdown の Q-015、最終仕様の 3.3 節、全体管理文書の反映と検証の記録 (PR-18)

## BL-163 Windows の接続先での `winget` の `--proxy` (W-15) が未検証

### 概要と問題点

- **現状の事象**: test-bed の SSH のセッション (昇格した管理者) では、`winget search` が `--proxy` なしでも `0x8a15000f : Data required by the source is missing` で失敗します。`winget source update` は成功しますが、検索は失敗のままです。そのため、`--proxy` で中継プロキシを指定したときの動作を確かめられませんでした。
- **本来あるべき姿**: SSH のセッションで `winget` が動く条件が分かり、`--proxy` で中継プロキシを経由することが確かめられています。

### 経緯と見送り理由

- **摘出契機**: PR-18 で見つかりました。
- **今回の見送り理由**: 最終仕様の 3.3 節のとおり、前提がない項目は実施していません。
- **継続作業での経緯と対処**: 2026-12-10、継続案件 `261210-backlog-iteration5` ([261210-backlog-iteration5-overview.md](../current/261210-backlog-iteration5-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題))。 2026-12-10、Q-001、Q-002 の回答で、継続案件の対象外で、継続案件の残課題一覧へ転記すると決まりました ([LADR-001](../current/261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-10、案件 `261210-backlog-iteration5` の終わりに、BL-168 として [261210-backlog-iteration5-backlog.md](../current/261210-backlog-iteration5-backlog.md) へ転記しました。状態を「次フェーズへ転記」にしました。

### 影響範囲とリスク

- **影響対象**: `docs/*/client-proxy.md` の「`winget` のプロキシの指定 (`--proxy`)」の行
- **放置した場合のリスク**: Windows の接続先で、`winget` を中継プロキシ経由で使えるかが分かりません。

### 推奨される対応策

- **恒久対応案**: SSH のセッションで `winget` のソース (Microsoft.Winget.Source のパッケージ) を使える状態にする方法 (`winget source reset --force`、パッケージの登録など) を調べ、使える状態で `--proxy` を確かめます。使えない場合は、その動作を制限に書きます。
- **参考情報**: 全体管理文書の反映と検証の記録 (PR-18)
