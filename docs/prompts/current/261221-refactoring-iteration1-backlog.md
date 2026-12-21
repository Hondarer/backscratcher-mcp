<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-22 08:35:31 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53Q5mrPWqKn1DY9c5Xs
稼働 OS: Linux (WSL)
上流文書: `261221-refactoring-iteration1-overview.md`、`261221-refactoring-iteration1-design.md`、`261221-refactoring-iteration1-discussion.md`、`261221-refactoring-iteration1-lightadr.md`
下流文書: `261222-refactoring-iteration2-overview.md`、`261222-refactoring-iteration2-discussion.md`、`261222-refactoring-iteration2-lightadr.md`、`261222-refactoring-iteration2-design.md` (BL-001〜BL-004 の継続案件。未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。「整理状態」が「随時追記中」なら第 3 ゲート前に整理します。残課題を対策する場合は新規案件として開始し、このファイルは削除せず継続作業の進行に合わせて随時更新します。
-->

# 261221 コード調査残課題対策 1 残課題一覧

## 案件の識別

案件名: コード調査残課題対策 1  
作成日: 2026-12-22  
整理状態: 整理済み

## 残課題一覧

Table: 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-001 | 転送を使えない理由のエラーの分割 | 作業中摘出 | 低 | 対応済み |
| BL-002 | Windows のレジストリのツールの取り消しの実行確認 | 作業中摘出 | 中 | 対応済み |
| BL-003 | 帯域の測定の MCP の行の効率と生のバイト数 | 作業中摘出 | 低 | 対応済み |
| BL-004 | 疑似端末のジョブで SIGHUP を無視するプロセスの残留の確認 | 作業中摘出 | 低 | 対応済み |

## BL-001 転送を使えない理由のエラーの分割

### 概要と問題点

- **現状の事象**: bridge が `transfer_*` を使えないとき、`internal/bridge/transfer.go` の `errNoTransfer` は、相手の版が違う場合と、相手で `files` のツールが無効な場合を 1 つの文で示し、両方の対処 (同じ版にそろえる、`--tools` を見直す、`--no-transfer`) を並べる。
- **本来あるべき姿**: 交渉の結果から原因を判別できる範囲で、原因ごとの文と対処を示す。

### 経緯と見送り理由

- **摘出契機**: 再確認 (`/home/user/bs-wt/it1-verify-reports/` の BL-032 の確認) と PR 5 の作業中に、関連する問題として見つかった。
- **今回の見送り理由**: BL-032 の範囲は文書と内蔵ヘルプの診断の手順で、エラーの文の変更は含まない。原因の判別には、相手から受け取る機能の情報の確認が要る。
- **継続作業での経緯と対処**: 継続案件 `261222-refactoring-iteration2` で対応済みです ([#368](https://github.com/Hondarer/backscratcher-mcp/pull/368))。調査で、エラーの原因はファイルのツールが無効な場合だけと分かりました (プロトコル v3 のすべてのリリースが `file_transfer` を持ち、旧版は手前の交渉で失敗する)。方針は [261222-refactoring-iteration2-design.md](261222-refactoring-iteration2-design.md) のとおりで、エラーの文を、ファイルのツールが無効という 1 つの原因に絞ります。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、bridge の利用者の初期の診断。
- **放置した場合のリスク**: 利用者が該当しない対処を試す。内蔵ヘルプの診断の表で補えるため、影響は小さい。

### 推奨される対応策

- **恒久対応案**: 相手の `initialize` の応答の版と、`tools/list` の `fs_*` の有無から原因を分け、原因ごとの文にする。文書の表 (`docs/ja/client.md`、`internal/tools/help/transfer.md`) も合わせる。
- **参考情報**: [#361](https://github.com/Hondarer/backscratcher-mcp/pull/361)、対策元の BL-032。

## BL-002 Windows のレジストリのツールの取り消しの実行確認

### 概要と問題点

- **現状の事象**: PR 2 で `reg_read` と `reg_delete` の走査を要求の取り消しで止めるようにしたが、確認は Windows 向けのコンパイル (`GOOS=windows go vet`) だけで、取り消しのテストを実行していない。`docs/ja/tools.md` の検証済みの範囲でも未検証としている。
- **本来あるべき姿**: Windows で、取り消した要求の走査が止まることを自動テストで確かめ、CI の `windows-latest` で実行する。

### 経緯と見送り理由

- **摘出契機**: PR 2 ([#357](https://github.com/Hondarer/backscratcher-mcp/pull/357)) の実装中。
- **今回の見送り理由**: 大きなレジストリの木を用意するテストの設計 (作成と後始末、CI の権限) が別に要る。
- **継続作業での経緯と対処**: 継続案件 `261222-refactoring-iteration2` で対応済みです ([#369](https://github.com/Hondarer/backscratcher-mcp/pull/369))。調査で、`reg_read` に再帰はないことと、値の列挙の前に取り消しを確認しない経路があることが分かりました。方針は [261222-refactoring-iteration2-design.md](261222-refactoring-iteration2-design.md) のとおりで、処理の最初にも取り消しの確認を加え、CI の Windows で動くテストを加えます。

### 影響範囲とリスク

- **影響対象**: `internal/tools` の Windows のレジストリのツール。
- **放置した場合のリスク**: 取り消しが効かない不具合が Windows でだけ残っても気付けない。

### 推奨される対応策

- **恒久対応案**: `HKCU\Software` の下にテスト用のキーを作り、取り消した `ctx` で `reg_read` (再帰) と `reg_delete` を呼んで、すぐに取り消しのエラーが返ることを確かめるテストを加える。後始末で必ずキーを消す。
- **参考情報**: 対策元の BL-005、`docs/ja/tools.md` の検証済みの範囲。

## BL-003 帯域の測定の MCP の行の効率と生のバイト数

### 概要と問題点

- **現状の事象**: `docs/ja/development.md` の帯域制限計測の結果で、MCP 対ポート転送の行は `forward` と `mcp` の割合だけで、効率と生のバイト数がない。ほかの行と同じ読み方ができない。
- **本来あるべき姿**: すべての行に、割合、効率、生のバイト数がそろう。

### 経緯と見送り理由

- **摘出契機**: PR 6 ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362)) の BL-027 の対処中。
- **今回の見送り理由**: 文書の測定値にその値がない。再確認のときの別の測定の値を混ぜると、条件の違う数値が並ぶため、測定をやり直す必要がある。
- **継続作業での経緯と対処**: 継続案件 `261222-refactoring-iteration2` で対応済みです ([#371](https://github.com/Hondarer/backscratcher-mcp/pull/371))。調査で、テストは効率と生のバイト数をすでに出力していることと、MCP の行の効率が数え方のため 101.7% になることが分かりました。方針は [261222-refactoring-iteration2-design.md](261222-refactoring-iteration2-design.md) のとおりで、フレームの種類ごとに数えるようテストを直し、すべての行を測り直します。 3 回の測定で、効率は両方の行で 100.0% でした。

### 影響範囲とリスク

- **影響対象**: `docs/ja/development.md`、`docs/en/development.md`、`TestShareOnSlowLink` の出力。
- **放置した場合のリスク**: MCP の負荷のときの回線の使い方を、ほかの行と比べられない。

### 推奨される対応策

- **恒久対応案**: `TestShareOnSlowLink` の MCP の負荷の出力に効率と生のバイト数を加え、同じ環境 (Linux WSL2 amd64、Go 1.27.5) ですべての行を測り直して表を更新する。
- **参考情報**: 対策元の BL-027。

## BL-004 疑似端末のジョブで SIGHUP を無視するプロセスの残留の確認

### 概要と問題点

- **現状の事象**: `backscratcher` が突然終了したとき、Linux の疑似端末のジョブの孫も止まることを実測したが、止まる仕組み (端末が閉じたときの SIGHUP) と、SIGHUP を無視するプロセスが残るかは未検証。
- **本来あるべき姿**: 仕組みと残留の条件を確かめ、文書と内蔵ヘルプの説明を実測に合わせる。

### 経緯と見送り理由

- **摘出契機**: PR 4 ([#360](https://github.com/Hondarer/backscratcher-mcp/pull/360)) の BL-022 の再確認の実測。
- **今回の見送り理由**: BL-022 は通常の終了と突然の終了の区別を正すことが範囲で、追加の実測は含まない。
- **継続作業での経緯と対処**: 継続案件 `261222-refactoring-iteration2` で対応済みです ([#370](https://github.com/Hondarer/backscratcher-mcp/pull/370))。実測で、SIGHUP が届くことと、SIGHUP を無視するもの、`setsid` のもの、ジョブ制御で別のグループに入った背景のものが残ることを確認しました。方針は [261222-refactoring-iteration2-design.md](261222-refactoring-iteration2-design.md) のとおりで、監視用のプロセスを加えて残留をなくし、自動テストを残します。 CI の Linux (amd64、arm64) で、テストが通ることを確認しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/development.md` の突然終了したときの子孫の表、`internal/tools/help/jobs.md`。
- **放置した場合のリスク**: `nohup` などで起動したプロセスが残る条件を、利用者が文書から判断できない。

### 推奨される対応策

- **恒久対応案**: 疑似端末のジョブで `trap '' HUP` や `nohup` を使う孫を起動し、親に `SIGKILL` を送った後の残留を確かめる使い捨てのテストを行い、結果を表に反映する。
- **参考情報**: 対策元の BL-022、`docs/ja/development.md` の突然終了したときの子孫の検証状況。
