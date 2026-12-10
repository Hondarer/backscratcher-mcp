<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-10 09:55 JST
最終更新エージェント: claude code (back-main-wsl、session_01KJc53QAim6qMCffmtcktoD)
稼働 OS: Linux (WSL)
上流文書: 261210-backlog-iteration5-overview.md (全体管理文書)、261210-backlog-iteration5-discussion.md (検討用 Markdown)。削除されている場合があります。
下流文書: 261210-backlog-iteration5-design.md (最終仕様)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。各決定の「決定」は最新の決定だけを示し、推移は「経緯」に記載します。
-->

# 261210 残課題対策 5 簡易 ADR

ファイル名: `261210-backlog-iteration5-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、およびそれらに基づく決定事項を、決定 1 件ごとにまとめた簡易 ADR (Architecture Decision Record: 設計判断の記録) です。正式な ADR ではなく、対案の比較や決定の影響の評価は記載していません。  
各決定の「決定」は、方針が変わるたびに書き換え、常に最新の決定だけを示します。変更の推移は「経緯」に時系列で記録します。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-今回の対象の課題と対象外の課題の扱い) | 今回の対象の課題と、対象外の課題の扱い | 2026-12-10 | [Q-001](261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題)、[Q-002](261210-backlog-iteration5-discussion.md#q-002-対象にしない課題の扱い)、[Q-003](261210-backlog-iteration5-discussion.md#q-003-bl-152-を残課題に残すか)、[Q-004](261210-backlog-iteration5-discussion.md#q-004-bl-153-を残課題に残すか)、[Q-013](261210-backlog-iteration5-discussion.md#q-013-bl-153-を閉じるときにネットワーク-ツールの制限を文書に書くか) |
| [LADR-002](#ladr-002-起動オプションをシェルに依存せず渡す方式) | 起動オプションをシェルに依存せず渡す方式 (BL-154) | 2026-12-10 | [Q-005](261210-backlog-iteration5-discussion.md#q-005-起動オプションをシェルに依存せず渡す方式)、[Q-007](261210-backlog-iteration5-discussion.md#q-007-base64-の引数とほかのオプションの併用)〜[Q-011](261210-backlog-iteration5-discussion.md#q-011-文書での-windows-powershell-51-の案内) |
| [LADR-003](#ladr-003-クライアント証明書の拒否の検出-bl-156) | クライアント証明書の拒否の検出 (BL-156) | 2026-12-10 | [Q-006](261210-backlog-iteration5-discussion.md#q-006-クライアント証明書の拒否を-net_check-でも検出するか)、[Q-012](261210-backlog-iteration5-discussion.md#q-012-net_check-が読み取りを待つ条件と時間) |

## LADR-001 今回の対象の課題と、対象外の課題の扱い

決定者: Tetsuo Honda  
最終更新日: 2026-12-10

### 背景と課題

前の案件 `261208-backlog-iteration4` の残課題 12 件 (BL-152〜BL-163) のうち、この案件で対策する課題と、対策しない課題の扱いを決める必要がありました。

### 得られた事実

- 未対応の課題は、`261208-backlog-iteration4-backlog.md` の 12 件ですべてです (前の案件の対策元は、すべて対応済みか、この 12 件への転記です)。
- ネットワーク ツールの文書 (`docs/*/tools.md`、`internal/tools/help/network.md`) には、STARTTLS と UDP に対応しないことの記載がありません (2026-12-10 の確認)。
- `main` の `1318e0f` で、BL-158 (VS Code スキルの許可の一覧に `gh.io` などがない) と BL-159 (code-server のスキルに `NO_PROXY` の設定がない) の事象が残っています。

### 決定

- この案件で対策する課題は、BL-154、BL-156、BL-157、BL-158、BL-159、BL-160 の 6 件です。
- 対策しない課題のうち、BL-155、BL-161、BL-162、BL-163 は、この案件の残課題一覧へ転記して残します。
- BL-152 は、点 1 (更新時刻) と点 3 (空のディレクトリ、シンボリック リンク、転送先にだけあるファイル) を転記して残し、点 2 (ファイルごとの往復) は容認として閉じます。点 1 には、ユーザーのコメント「点1は時刻を追加したほうがいいので残す。」を記載し、保持と比較のどちらにするかは、BL-152 を対策する案件で決めます。
- BL-153 (STARTTLS と UDP) は、容認として閉じ、転記しません。`net_exchange` と `net_check` が STARTTLS と UDP に対応しないことを、文書 (`docs/*/tools.md` の制限と、エージェント向けの `internal/tools/help/network.md`) に書きます。この記載は、この案件の作業に含めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-10 09:27 | [Q-001](261210-backlog-iteration5-discussion.md#q-001-今回の対象とする課題) | A〜F: BL-157、BL-158、BL-159、BL-160、BL-156、BL-154 | なし | 新規に決定 (対象の 6 件) |
| 2026-12-10 09:27 | [Q-002](261210-backlog-iteration5-discussion.md#q-002-対象にしない課題の扱い) | A: 選ばなかった課題をすべて転記して残す | 「BL-152 と BL-153 の内容を説明し、個別にここで転記要否をQで提示して。内容がはっきりしない。」 | 決定を補足 (BL-152、BL-153 を除く 4 件を転記。2 件は Q-003、Q-004 で確認) |
| 2026-12-10 09:37 | [Q-003](261210-backlog-iteration5-discussion.md#q-003-bl-152-を残課題に残すか) | D: その他 | 「点1は時刻を追加したほうがいいので残す。点2は容認でクローズ。点3は問題なので残す。」 | 決定を補足 (BL-152 の点 1 と点 3 を転記、点 2 を閉じる) |
| 2026-12-10 09:37 | [Q-004](261210-backlog-iteration5-discussion.md#q-004-bl-153-を残課題に残すか) | B: 2 点とも容認として閉じる | なし | 決定を補足 (BL-153 を閉じる) |
| 2026-12-10 09:53 | [Q-013](261210-backlog-iteration5-discussion.md#q-013-bl-153-を閉じるときにネットワーク-ツールの制限を文書に書くか) | A: 書く (この案件の作業に加える) | なし | 決定を補足 (制限の記載を作業に加える) |

## LADR-002 起動オプションをシェルに依存せず渡す方式

決定者: Tetsuo Honda  
最終更新日: 2026-12-10

### 背景と課題

接続先の `backscratcher` の起動オプションは、接続先のログイン シェル (と入れ子の経路では中継のシェル) が解釈してから届きます。空白や引用符を含む値は、シェルごとに書き方が違い、Windows PowerShell 5.1 では値の中の `"` が落ちるため `\"` と書く必要がありました (BL-154)。シェルに依存しない渡し方を決める必要がありました。

### 得られた事実

- `docs/ja/session-env.md` は、Windows PowerShell 5.1 からネイティブ コマンドの引数として渡す場合、値の中の `"` を `\"` と書くと案内しています。
- connect スキルの `probe.sh` は、`BACKSCRATCHER_PROBE_QUOTE` (`posix`、`cmd`、`powershell`) で、接続先のシェルに合わせて引用します。
- 前回の案件の CI の `ssh-windows` ジョブで、Windows PowerShell 5.1 だけ `"q"` が `q` で届くことを確かめています。

### 決定

- 起動オプションを URL 安全な Base64 にした 1 つの引数で渡す方式を加え、手元で文字列を作る (元に戻す) 補助のコマンドを付けます。
- 引数は、ほかの起動オプションと並べて使えます。展開したオプションを、その引数の位置に置いたものとして解釈します。展開した中に同じ引数がある場合はエラーにします。
- Base64 にする前の中身は、JSON の文字列の配列です。
- 補助のコマンドは `backscratcher args encode -- OPTIONS...` (文字列だけを表示) と `backscratcher args decode STRING` (オプションを表示) です。
- connect スキルの `probe.sh` は、引用の要るオプションを Base64 の引数で渡し、`BACKSCRATCHER_PROBE_QUOTE` をなくします (指定されていればエラー)。
- 文書は、空白や引用符を含む値を Base64 で渡す手順を主に案内し、Windows PowerShell 5.1 で直接書く場合の `\"` の案内を注意として残します。
- 引数の名前は確認中です ([Q-014](261210-backlog-iteration5-discussion.md#q-014-base64-の引数の名前))。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-10 09:37 | [Q-005](261210-backlog-iteration5-discussion.md#q-005-起動オプションをシェルに依存せず渡す方式) | A: Base64 の 1 つの引数と、手元の補助のコマンド | なし | 新規に決定 |
| 2026-12-10 09:53 | [Q-007](261210-backlog-iteration5-discussion.md#q-007-base64-の引数とほかのオプションの併用) | A: 併用できる | なし | 決定を補足 |
| 2026-12-10 09:53 | [Q-008](261210-backlog-iteration5-discussion.md#q-008-補助のコマンドの形) | A: `backscratcher args encode\|decode` | なし | 決定を補足 |
| 2026-12-10 09:53 | [Q-009](261210-backlog-iteration5-discussion.md#q-009-base64-の中身の形式) | A: JSON の文字列の配列 | なし | 決定を補足 |
| 2026-12-10 09:53 | [Q-010](261210-backlog-iteration5-discussion.md#q-010-connect-スキルの-probesh-の渡し方) | A: Base64 に切り替え、`BACKSCRATCHER_PROBE_QUOTE` をなくす | なし | 決定を補足 |
| 2026-12-10 09:53 | [Q-011](261210-backlog-iteration5-discussion.md#q-011-文書での-windows-powershell-51-の案内) | B: Base64 を主な手順にし、`\"` の案内も注意として残す | なし | 決定を補足 |

## LADR-003 クライアント証明書の拒否の検出 (BL-156)

決定者: Tetsuo Honda  
最終更新日: 2026-12-10

### 背景と課題

TLS 1.3 では、サーバーがクライアント証明書を拒否した知らせは、ハンドシェイクの後の最初の読み取りで届きます。`net_exchange` はそれを相手の切断として扱い、エラーにしません。`net_check` は読み取らないため、検出しません。検出の範囲を決める必要がありました。

### 得られた事実

- `net_exchange` は、届いた拒否を `closed_by_peer` として扱い、空の `received` を返します (前回の案件の PR #197 の kiro-cli の報告)。
- `net_check` は、`internal/tools/net_tls.go` の `handshakeTLS` でハンドシェイクだけを行い、データを読みません。

### 決定

- `net_exchange` と `net_check` の両方で、クライアント証明書の拒否を検出します。
- `net_exchange` は、ハンドシェイクの後の読み取りで TLS のアラートを受けた場合、エラーとして返します。
- `net_check` は、TLS 1.3 でサーバーがクライアント証明書を求めた場合だけ、ハンドシェイクの後に読み取りを待ちます。待つ時間は、その宛先の TCP の接続にかかった時間の 2 倍 (下限 100 ミリ秒、上限 1 秒、`timeout_ms` の残りまで) です。拒否を受けた場合は、その宛先の `error` に理由を入れ、`tls` の情報は残します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-10 09:37 | [Q-006](261210-backlog-iteration5-discussion.md#q-006-クライアント証明書の拒否を-net_check-でも検出するか) | A: `net_check` にも入れる | なし | 新規に決定 |
| 2026-12-10 09:53 | [Q-012](261210-backlog-iteration5-discussion.md#q-012-net_check-が読み取りを待つ条件と時間) | A: 求められた場合だけ、往復の時間に合わせて待つ | なし | 決定を補足 |
