<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-08 12:30:00 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL。フェーズ 1 の調査、質問の作成、回答の記録は副エージェント Fable 5.2)
稼働 OS: Linux (WSL)
上流文書: `261208-backlog-iteration3-overview.md` (全体管理文書)。削除されている場合があります。
下流文書: `261208-backlog-iteration3-lightadr.md` (簡易 ADR)、`261208-backlog-iteration3-design.md` (最終仕様)、`261208-backlog-iteration3-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。ユーザーが編集した最新版を読み直し、上流文書の全体管理文書が存在する場合は、その再開手順に従って作業 WBS の `← **CURRENT**` の項目から再開します。存在しない場合は、各 Q の **Status** から未回答と未解決の Q を特定し、扱いをユーザーに確認してください。この文書には Q&A の本文だけを置き、新しい Q は末尾へ追記します。作業 WBS、質問一覧、観点別の確認などの管理情報をこの文書へ追加しないでください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261208 残課題対策 3 検討

ファイル名: `261208-backlog-iteration3-discussion.md`

## 明確化のための確認項目

### Q-001 今回の対象とする課題群

**Status**

解決済み

**Question**

[261207-multi-agent-iteration2-backlog.md](../past/261207-multi-agent-iteration2-backlog.md) の 24 件のうち、今回の案件で対象とする課題群はどれですか。

**Context**

- **経緯と背景**: 前の 2 つの案件で、対策元の 24 件は対象外のまま残りました。今回、24 件のすべてを `main` (`c37f407`) のコードと文書で確かめ直し、いまの状態に合わせて群を組み直しました。前の案件の群 A (12 件) は、変更の大きさと需要の確かさで群 K と群 L に分けました。群 F (9 件) は、この環境で実施できる検証 (群 M) と、項目ごとの扱いの判断 (群 N) に分けました。BL-136 は群 J としました。群 G はそのままです。
- **確かめた結果の要点**:
    - 24 件のうち、すでに解決済みで何もせずに閉じられる課題はありませんでした。ただし、次の課題は「調査が済み、コードを変えずに閉じられる」状態です。BL-127 は原因が Git の自動メンテナンスと分かりました ([Q-012](#q-012-bl-127-の扱い))。BL-114 は、ツールごとの意味が `docs/ja/tools.md` の「出力の上限」の表にすでにあり、残りは表とヘルプの誤りの修正だけです ([Q-010](#q-010-bl-114-の-truncated-の扱い))。
    - BL-136 は、置き換え先 `charm.land/cvt` v1.0.0 で import の 1 行を変えるだけでビルドとテストが通ることを、複製で確かめました ([Q-003](#q-003-bl-136-の依存の置き換え))。
    - BL-096〜BL-098 の中には、対策元の記載の後に解決した小項目があります (ポート転送の文書に検証済みの範囲がない、agy・Grok の配布元を「追記します」としている、の 2 つ)。小項目ごとの現状は [Q-013](#q-013-bl-096-の未検証の項目の分類)〜[Q-015](#q-015-bl-098-の過去の記録の項目の分類) の表にあります。
    - CI の実行環境を確かめたところ、`windows-latest` は Windows Server 2025 (`windows-2025-vs2026`)、`macos-latest` は arm64 (`macos-26-arm64`) でした。`dns-lib.yml` は arm64 の Linux のランナー (`ubuntu-24.04-arm`) をすでに使っています。文書で「未検証」としている Windows Server と arm64 の一部は、CI の自動テストとして検証済みにできます ([Q-016](#q-016-arm64-の-ci-ジョブの追加))。
- **分類**:

| 群 | 課題 ID | 内容 | 作業量 | リスク | 利用者への影響 | この環境での検証 |
| --- | --- | --- | --- | --- | --- | --- |
| J | BL-136 | 非推奨の `charmbracelet/x/vt` を `charm.land/cvt` へ置き換える | 小 (PR 1 件) | 低 (複製で確認済み) | なし (内部の依存) | `go test -race` (WSL)、CI |
| K | BL-039、BL-046、BL-047、BL-052、BL-053、BL-114 | 小〜中の機能追加と整理。ジョブの終了理由、読み取り後の変更の検出、ファイルと検索の小機能、407 の認証方式の表示、終了したセッションのログ、`truncated` の文書の修正 | 中 (PR 6 件。Go、ヘルプ、日英の文書) | 低〜中 (出力と引数の追加だけで、既存の意味は変えない案を推奨) | 高 (エージェントの往復の削減、原因の把握、上書きの防止) | `go test -race` (WSL)、CI の 3 つの OS |
| L | BL-045、BL-048、BL-049、BL-050、BL-051、BL-113 | 大きい機能追加、または需要が未確認のもの。転送の再開と更新時刻の比較、TLS の引数の統一と接続先の指定、接続別の情報、`dns_status`、名前解決のフォールバック、転送の拒否の規則 | 大 (BL-045 は転送の手順の再設計。BL-051 は C のライブラリの変更で amd64 と arm64 の再ビルドが必要) | 中〜高 (転送と多重化チャネルの中心部の変更) | 中 (不安定な回線、プライベート CA、閉鎖環境の診断) | `go test -race` (WSL)、CI、podman |
| M | BL-099、BL-101、BL-111、BL-124、BL-125、BL-127 | この環境で実施できる検証。端末の先行入力の破棄、OpenSSH 8.4、遅い SSH の経路、従来の sudo、Windows のサービスの時間切れ、`GOPROXY=direct` | 中 (PR 4〜5 件。テストと CI の追加、文書の検証済みの範囲の更新) | 低 (製品のコードは変えない) | 中 (未検証の範囲が減る) | podman (Debian 11 で OpenSSH 8.4p1 と従来の sudo 1.9.5p2 を確認済み)、CI、back-win (ユーザーの手作業が 1 件) |
| N | BL-096、BL-097、BL-098 | 未検証の項目、未実装の制限、過去の記録の項目の、扱いの判断と文書への反映 | 小〜中 (判断は Q の表で一括。文書の更新は日英) | 低 | 中 (文書の検証済みの範囲と制限が、決めた扱いと一致する) | 文書の検査 (`internal/doclinks`、`make check-encoding`)、一部は CI と podman |
| G | BL-119、BL-123 | 実際の VS Code クライアントからの接続、Windows の接続先の残りの範囲 | 中 | 低 | 中 | BL-119 はユーザーによる VS Code の画面の操作が必要です。BL-123 の一部 (既定のシェルが bash、入れ子の経路) は test-bed が必要で、Windows Server と arm64 の実機はありません |

- **判断の影響**: 選んだ群だけを最終仕様の章にします。選ばなかった群の課題は、この案件の残課題一覧へ転記します。群 J、K、M、N の課題ごとの仕様は [Q-003](#q-003-bl-136-の依存の置き換え)〜[Q-016](#q-016-arm64-の-ci-ジョブの追加) で確認します (選ばなかった群の Q は回答不要です)。群 L と群 G を選んだ場合は、課題ごとの Q を追加します。群 G の BL-123 と、test-bed を使う検証は、test-bed をほかのセッション (watercooler-main-WSL) が使っているため、選んだ場合に使える時期を確認します。推奨する群は test-bed を使いません。

**Answer**

選択方式: 複数選択

- [x] J: (推奨) 群 J (BL-136 の依存の置き換え)
- [x] K: (推奨) 群 K (小〜中の機能追加と整理 6 件)
- [ ] L: 群 L (大きい機能追加、需要が未確認のもの 6 件)
- [x] M: (推奨) 群 M (この環境で実施できる検証 6 件)
- [x] N: (推奨) 群 N (扱いの判断と文書への反映 3 件)
- [ ] G: 群 G (ユーザーの操作や test-bed が必要な検証 2 件)
- [ ] O: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

J、K、M、N が選択され、補足はない。推奨案と一致する。対象は群 J (BL-136)、群 K (BL-039、BL-046、BL-047、BL-052、BL-053、BL-114)、群 M (BL-099、BL-101、BL-111、BL-124、BL-125、BL-127)、群 N (BL-096、BL-097、BL-098) の 16 件。群 L の 6 件と群 G の 2 件は今回の対象外で、案件の終わりにこの案件の残課題一覧へ転記する。群 L と群 G の課題ごとの Q は作らない。対策元の 16 件を「検討中」に変更した。

**Recommendation**

推奨: J、K、M、N  
優先した基準: 1. 利用者 (エージェント) に見える効果が大きいこと、2. この環境 (WSL、CI、podman、back-win) だけで受入条件を機械的に確かめられること、3. 既存の引数と出力の意味を変えないこと、4. ユーザーの判断の量を Q の表でまとめて扱えること。  
理由: 群 J は確認済みの 1 行の置き換えで、dependabot の PR #158 も片付きます。群 K の 6 件は、追加だけで実現でき、エージェントの失敗の原因 (ジョブの時間切れ、切断の理由、認証方式の不一致) と、黙った上書きを減らします。群 M は製品のコードを変えずに未検証の範囲を減らせます。群 N は、約 80 項目の判断を 3 つの表の既定の分類で一括して確認でき、3 つの案件で持ち越してきた判断を終えられます。群 L は、BL-045 が転送の手順の再設計になり、BL-113 と BL-049、BL-050 は優先度が低く、需要の根拠が対策元の記載にありません。群 L は、次の案件で BL-045 と BL-048 を中心に扱うことを勧めます。群 G は、ユーザーの画面の操作と、使用中の test-bed が必要です。

**Related**

[Q-002](#q-002-前の案件の進め方の引き継ぎ)、[Q-003](#q-003-bl-136-の依存の置き換え)〜[Q-016](#q-016-arm64-の-ci-ジョブの追加)

### Q-002 前の案件の進め方の引き継ぎ

**Status**

解決済み

**Question**

前の 2 つの案件で決めた進め方を、この案件でも引き継ぎますか。

**Context**

- **前の案件の決定** ([261207-multi-agent-iteration2-lightadr.md](../past/261207-multi-agent-iteration2-lightadr.md) の LADR-001、LADR-003〜LADR-005):
    - claude code (back-wsl) が立案、管理、レビューを行い、作業は難易度で委譲します。低難易度は grok、中難易度と高難易度は codex (5 時間の上限の約 80% まで。超える場合は kiro-cli の `auto` または `claude-opus-5.5`)、文章は agy (`gemini-4-neon-medium`) です。
    - 1 つの案件で群ごとに最終仕様の章を設け、第 2 ゲートの承認は章ごとに受け付けます。
    - PR は課題ごとに作り、claude code のレビューで指摘が残っていないことと、CI の全ジョブの成功を条件に、claude code がマージします。
    - Windows での検証は back-win (非昇格の Windows 11、Windows PowerShell 5.1 と PowerShell 7.7.0) に依頼します。
- **いまの状況**: codex は 2026-12-08 06:30 の時点で上限に近く、回復するまでは kiro-cli を使います。Hyper-V の仮想マシン `test-bed` は、ほかのセッション (watercooler-main-WSL) が使用中です。test-bed が必要な作業は、計画に入れる前にユーザーへ確認します。第 1 ゲートは、未解決の Q と懸念がなくなった時点で通過とし、承認の確認は求めません (ユーザーの指示。簡易 ADR の LADR-001)。
- **判断の影響**: 引き継ぐ場合は、同じ決定をこの案件の簡易 ADR に記録し、進め方の追加の Q は設けません。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) すべて引き継ぐ
- [ ] B: 一部を変える (変える点を補足に記入)
- [ ] C: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: codex の利用は今回は控え、grok を利用する。grok も週間リミットの 80%程度でやめたい。gork で能力不足である場合、agy の neon で進めてみる。agy も 5 時間リミットの 80%程度でやめたい。すべてパーミッション制限は外してよい。

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択された。補足は「codex の利用は今回は控え、grok を利用する。grok も週間リミットの 80%程度でやめたい。gork で能力不足である場合、agy の neon で進めてみる。agy も 5 時間リミットの 80%程度でやめたい。すべてパーミッション制限は外してよい。」。選択は推奨案と一致し、補足は委譲先だけを変える内容のため、委譲先を補足のとおりに変え、ほかの進め方 (claude code による立案・管理・レビュー、群ごとの章と章ごとの承認、課題ごとの PR、claude code によるマージ、back-win での Windows の検証) は引き継ぐと解釈した。委譲先は次のとおり。codex は使わない。実装は grok に委譲し、週間の上限の約 80% で止める。grok では能力が足りない課題は agy (gemini-4-neon-medium) に委譲し、5 時間の上限の約 80% で止める。文章は引き続き agy (gemini-4-neon-medium)。kiro-cli は補足に挙がっていないため、委譲先として計画しない。委譲先は、承認を省くオプション (grok の `--always-approve`、agy の `--dangerously-skip-permissions`) で起動する。grok と agy の両方が上限に達した場合の扱いは、補足にないため決めていない。その場合は作業を止めてユーザーに確認する。

**Recommendation**

推奨: A  
優先した基準: 実績のある進め方を変えないこと。  
理由: 前の案件 (7 件、PR 8 件) は、この進め方で 1 日以内に完了し、問題は委譲先の上限だけでした。上限には、決定済みの代わりの委譲先で対応できます。

**Related**

[Q-001](#q-001-今回の対象とする課題群)

### Q-003 BL-136 の依存の置き換え

**Status**

解決済み

**Question**

(群 J を選んだ場合) BL-136 は、`charm.land/cvt` への置き換えと、dependabot の PR #158 のどちらで対処しますか。

**Context**

- **現状**: `go.mod` は `github.com/charmbracelet/x/vt v0.1.1` を直接の依存として持ち、使っているのは `internal/jobs/screen.go` だけです (`vt.NewEmulator` と、`Read`、`Write`、`Close`、`Resize`、`Width`、`Height`、`String`、`CursorPosition`)。PR #158 (v0.1.1 → v0.1.2) は CI が成功し、マージできる状態です。v0.1.2 の変更は、非推奨の表示の追加 (`chore: depricate x/vt`) と `golang.org/x/sys` の更新だけです。
- **複製での確認** (リポジトリの複製、go1.27.3、WSL): `go get charm.land/cvt@v1.0.0` の後、import を `vt "charm.land/cvt"` に変えるだけでビルドできました。`go vet ./...` (Linux、Windows、macOS 向け) は指摘なし、`go test -race ./internal/jobs ./internal/tools` と `go test ./internal/server` (全画面の表示を確かめる `TestPTYScreen` を含む) は成功しました。`go mod tidy` の後、`go.mod` の `go` の行は変わらず、間接の依存 6 件 (`ultraviolet`、`x/ansi` v0.12.0 など) が上がります。Linux amd64 のバイナリの大きさは 14,512,391 バイトから 14,516,487 バイトになります。`govulncheck` と、CI の Windows と macOS での実行は確かめていません。
- **判断の影響**: A では、`charmbracelet/x/vt` が `go.mod` から消えるため、PR #158 は不要になります。dependabot が自動で閉じなければ、claude code が閉じます。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) `charm.land/cvt` v1.0.0 へ置き換える (import の 1 行と `go.mod`、`go.sum`)。PR #158 はマージしない
- [ ] B: PR #158 をマージして v0.1.2 に留め、置き換えは見送る
- [ ] C: どちらも行わない (BL-136 を残課題に残す)
- [ ] D: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。`charm.land/cvt` v1.0.0 へ置き換え、PR #158 はマージしない。受入条件は Recommendation の案 (CI の全ジョブの成功、`make test-race`、`make check-vulncheck`、`go.mod` に `charmbracelet/x/vt` が残らないこと) を最終仕様に書く。

**Recommendation**

推奨: A  
優先した基準: 保守が続くモジュールへ依存すること、変更量の少なさ。  
理由: 置き換えは 1 行で、既存のテストが通ることを確かめました。B は非推奨のモジュールに留まり、同じ判断を後でもう一度することになります。受入条件は、CI の全ジョブの成功、`make test-race`、`make check-vulncheck`、`go.mod` に `charmbracelet/x/vt` が残らないこと、とします。

**Related**

[Q-001](#q-001-今回の対象とする課題群)

### Q-004 BL-039 のジョブの終了理由の形

**Status**

解決済み

**Question**

(群 K を選んだ場合) ジョブの終了理由は、どの形で `job_read`、`job_list`、`job_stop` の状態に出しますか。

**Context**

- **現状**: ジョブの状態 (`internal/jobs/jobs.go:70` の `Status`) には、時間切れを示す項目がありません。`job_start` の `timeout_sec` で終了させられたジョブは `running: false`、`exit_code: -1` になり、異常終了と区別できません。`exec_run` の結果には `timed_out` と `cancelled` があります (`internal/proc/proc.go:126-127`)。`job_stop` の既定 (`kill`) は `Stop` を呼び (`internal/tools/exec.go:483`)、`Stop` は `signaled` を設定しません (`jobs.go:457`)。そのため、スキーマが「`job_stop` で最後に送ったシグナル」としている `signal` が、既定の `job_stop` の後は出ません。
- **各案の出力** (`timeout_sec` で終了したジョブと、既定の `job_stop` で止めたジョブ):

```json
{"id": "job-1", "running": false, "exit_code": -1, "timed_out": true}
{"id": "job-2", "running": false, "exit_code": -1, "signal": "kill"}
```

```json
{"id": "job-1", "running": false, "exit_code": -1, "end_reason": "timeout"}
{"id": "job-2", "running": false, "exit_code": -1, "end_reason": "stopped", "signal": "kill"}
{"id": "job-3", "running": false, "exit_code": 0, "end_reason": "exited"}
```

上のコード ブロックが案 A、下のコード ブロックが案 B の出力です。

- **判断の影響**: どの案も項目の追加で、既存の項目の意味は変えません。A は `exec_run` と同じ名前を使います。B は 1 つの項目で理由を表しますが、`exec_run` と形が分かれます。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) `timed_out` (boolean。`timeout_sec` で終了させた場合だけ `true`) を追加し、既定の `job_stop` でも `signal: "kill"` を記録する
- [ ] B: `end_reason` (`exited`、`timeout`、`stopped`) を追加し、既定の `job_stop` でも `signal: "kill"` を記録する
- [ ] C: A と B の両方を追加する
- [ ] D: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。ジョブの状態に `timed_out` を追加し、既定の `job_stop` でも `signal: "kill"` を記録する。`end_reason` は追加しない。

**Recommendation**

推奨: A  
優先した基準: 既存のツール (`exec_run`) との名前の統一、追加する項目の少なさ。  
理由: エージェントは `exec_run` の `timed_out` をすでに知っています。停止は `signal` で分かり、どちらもなければ自然な終了です。受入条件は、時間切れ、既定の `job_stop`、シグナルを指定した `job_stop`、自然な終了の 4 つの場合の自動テスト (Linux と Windows の CI) と、`docs/*/tools.md` とヘルプ (`commands.md`) の更新とします。

**Related**

[Q-001](#q-001-今回の対象とする課題群)

### Q-005 BL-046 の変更の検出の方法

**Status**

解決済み

**Question**

(群 K を選んだ場合) 読み取りの後にファイルが変更されたことを、何で検出しますか。

**Context**

- **現状**: `fs_write` と `fs_edit` には、期待する内容や更新時刻を渡す引数がありません。`fs_read` の出力には `sha256` も更新時刻もありません。`fs_edit` の出力には `sha256` があります (`internal/tools/edit.go:61`)。`fs_stat` と `fs_list` の `mod_time` は秒までの書式 (RFC 3339、`internal/tools/files.go:118`) です。
- **案 A (SHA-256)**:
    - `fs_read` の出力に `sha256` を加えます。1 回の呼び出しでファイル全体を読んだ場合 (先頭から読み、`eof: true` で、`truncated` でない) だけ返します。値はファイルのバイト列のハッシュで、文字コードの変換の前のものです。
    - `fs_write` の出力に `sha256` を加えます (書き込んだ後のファイル全体。`offset` の指定と `append` では省きます)。
    - `fs_write` と `fs_edit` の入力に `expect_sha256` を加えます。指定した場合は、書き込む前に現在のファイルのハッシュと比べ、違えば書き込まずにエラー (`file changed: sha256 is <現在の値>, expected <指定した値>`) にします。ファイルがない場合もエラーです。省いた場合の動作は、いまと同じです。
    - ページを分けて読んだ大きなファイルのハッシュは、`fs_manifest` で得られます。
- **案 B (更新時刻)**: `fs_read` の出力に `mod_time` を加え、`fs_write` と `fs_edit` に `expect_mod_time` を加えます。ハッシュの計算は要りませんが、同じ秒の中の変更を見逃さないために、ナノ秒までの書式が要ります (いまの `mod_time` は秒までです)。更新時刻を保ったまま内容を変える操作 (`touch -r`、一部の展開や同期のツール) は検出できません。
- **共通の制約**: どちらも検出の仕組みで、排他の仕組みではありません。照合と書き込みの間に起きた変更は防げません。この点は、文書の制限に書きます。
- **判断の影響**: A では、`fs_edit` は追加の読み取りなしで照合できます (すでに全体を読んでいます)。`fs_write` は、`expect_sha256` を指定した場合だけ、既存のファイルを 1 回読みます。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) SHA-256 で検出する (`fs_read` と `fs_write` の出力に `sha256`、`fs_write` と `fs_edit` の入力に `expect_sha256`)
- [ ] B: 更新時刻で検出する (`fs_read` の出力に `mod_time`、入力に `expect_mod_time`)
- [ ] C: A と B の両方を追加する
- [ ] D: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。SHA-256 で検出する (`fs_read` と `fs_write` の出力の `sha256`、`fs_write` と `fs_edit` の入力の `expect_sha256`)。更新時刻による照合は追加しない。検出であり排他ではないことを、文書の制限に書く。

**Recommendation**

推奨: A  
優先した基準: 検出の確かさ、既存の出力 (`fs_edit` と `fs_manifest` の `sha256`) との統一、省いた場合の互換性。  
理由: 更新時刻は、ファイル システムの精度と、時刻を保つ操作に左右されます。SHA-256 は内容そのものを比べ、`fs_edit` の出力をそのまま次の `expect_sha256` に使えます。受入条件は、一致、不一致 (書き込まれないこと)、ファイルなし、文字コードの変換を伴う読み取り、分割して読んだ場合に `sha256` を返さないこと、の自動テストと、`docs/*/tools.md` とヘルプ (`files.md`) の更新とします。

**Related**

[Q-001](#q-001-今回の対象とする課題群)、[Q-006](#q-006-bl-047-で追加する小機能)

### Q-006 BL-047 で追加する小機能

**Status**

解決済み

**Question**

(群 K を選んだ場合) BL-047 の 4 つの小機能のうち、今回追加するものはどれですか。

**Context**

- **現状と、それぞれの仕様の案**:

| 選択肢 | 小機能 | 現状 | 仕様の案 |
| --- | --- | --- | --- |
| A | 末尾の読み取り | `fs_read` の負の `offset` は読み取りのエラーになります (`internal/tools/files.go:474`)。ヘルプは `fs_stat` との 2 回の呼び出しを案内しています (`help/files.md:16`) | `fs_read` の `offset` に負の値を渡すと、末尾から `-offset` バイトの位置から読みます (`job_read` の `offset` と同じ意味)。ファイルより大きい値は先頭からにします。テキストでは、位置が文字の途中の場合に、先頭の不完全な文字を飛ばします。`line_start` との併用と、大きさを報告しないファイル (`/proc` など) はエラーにします |
| B | 除外の glob | 除外できるのはディレクトリ名だけです。`exclude_dirs` は、指定すると既定値 (`.git`、`.hg`、`.svn`) を置き換えます (`internal/tools/search.go:46`、`:103`、`:523`) | `search_grep` と `search_find` に `exclude` (文字列の配列) を加えます。書式は `include` と同じ glob です (`/` を含まなければベース名、含めば相対パス)。一致したファイルを飛ばし、一致したディレクトリは配下ごと飛ばします。`exclude_dirs` の意味は変えません |
| C | `search_find` の詳細 | 返すのは `paths` だけです (`search.go:534`) | `details: true` を加えます。指定した場合は `entries` (`path`、`type`、`size`、`mode`、`mod_time`。`fs_list` の項目の `name` を `path` にした形) を返し、`paths` は空の配列にします。省いた場合の出力は、いまと同じです |
| D | 既存のファイルのモードの変更 | `fs_write` の `perm` は新しいファイルだけに効きます。`exec` グループを外した構成では、実行権限を付ける手段がありません | 形は [Q-007](#q-007-bl-047-のモードの変更の形) で確認します |
| E | `exclude_dirs` を既定値への追加に変える | 上の B の現状のとおり | `exclude_dirs: ["node_modules"]` でも `.git` を飛ばすようになります。既定値を外したい呼び出し (`.git` の中を検索する) の動作が変わる、互換性のない変更です |

- **補足**: `search_grep` と `search_find` は、既定で `.gitignore` に従います (`gitignore` の既定は `true`)。Git のリポジトリの中では、`.gitignore` にある生成物は、いまも検索されません。B が効くのは、`.gitignore` にないファイル (リポジトリに含まれる `*.min.js` など) と、Git の外のディレクトリです。
- **判断の影響**: A〜D は引数の追加で、省いた場合の動作は変わりません。E だけが既存の動作を変えます。選んだものごとに、自動テスト、ヘルプ、日英の `tools.md` を更新します。

**Answer**

選択方式: 複数選択

- [x] A: (推奨) 末尾の読み取り (`fs_read` の負の `offset`)
- [x] B: (推奨) 除外の glob (`search_grep` と `search_find` の `exclude`)
- [x] C: (推奨) `search_find` の `details`
- [x] D: (推奨) 既存のファイルのモードの変更 (形は Q-007)
- [x] E: `exclude_dirs` を既定値への追加に変える (互換性のない変更)
- [ ] F: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A、B、C、D、E が選択され、補足はない。A〜D は推奨案と一致する。E は推奨していない選択肢で、`exclude_dirs` を既定値 (`.git`、`.hg`、`.svn`) への追加に変える、互換性のない変更である。E の採用で、次の 2 点が未確定になった。1 つ目は、既定で除外されるディレクトリの中を検索する手段で、[Q-017](#q-017-既定の除外の中を検索する手段) で確認する。2 つ目は、同じ引数と同じ走査の処理を持つ `fs_manifest` を変更の対象に含めるかで、[Q-018](#q-018-fs_manifest-の-exclude_dirs-の扱い) で確認する (`bridge` の `transfer_pull` が `fs_manifest` を `exclude_dirs: []` で呼んでいるため)。互換性のない変更の知らせ方は、開発ガイドの規則 (リリース ノートの先頭に明記) に従う。D の形は [Q-007](#q-007-bl-047-のモードの変更の形) で決まった。

**Recommendation**

推奨: A、B、C、D  
優先した基準: 省いた場合の互換性、1 回の呼び出しで済むこと、既存の引数 (`job_read` の `offset`、`include` の書式、`fs_list` の項目) との統一。  
理由: 4 つとも追加だけで実現でき、往復の回数と、`max_matches` の無駄な消費を減らします。E は、既定値を意図して外している呼び出しの結果を黙って変えるため、勧めません。B の `exclude` があれば、`exclude_dirs` を使わずに除外を足せます。

**Related**

[Q-005](#q-005-bl-046-の変更の検出の方法)、[Q-007](#q-007-bl-047-のモードの変更の形)、[Q-017](#q-017-既定の除外の中を検索する手段)、[Q-018](#q-018-fs_manifest-の-exclude_dirs-の扱い)

### Q-007 BL-047 のモードの変更の形

**Status**

解決済み

**Question**

([Q-006](#q-006-bl-047-で追加する小機能) で D を選んだ場合) 既存のファイルのモードの変更は、どの形で提供しますか。

**Context**

- **現状**: `fs_*` のツールに、既存のファイルのモードを変える手段がありません。`fs_write` の `perm` の説明は「新しいファイルの 8 進のモード (Windows では無視)」です。`bridge` の転送は、最初の単位の `fs_write` に `perm` を渡しています (`internal/bridge/transfer.go:440-444`。対象は新しい `.part` のファイルです)。
- **案 A (新しいツール `fs_chmod`)**: 引数は `path` と `perm` (8 進。例 `0755`) だけです。シンボリック リンクはリンク先を変えます。`files` グループの変更系のツールとして扱います (`--read-only` では非公開、`--confirm destructive` の対象、`--allow-path` は書き込みとして検査、操作ログに記録)。Windows では公開しません (`exec_sudo` と同じく、対応しない OS では一覧に出ません)。ツールが 1 つ増えるため、すべてのクライアントのツールの一覧が 1 件ぶん長くなります。
- **案 B (`fs_write` の `perm` を既存のファイルにも適用)**: 新しいツールは増えませんが、モードだけを変えたい場合も内容の書き込みが必要です。また、いま `perm` を付けて既存のファイルを上書きしている呼び出しは、これまで変わらなかったモードが変わります。
- **判断の影響**: A では、ツールの数、`docs/*/tools.md` のツールの一覧、ヘルプ、`--tools` のグループの表が変わります。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) 新しいツール `fs_chmod` (`path`、`perm`) を追加する
- [ ] B: `fs_write` の `perm` を既存のファイルにも適用する
- [ ] C: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。新しいツール `fs_chmod` (`path`、`perm`) を追加する。`files` グループの変更系のツールとし、Windows では公開しない。

**Recommendation**

推奨: A  
優先した基準: 既存の引数の意味を変えないこと、内容に触れずにモードだけを変えられること。  
理由: B は、既存の呼び出しの結果を変え、内容の書き直しも要ります。A は、制限付きの構成 (`--tools files,search`) でスクリプトに実行権限を付けるという、課題の目的に直接こたえます。ツールが 1 件増える負担は、引数が 2 つの小さな定義に留まります。

**Related**

[Q-006](#q-006-bl-047-で追加する小機能)

### Q-008 BL-052 の 407 のエラーの文

**Status**

解決済み

**Question**

(群 K を選んだ場合) 経路プロキシが Basic 以外の認証方式だけを提示した場合のエラーは、どの形にしますか。

**Context**

- **現状**: `backscratcher connect` は、応答のヘッダーをデバッグの出力 (`-dd`) にだけ渡します (`internal/routeproxy/routeproxy.go:352`)。407 では、資格情報を送っていれば `rejected the credentials of USER (407)`、送っていなければ `requires authentication (407); give USER@ in -H or HTTP_PROXY_USER` を出します (`routeproxy.go:364-367`)。プロキシが Negotiate や NTLM だけを提示している場合も同じ文になり、利用者はパスワードの誤りと受け取ります。文書のトラブルシューティングの表 (`docs/ja/ssh-proxy.md:210-211`) も、この 2 つの文だけを載せています。
- **案 A**: 407 の応答の `Proxy-Authenticate` から方式の名前を集めます。Basic が 1 つも含まれない場合だけ、次の文にします。Basic が含まれる場合と、ヘッダーがない場合は、いまの文のままです。終了コードは変えません。

```text
SSH route proxy proxy.example:8080 offers only Negotiate, NTLM authentication (407); backscratcher connect supports only Basic
```

- **案 B**: A に加えて、いまの 2 つの文にも、提示された方式を付けます。

```text
SSH route proxy proxy.example:8080 rejected the credentials of alice (407; offered: Basic, NTLM)
```

- **判断の影響**: どちらも、日英の `ssh-proxy.md` のトラブルシューティングの表に行を加えます。B は、既存の文が変わるため、文を照合している利用者のスクリプトがあれば影響します。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) Basic が提示されていない場合だけ、新しい文にする
- [ ] B: A に加えて、既存の 2 つの文にも提示された方式を付ける
- [ ] C: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。Basic が提示されていない 407 の場合だけ新しい文にし、既存の 2 つの文と終了コードは変えない。

**Recommendation**

推奨: A  
優先した基準: 既存のエラーの文を変えないこと、誤解 (パスワードの誤り) を生む場合だけを直すこと。  
理由: 課題の害は、対応していない方式のプロキシでパスワードの入力を繰り返し、アカウントがロックされることです。A はその場合を直します。受入条件は、Basic のみ、Basic と NTLM、Negotiate と NTLM のみ、ヘッダーなし、の 4 つの応答の自動テストと、文書の表の更新とします。

**Related**

[Q-001](#q-001-今回の対象とする課題群)

### Q-009 BL-053 のセッションのログの範囲

**Status**

解決済み

**Question**

(群 K を選んだ場合) 終了したセッションの理由を CLI から確認できるようにするために、今回追加するものはどれですか。

**Context**

- **現状**: 切り離したセッション (`session start --detach`) の出力は、セッションのディレクトリの `NAME.log` に書かれます。次の開始で `NAME.log` は切り詰められます (`internal/session/cmd.go:196` の `O_TRUNC`)。動いていないセッションへの `call`、`status`、`stop` は、固定の文 (`no session "NAME" is running; start one with: ...`) と終了コード 4 を返します (`internal/session/session.go:121-123`)。`session status` の JSON (`session.go` の `State`) に、ログの場所はありません。文書とスキルは、OS ごとに異なるディレクトリの `NAME.log` を見るよう案内しています (`docs/ja/cli-without-mcp.md:237`、`.agents/skills/backscratcher-cli/SKILL.md:139`)。前面のセッションは、端末に出力するため、ログのファイルを持ちません。
- **それぞれの仕様の案**:

| 選択肢 | 追加するもの | 仕様の案 |
| --- | --- | --- |
| A | `session logs` | `backscratcher session logs [--session NAME] [--previous]` が、`NAME.log` (`--previous` では 1 つ前のログ) を標準出力へ出します。セッションが動いていなくても読めます。ログがない場合は、理由を標準エラーに出して終了コード 1 です |
| B | 直前のログを残す | `session start --detach` は、既存の `NAME.log` を `NAME.log.1` へ改名してから、新しいログを作ります。残すのは 1 世代です |
| C | エラーの文の案内 | 動いていないセッションへの `call`、`status`、`stop` で、`NAME.log` がある場合は、いまの文の後に `; the last detached session left a log: backscratcher session logs --session NAME` を足します。終了コード 4 は変えません。ログの内容は文に含めません |
| D | 状態にログの場所 | `session status` と `session list` の JSON に、切り離したセッションの `log` (ログのパス) を加えます |
| E | `session dir` | セッションのディレクトリのパスを出力します (`ssh-pass dir` と同じ形) |
| F | 応答しないソケットの報告 | `session list` が、応答しないソケットを別の項目として報告します。いまは黙って飛ばします (`session.go:168-176`)。開始のときに残ったソケットを片付ける処理は、すでにあります |

- **判断の影響**: A〜D は、エージェントが OS ごとのディレクトリを推測せずに、切断の理由を読めるようにします。選んだものごとに、自動テスト、使い方の文、日英の `cli-without-mcp.md` と `client.md`、スキルの `SKILL.md` を更新します。

**Answer**

選択方式: 複数選択

- [x] A: (推奨) `session logs`
- [x] B: (推奨) 直前のログを 1 世代残す
- [x] C: (推奨) エラーの文に `session logs` の案内を足す
- [x] D: (推奨) 状態の JSON に `log` を加える
- [ ] E: `session dir`
- [ ] F: `session list` の応答しないソケットの報告
- [ ] G: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A、B、C、D が選択され、補足はない。推奨案と一致する。`session logs`、直前のログの 1 世代の保持、エラーの文への案内、状態の JSON の `log` を追加する。`session dir` と、応答しないソケットの報告は追加しない。

**Recommendation**

推奨: A、B、C、D  
優先した基準: エージェントが次に打つコマンドをエラーの文から知れること、終了コードと既存の文の先頭を変えないこと。  
理由: A と C で、エージェントは 1 回の呼び出しで理由を読めます。B がないと、再び開始した時点で理由が消えます。D は、動いているセッションのログの場所を機械的に得る手段です。E は A があれば要らず、F は開始のときの片付けがあるため、効果が小さいと判断しました。C でログの最後の行を文に含めない理由は、接続先の出力がそのままエラーの文に入るのを避けるためです。

**Related**

[Q-001](#q-001-今回の対象とする課題群)

### Q-010 BL-114 の truncated の扱い

**Status**

解決済み

**Question**

(群 K を選んだ場合) ツールによって意味が異なる `truncated` を、どう扱いますか。

**Context**

- **現状**: `truncated` の意味は、ツールごとに `docs/ja/tools.md` の「出力の上限」の表 (49〜60 行) と、各ツールのスキーマの説明に書かれています。対策元の「本来あるべき姿」は未定でした。今回の確認で、表とヘルプに、実装と合わない記述を見つけました (この案件の残課題一覧の BL-138、BL-139)。
    - 表の `proc_list` の行は「先頭と末尾を残して省略マーカーを挿入する」ですが、実装は `max_processes` (既定 500) 件で打ち切り、`truncated: true` と `total` を返します (`internal/tools/system.go:303-304`)。英語版 (`docs/en/tools.md:57`) も同じです。
    - 表に `svc_list` (2000 件で打ち切り、`truncated: true`) がありません。
    - `help_get` の network のトピック (`internal/tools/help/network.md:16`) は `body_truncated` と `body_bytes` と書いていますが、実際の名前は `response_body_truncated` と `response_body_bytes` です。
- **案 A**: コードは変えません。表とヘルプを実装に合わせ、表の前に共通の意味を 1 文で書きます (`truncated` と `*_truncated` は、結果が上限で欠けていることを示し、続きの取り方は表のとおり、という内容)。
- **案 B**: 意味ごとに項目の名前を分けます (例: 件数の上限は `truncated`、バイトの上限は `output_truncated`)。既存の出力の名前が変わる、互換性のない変更です。
- **判断の影響**: A では、BL-114、BL-138、BL-139 を 1 つの PR で閉じます。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) コードは変えず、表とヘルプを実装に合わせて直す
- [ ] B: 意味ごとに項目の名前を分ける (互換性のない変更)
- [ ] C: 何もしない (BL-114 を「対処しない」で閉じ、BL-138 と BL-139 は残課題に残す)
- [ ] D: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。コードは変えず、「出力の上限」の表とヘルプを実装に合わせて直す。BL-114 と、この案件の残課題一覧の BL-138、BL-139 を 1 つの PR で扱う。

**Recommendation**

推奨: A  
優先した基準: 既存の出力の互換性、文書が実装と一致すること。  
理由: どのツールでも `truncated` は「結果が欠けている」を表しており、違いは続きの取り方です。これは表で説明できます。名前を分ける利点は小さく、すべてのクライアントに影響します。受入条件は、表の各行を実装と照合した結果を PR に記録することと、ヘルプの項目名がスキーマと一致することを確かめる自動テストを加えられるかを設計で判断することです。

**Related**

[Q-001](#q-001-今回の対象とする課題群)

### Q-011 群 M で実施する検証

**Status**

解決済み

**Question**

(群 M を選んだ場合) 次の検証のうち、今回実施するものはどれですか。

**Context**

- **それぞれの方法の案と、確かめた前提**:

| 選択肢 | 課題 | 方法の案 | 前提の確認 |
| --- | --- | --- | --- |
| A | BL-099 (Linux と macOS) | `internal/term` に、実際の疑似端末を開き、未読の入力を書き込んでから `FlushInput` を呼ぶと読み取れなくなることの自動テストを加えます。WSL と、CI の ubuntu-latest と macos-latest で動かします | WSL の疑似端末で、`tcflush` (`TCIFLUSH`) が未読の `y` を捨て、その後の入力は読めることを確認しました。実装は `internal/term/flush_linux.go:12`、`flush_darwin.go:12` です |
| B | BL-099 (Windows) | back-win の実際のコンソールで、前面のセッション (`--confirm fs_remove` の接続先) の確認が出る前に `y` と Enter を入力しても承認にならないことを、手順で確認します。同じ手順で、Enter だけでの拒否 (BL-098 の小項目) も確認します | キーの入力は、back-win のユーザーの手作業です。Windows PowerShell 5.1 と PowerShell 7.7.0 の両方で行います |
| C | BL-101 | podman の Debian 11 のコンテナーで、OpenSSH 8.4 の `ssh` に対し、既定では保存済みのパスワードを渡さないこと、`BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` ではパスワード認証の問い合わせにだけ答えることを確認します | `docker.io/library/debian:11` の `openssh-client` は 8.4p1 (`1:8.4p1-5+deb11u7`) であることを確認しました |
| D | BL-124 (従来の sudo) | CI の「Test sudo with a password」の手順を、従来の sudo の環境 (`ubuntu-24.04` のランナー) でも実行するジョブを加えます | いまの ubuntu-latest は `ubuntu-26.04` で、sudo は sudo-rs です。`ubuntu-24.04` の sudo の版は、最初の実行のログで確かめます。Debian 11 のコンテナーの sudo は 1.9.5p2 (従来の sudo) であることを確認しました |
| E | BL-124 (`pty` のジョブ) | `pty: true` のジョブから起動した sudo の、`use_pty` ありとなしでの終了の自動テストを、D と同じ手順に加えます | 既存の手順 (`.github/workflows/ci.yml` の `run()`) にテストの名前を足す形です |
| F | BL-125 | CI の windows-latest に、テスト専用のサービス (テストのバイナリ自身をサービスとして登録し、停止の要求に遅れて応じるもの) を置き、`svc_control` の `wait_sec` が切れたときに `in_progress` が返ることの自動テストを加えます。環境変数を設定した場合だけ実行します (Linux の `BACKSCRATCHER_TEST_SYSTEM_UNITS` と同じ扱い) | CI の windows-latest は Windows Server 2025 です。ランナーでサービスを登録できることは、最初の実行で確かめます。登録できない場合は、test-bed での手作業に変えるかを確認します |
| G | BL-111 | podman の sshd のコンテナーへの経路の速度を絞り、大きな `transfer_push` の最中の、ポート転送の速度と MCP の応答時間を測ります | WSL のカーネルには `tbf` と `netem` がモジュールとしてあります。rootless のコンテナーから使えるかは未確認です。合格の基準 (応答時間と、データの割合の下限) が決まっていないため、選んだ場合は基準の Q を追加します |
| H | BL-124 (接続の終了時) | パスワードが必要な sudo でも、接続の終了時にコマンドを終了させるよう、設計を変えます | いまは、askpass を呼び出しの終了時に片付けるため `sudo -n` を使い、コマンドが残る場合があることを制限として文書に書いています (`docs/ja/development.md:461`)。変える場合は、パスワードを接続の終了まで保持する設計の Q を追加します |

- **判断の影響**: 選んだ検証は、結果を該当する文書の検証済みの範囲に反映します。選ばなかった項目は、未検証のまま、この案件の残課題一覧へ転記します。BL-124 の残りの小項目 (sudo-rs が `timestamp_timeout` と `use_pty` を適用したかの個別の確認) は、D で従来の sudo でも同じテストが通れば、目的を満たすと考えます。

**Answer**

選択方式: 複数選択

- [x] A: (推奨) BL-099 の疑似端末での自動テスト (Linux と macOS)
- [x] B: (推奨) BL-099 の Windows のコンソールでの手順の確認 (back-win のユーザーの手作業)
- [x] C: (推奨) BL-101 の Debian 11 のコンテナーでの確認
- [x] D: (推奨) BL-124 の従来の sudo での CI のジョブ
- [x] E: (推奨) BL-124 の `pty` のジョブからの sudo の自動テスト
- [x] F: (推奨) BL-125 の CI のテスト専用のサービス
- [ ] G: BL-111 の速度を絞った経路での計測 (基準の Q を追加)
- [ ] H: BL-124 の接続の終了時の終了の設計の変更 (設計の Q を追加)
- [ ] I: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A、B、C、D、E、F が選択され、補足はない。推奨案と一致する。BL-099 (A、B)、BL-101 (C)、BL-124 の従来の sudo と `pty` のジョブ (D、E)、BL-125 (F) を実施する。B は back-win のユーザーの手作業で、[Q-015](#q-015-bl-098-の過去の記録の項目の分類) の P-07 も同じ手順で確かめる。G (BL-111) と H (BL-124 の接続の終了時の終了) は選ばれなかったため、未検証のまま、この案件の残課題一覧へ転記する。D と F の CI のランナーでの実現性は、Context のとおり最初の実行で確かめ、できない場合は Q を追加する。

**Recommendation**

推奨: A、B、C、D、E、F  
優先した基準: 合否を機械的に判定できること、製品のコードを変えないこと、追加の環境が要らないこと。  
理由: A、C、D、E、F は、テストまたはコンテナーの手順の成否で判定できます。B は手作業ですが、手順は短く、Windows の実際のコンソールでしか確かめられません。G は、合格の基準が未定で、速度を絞る手段の実現性も未確認です。H は、検証ではなく設計の変更で、パスワードの保持の期間を延ばす判断が要ります。H を選ばない場合、該当する行は「未検証」のまま、制限の記述と対にして残します。

**Related**

[Q-001](#q-001-今回の対象とする課題群)、[Q-012](#q-012-bl-127-の扱い)、[Q-015](#q-015-bl-098-の過去の記録の項目の分類)

### Q-012 BL-127 の扱い

**Status**

解決済み

**Question**

(群 M を選んだ場合) `GOPROXY=direct` での取得の失敗 (BL-127) を、どう扱いますか。

**Context**

- **今回の確認** (WSL、go1.27.3、Git 2.56.0、空のモジュール キャッシュ):
    - `GOPROXY=direct go list -m github.com/hondarer/backscratcher-mcp@main` は、改名後の名前でも `git fetch --unshallow` の `fatal: shallow file has changed since we read it` で失敗しました (3 回中 3 回)。`github.com/modelcontextprotocol/go-sdk@main` は成功しました。
    - `GIT_TRACE` の記録では、Go はタグ (このリポジトリは 15 個) を 1 つずつ `git fetch -f --depth=1` で取得し、Git はそのたびに `git maintenance run --auto --no-quiet --detach` を裏で起動していました。
    - 環境変数で `maintenance.auto=false` と `gc.auto=0` を指定すると (`GIT_CONFIG_COUNT=2` など)、同じコマンドは成功しました (2 回中 2 回、`v0.0.0-20261207223638-c37f407764ea` に解決)。
    - このことから、原因は、裏で動く Git の自動メンテナンスが浅い取得の記録 (`shallow` ファイル) を書き換え、続く `git fetch --unshallow` と競合することと考えられます。リポジトリの内容やタグの形式の問題ではありません。
- **影響**: 既定の `GOPROXY` (proxy.golang.org) を使う利用者には影響しません。文書 (`README.md`、`docs/`) に、`go install` でモジュールを取得する手順はありません。
- **判断の影響**: B では、どの文書にもない取得の方法についての記述が新しく増えます。C は、ユーザーのアカウントでの公開の投稿になります。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) リポジトリでは対処しない。原因と回避の方法をこの案件の記録に残して、BL-127 を閉じる
- [ ] B: A に加えて、開発ガイド (`docs/*/development.md`) に回避の方法を書く
- [ ] C: A に加えて、上流 (Go) へ報告する (文案は claude code が作り、投稿はユーザーが行う)
- [ ] D: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。リポジトリでは対処せず、原因と回避の方法をこの案件の記録 (簡易 ADR の LADR-007 と全体管理文書) に残して BL-127 を閉じる。文書への記載と、上流への報告は行わない。

**Recommendation**

推奨: A  
優先した基準: 文書は、利用者に案内している手順だけを扱うこと。  
理由: 原因はこのリポジトリの外にあり、案内している導入の方法 (リリースのバイナリ) には影響しません。上流への報告は有益ですが、公開の投稿はユーザーの判断です。

**Related**

[Q-001](#q-001-今回の対象とする課題群)、[Q-011](#q-011-群-m-で実施する検証)

### Q-013 BL-096 の未検証の項目の分類

**Status**

解決済み

**Question**

(群 N を選んだ場合) `docs/ja` の未検証の項目を、次の表の既定の分類で扱ってよいですか。

**Context**

- **経緯と背景**: BL-096 は、未検証の項目のそれぞれについて「検証する」か「対象外として明記する」かを決めることを求めています。対策元の一覧は、文書の再構成 (BL-090) の前の行番号で書かれているため、`main` の `docs/ja` の「未検証」をすべて集め直し、環境ごとに 25 項目にまとめました。
- **分類の意味**:
    - **検証**: この案件で検証し、結果で文書の行を書き換えます。
    - **維持**: いまは検証しません。文書の「未検証」の行はそのまま残します (`AGENTS.md` は、未検証の項目を明記することを求めています)。
    - **対象外**: 検証しないと決め、「未検証」の行を消して、制限の節に対象外として書きます。
- **表**:

| ID | 項目 (文書と行) | この環境で使える手段 | 既定の分類 |
| --- | --- | --- | --- |
| U-01 | arm64 の Linux の接続先での主なツール (`reference.md:352`、`session-env.md:164`、`client-proxy.md:149`、`port-forward.md:197`、`user-guide.md:712` の arm64 の部分) | CI の arm64 のランナーでの自動テスト ([Q-016](#q-016-arm64-の-ci-ジョブの追加)) | 検証 (自動テストを検証済にし、SSH 経由の実機は未検証のまま書き分ける) |
| U-02 | Windows Server (上と同じ行の Windows Server の部分、`code-server.md:282`、`remote-dns.md:306`) | CI の windows-latest は Windows Server 2025 | 検証 (文書の修正だけ。自動テストの環境に Windows Server 2025 と明記し、SSH 経由の実機と各スキルは未検証のまま) |
| U-03 | macOS の arm64 での自動テスト (各文書の「CI の macos-latest」) | CI の macos-latest は `macos-26-arm64` | 検証 (文書の修正だけ。環境に arm64 と明記) |
| U-04 | `env_init` と `env_clear` を非公開にした構成での、起動時の初期化の失敗 (`operations.md:318`、`session-env.md:161`) | 自動テスト (WSL、CI) | 検証 |
| U-05 | `authorized_keys` の `command=` と `ForceCommand` による起動コマンドの固定 (`operations.md:317`、`session-env.md:160`) | podman の sshd のコンテナー | 検証 |
| U-06 | セッション環境の、SSH 経由の Linux の接続先 (`session-env.md:163`) | podman の sshd のコンテナー (実機ではなくコンテナーと明記) | 検証 |
| U-07 | OpenSSH 8.4 での ssh-pass (`ssh-password.md:209`) | [Q-011](#q-011-群-m-で実施する検証) の C | Q-011 の回答に従う |
| U-08 | `svc_control` の Windows の実際のサービスでの時間切れ (`tools.md:1279`) | Q-011 の F | Q-011 の回答に従う |
| U-09 | sudo のコマンドの終了の 2 行 (`development.md:469-470`) | Q-011 の D、E、H | Q-011 の回答に従う |
| U-10 | Docker Engine を経路にした接続 (`container.md:114`) | CI の ubuntu-latest の Docker Engine で `deploy.sh` と `probe.sh` を実行 | 維持 (検証に変えることもできます) |
| U-11 | `kubectl` と Kubernetes (`container.md:116`) | CI で kind を使う方法があるが、作業量が大きい | 維持 |
| U-12 | Windows の接続先での PowerShell 7 とほかの HTTP クライアントの、クライアント経由のプロキシ (`client-proxy.md:148`) | back-win (接続先を同じ機械の `backscratcher.exe` にする) | 維持 (検証に変えることもできます) |
| U-13 | Windows の手元から ssh 経由の接続先での `session` と `call` (`cli-without-mcp.md:255`) | back-win から WSL の sshd のコンテナーへ接続 | 維持 (検証に変えることもできます) |
| U-14 | `fetch.sh` の macOS での動作 (`vscode-remote-ssh.md:294`) | CI の macos-latest で実行する方法があるが、VS Code の配布物の取得が要る | 維持 |
| U-15 | macOS の実機での接続 (`reference.md:351`、`client-proxy.md:149`、`port-forward.md:197`、`cli-without-mcp.md:256`、`ssh-password.md:211`、`ssh-proxy.md:240`、`session-env.md:166`、`code-server.md:282`) | なし (機材がない) | 維持 |
| U-16 | arm64 の実機での各スキル (`code-server.md:274`、`remote-dns.md:281`、`vscode-remote-ssh.md:49`、`:298`) と Windows の arm64 | なし (CI の arm64 のランナーでの導入の確認は、別の作業として可能) | 維持 |
| U-17 | Windows の接続先の残り (既定のシェルが bash、入れ子の経路、ドメイン ユーザー、ほかの OpenSSH の版。`user-guide.md:711-712`) | 一部は test-bed (使用中)。BL-123 と同じ範囲 | 維持 (群 G) |
| U-18 | Basic 以外の認証を求めるプロキシと、cntlm を挟む方法 (`client-proxy.md:147`、`ssh-proxy.md:246`) | NTLM のプロキシをコンテナーで用意する方法があるが、作業量が大きい | 維持 |
| U-19 | Copilot の SDK の内部と、拡張ホストの拡張機能が直接行う名前解決 (`remote-dns.md:280`) | なし (対象を列挙できない) | 維持 |
| U-20 | ブラウザーの中の Web 拡張 (`remote-dns.md:282`) | なし | 対象外 (接続先のプロセスではないため、仕組みの対象になりません。制限に書きます) |
| U-21 | Windows の接続先での Copilot CLI と Copilot Chat の remote-dns (`remote-dns.md:305`) | サインインと test-bed が必要 | 維持 |
| U-22 | CLI での利用の、ブラウザーの code-server、手元の VS Code、エージェントの認証と推論 (`cli-without-mcp.md:251`) | ユーザーの画面の操作とサインインが必要 | 維持 |
| U-23 | Copilot と BYOK の残り (認証の期限切れの後、複数の接続、通常の TCP の SSH の経路、`chat.utilityModel`、実際の Azure OpenAI。`coding-agents.md:163`、`:167`、`:206`、`:211`、`:212`、`:231`、`:232`) | 外部のサービスとサインインが必要 | 維持 |
| U-24 | agy、Claude Code、Codex、Grok の、接続先への配置、認証、推論 (`coding-agents.md:241`、`:255`) | 外部のサービスとサインインが必要 | 維持 |
| U-25 | VS Code の実際のクライアントが要る項目 (`update.mode`、接続中の版の更新の要求、`start.sh --commit` の実機での接続、印の引き継ぎ、既定の 3 時間、`ssh-key.sh`。`vscode-remote-ssh.md:182`、`:274`、`:276`、`:287`、`:292`、`:297`) | ユーザーの VS Code の操作が必要。BL-119 と同じ範囲 | 維持 (群 G) |

- **解決済みの小項目**: 対策元の「ポート転送の文書に検証済みの範囲がない」は、`docs/ja/port-forward.md` に節ができており、解決済みです。
- **受け皿の案**: 「維持」の項目は、文書の行を正とし、この案件の残課題一覧には、必要な環境ごとの 5 項目 (macOS の実機、arm64 の実機、Windows の接続先の残り、外部のサービスとサインイン、ユーザーの VS Code の操作) にまとめて転記します。BL-096 は、この転記で閉じます。
- **判断の影響**: 「検証」の項目は、最終仕様の群 N の章に作業として入れます。既定の分類では、U-01〜U-06 の 6 項目です (U-07〜U-09 は Q-011 に従います)。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) 表の既定の分類のとおりにする (受け皿の案を含む)
- [ ] B: 一部を変える (変える ID と分類を補足に記入。例: `U-10 検証、U-18 対象外`)
- [ ] C: 検証は追加せず、すべて維持にする (受け皿の案だけを行う)
- [ ] D: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。表の既定の分類のとおり、U-01〜U-06 を検証し、U-07〜U-09 は [Q-011](#q-011-群-m-で実施する検証) の回答 (U-07 は C、U-08 は F、U-09 は D と E を実施し、H の行は未検証のまま) に従い、U-20 を対象外として制限に書き、ほかは維持する。維持の項目は、環境ごとの 5 項目にまとめて、この案件の残課題一覧へ転記する。

**Recommendation**

推奨: A  
優先した基準: 1. 配布しているバイナリ (arm64) が自動テストで確かめられること、2. 追加の機材、サインイン、ユーザーの手作業が要らないこと、3. 文書の規約 (未検証の項目を明記する) に従うこと。  
理由: U-01〜U-06 は、CI、自動テスト、podman だけで合否を判定できます。U-10、U-12、U-13 は、この環境で実施できますが、それぞれ新しい CI の手順や back-win の作業が要るため、既定では維持にしました。希望する場合は B で検証に変えてください。対象外にするのは、仕組みの上で対象にならない U-20 だけです。

**Related**

[Q-011](#q-011-群-m-で実施する検証)、[Q-014](#q-014-bl-097-の未実装の制限の分類)、[Q-015](#q-015-bl-098-の過去の記録の項目の分類)、[Q-016](#q-016-arm64-の-ci-ジョブの追加)

### Q-014 BL-097 の未実装の制限の分類

**Status**

解決済み

**Question**

(群 N を選んだ場合) 「未実装」または「不足」と読める制限の 17 項目を、すべて制限として維持してよいですか。

**Context**

- **経緯と背景**: BL-097 は、文書の制限のうち、設計上の境界ではなく、未実装または不足と読めるものについて、「実装する」か「制限として維持する」かの判断を求めています。対策元の分類は、レビューの担当の判断でした。`main` の文書で、各項目の現在の記述を確かめました。
- **表** (既定の分類は、L-09 を除き、すべて「維持」です):

| ID | 項目 | 現在の記述 | 補足 |
| --- | --- | --- | --- |
| L-01 | ポート転送は TCP だけ (Unix ソケットと UDP がない) | `port-forward.md:203` | 過去の案件で「容認」 |
| L-02 | 経路プロキシは CONNECT と Basic だけ (SOCKS、TELNET、NTLM、Negotiate、Digest、TLS、リダイレクトがない) | `ssh-proxy.md:246` | 過去の案件で「対処不要」。誤解を生むエラーの文は BL-052 ([Q-008](#q-008-bl-052-の-407-のエラーの文)) で直します |
| L-03 | 2 段目以降の区間のプロキシがない | `ssh-proxy.md:247` | 過去の案件で「対処不要」 |
| L-04 | プロキシのパスワードの `SSH_ASKPASS` と、OS の資格情報ストアがない | `ssh-proxy.md:248`、`ssh-password.md:221` | 過去の案件で「対処不要」 |
| L-05 | remote-dns に逆引きと `gethostbyname` がない | `remote-dns.md:313` | |
| L-06 | VS Code Remote - SSH のスキルは Linux (glibc) だけ | `vscode-remote-ssh.md:311` | |
| L-07 | Windows のコンテナーに対応しない | `container.md:126` | |
| L-08 | Copilot CLI 以外の CLI に、検証済みの導入の手順がない | `coding-agents.md:255`、`backscratcher-coding-agents/SKILL.md:8`、`:30` | 外部のサービスとサインインが必要 (Q-013 の U-24) |
| L-09 | agy と Grok の配布元を「追記します」としている | 該当する記述は、いまの `coding-agents.md` にありません | 解決済み (何もしない) |
| L-10 | 接続先の `backscratcher` が強制終了されると、Windows の名前解決の設定が、次の起動か再起動まで残る | `remote-dns.md:106`、`:114` (承諾を得る手順を含む) | 「接続中だけ資源を使う」という原則に関わります。直す場合は、監視のプロセスの設計が要ります |
| L-11 | VS Code Server に remote-dns がなく、Web Fetch が失敗する | `vscode-remote-ssh.md:309` | |
| L-12 | VS Code Server が、セッションの終了の後も残る | `vscode-remote-ssh.md:310` (`cleanup.sh` で止める) | L-10 と同じ原則に関わります |
| L-13 | `/tmp/mcp-<ランダム>/mcp.sock` を掃除しない | `vscode-remote-ssh.md:233` (名前で区別できないため、という理由を含む) | |
| L-14 | シェルのないコンテナーでは、スクリプトを使えない | `container.md:128` | |
| L-15 | `wsl.exe` を挟む経路では、connect スキルのスクリプトを使えない | `user-guide.md:723` | |
| L-16 | 環境のツールを非公開にした構成では、起動時の初期化の失敗から回復できない | `session-env.md:177`、`reference.md:364` | 失敗の動作は Q-013 の U-04 で検証します |
| L-17 | ssh-pass は、鍵のパスフレーズ、ワンタイム パスワード、パスワードの変更の要求に答えない | `ssh-password.md:219` | |

- **対策元が「設計上の境界」とした 13 項目**: 制限としてすでに書かれており、判断は不要と考えます (何もしません)。
- **判断の影響**: A では、製品のコードは変えず、BL-097 を閉じます。BL-051 (名前解決のフォールバック) は、群 L の課題として別に残ります。B で実装の候補にした項目は、この案件の残課題一覧に、新しい課題として 1 件ずつ起票します (この案件では実装しません)。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) 17 項目のすべてを表のとおりにする (L-09 は解決済み、ほかは制限として維持)
- [ ] B: 一部を実装の候補として起票する (ID を補足に記入。例: `L-10、L-12`)
- [ ] C: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。17 項目のうち L-09 は解決済み、ほかの 16 項目は制限として維持する。実装の候補としての起票はしない。製品のコードは変えず、BL-097 を閉じる。

**Recommendation**

推奨: A  
優先した基準: 過去の判断 (容認、対処不要) を、新しい需要の根拠なしに覆さないこと。  
理由: どの項目も、文書に制限として書かれ、回避の方法があるものは併記されています。対策元に、利用者からの要望の記録はありません。L-10 と L-12 は製品の原則に関わるため、原則を優先して直したい場合は、B で起票してください。この 2 つは、ユーザーの考えで決まる項目です。

**Related**

[Q-013](#q-013-bl-096-の未検証の項目の分類)、[Q-015](#q-015-bl-098-の過去の記録の項目の分類)

### Q-015 BL-098 の過去の記録の項目の分類

**Status**

解決済み

**Question**

(群 N を選んだ場合) 過去の記録に残る、受け皿のない項目を、次の表の既定の分類で扱ってよいですか。

**Context**

- **経緯と背景**: BL-098 は、`docs/prompts/past/` の記録に、持ち越しや未確認として残り、どの残課題一覧にも入っていない項目を挙げています。それぞれを、いまの文書と突き合わせました。文書に「未検証」または制限としてすでにある項目は、[Q-013](#q-013-bl-096-の未検証の項目の分類) と [Q-014](#q-014-bl-097-の未実装の制限の分類) の表で扱うため、ここでは対応する ID だけを示します。
- **表 1: Q-013 と Q-014 の表で扱う項目** (この Q での判断は不要です):

| 過去の記録の項目 | 対応する ID |
| --- | --- |
| code-server の arm64 の実機、arm64 の接続先、macOS のクライアント | U-15、U-16 |
| Docker Engine と kubectl | U-10、U-11 |
| VS Code の、接続中の版の更新の要求、`update.mode`、既定の 3 時間、`ssh-key.sh` | U-25 |
| Unix ソケットと UDP の転送、経路プロキシの未対応の方式、資格情報の保存先 | L-01〜L-04 |
| cntlm での検証 | U-18 |
| 接続先の強制終了の後の、即時の片付け | L-10 |
| `wsl.exe` の経路への、スクリプトの対応 | L-15 |
| セッション環境の、`command=` での固定、非公開の構成での失敗、Linux、arm64、Windows、macOS | U-04〜U-06、U-15、U-16 |
| Windows の remote-dns の、Copilot、Windows Server、arm64 | U-02、U-16、U-21 |
| Copilot の SDK の内部と、拡張ホストでの名前解決 | U-19 |
| macOS のクライアントでの ssh-pass | U-15 |

- **表 2: 文書に記載のない項目** (この Q で判断します):

| ID | 項目 (過去の記録) | 既定の分類 | 理由 |
| --- | --- | --- | --- |
| P-01 | Copilot CLI の `still waiting on ide` が解消するか (`261103-vscode-remote-ssh-backlog.md:157`) | 追記 (`vscode-remote-ssh.md` の検証済みの範囲に「未検証」の行) | 利用者が出会う表示で、VS Code のクライアントが要る (U-25 と同じ環境) |
| P-02 | Windows の remote-dns の、IPv6 だけの環境 (`261105-windows-remote-dns-configure-design.md:56`) | 追記 (`remote-dns.md` の Windows の表に「未検証」の行) | 動作が分かっていない構成 |
| P-03 | Windows の remote-dns の、単一ラベルの名前 (同 `:57`) | 追記 (P-02 と同じ表) | 同上 |
| P-04 | Windows の管理者でない接続ユーザーの、パスワード認証でのログオン (`261105-windows-standard-user-validation.md:68`) | 追記 (`user-guide.md:712` の行に加える) | 検証は公開鍵認証だけ |
| P-05 | Linux の画面の中の Copilot Chat での、補助用のモデル (`261105-byok-certstore-utility-validation.md:40`) | 追記 (`coding-agents.md` の BYOK の表に「未検証」の行) | 文書は Windows だけを検証済としている |
| P-06 | code-server のターミナルでの、BYOK を使う対話モードの Copilot CLI (`261105-copilot-byok-validation.md:53`) | 追記 (P-05 と同じ表) | 同上 |
| P-07 | Windows の前面のセッションの確認での、Enter だけによる拒否 (`261118-cli-session-validation.md:88`) | [Q-011](#q-011-群-m-で実施する検証) の B に従う (B を選ばない場合は、何もしない) | B の手順で同時に確かめられる |
| P-08 | Windows の SSH の標準入力の、読み取りが止まる位置と `findstr` では止まらない理由、PowerShell 7 の動作 (`261105-windows-ssh-stdin-validation.md:73`、`:75`) | 何もしない | 原因の探究で、手順 (Windows PowerShell 5.1 を使う) と検証済みの範囲には影響しない |
| P-09 | Windows の code-server の、統合ターミナルの最初の表示が遅い原因 (`261105-windows-remaining-validation.md:61`) | 何もしない | 再現の条件の記録がなく、文書に書ける内容がない |
| P-10 | 改名の作業 (コミット `66417d1`、`75b5143`) の記録が `docs/prompts` にない | 何もしない | 過去の作業の記録は、後から作らない |
| P-11 | `AGENTS.md` の規則への、残課題一覧を持たない作業の未解決の項目の扱いの追加 | 何もしない | いまの作業は agree-before-implement スキルで進め、残課題一覧を必ず作るため |

- **判断の影響**: 「追記」は、日英の文書に「未検証」の行を加えるだけで、検証はしません。追記した項目は、Q-013 の受け皿の 5 項目に含めます。P-11 は、リポジトリの規則の変更で、ユーザーの考えで決まる項目です。BL-098 は、この表の扱いを終えた時点で閉じます。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) 表の既定の分類のとおりにする
- [ ] B: 一部を変える (変える ID と分類を補足に記入。例: `P-09 追記、P-11 規則を追加`)
- [ ] C: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。P-01〜P-06 は「未検証」の行を日英の文書に追記し、P-07 は Q-011 の B の手順で確かめ、P-08〜P-11 は何もしない (`AGENTS.md` の規則は変えない)。

**Recommendation**

推奨: A  
優先した基準: 利用者が出会う可能性のある未確認の事項は文書から見えること、原因の探究や記録の作り直しは行わないこと。  
理由: P-01〜P-06 は、利用者の構成で起こり得るのに、どの文書にもありません。「未検証」の行にすれば、文書の規約のとおり、検証済みの範囲から読めます。P-08〜P-10 は、文書の内容を変えません。

**Related**

[Q-011](#q-011-群-m-で実施する検証)、[Q-013](#q-013-bl-096-の未検証の項目の分類)、[Q-014](#q-014-bl-097-の未実装の制限の分類)

### Q-016 arm64 の CI ジョブの追加

**Status**

解決済み

**Question**

(群 N を選び、[Q-013](#q-013-bl-096-の未検証の項目の分類) の U-01 を検証にする場合) arm64 の自動テストを、CI のどの範囲に加えますか。

**Context**

- **現状**: リリースは、Linux、Windows、macOS のそれぞれについて、amd64 と arm64 のバイナリを配布しています (`Makefile:6` の `TARGETS`)。`go test` が動いているのは、amd64 の Linux と Windows、arm64 の macOS (`macos-26-arm64`) だけです。macOS の amd64 は、この Q では扱わず、この案件の残課題一覧に BL-141 として記録しました。`.github/workflows/ci.yml` の `test` ジョブの行列は `ubuntu-latest`、`windows-latest`、`macos-latest` です。`dns-lib.yml` は、名前解決のライブラリのビルドとテストに `ubuntu-24.04-arm` をすでに使っており、`main` の CI で成功しています。
- **案 A**: `test` ジョブの行列に `ubuntu-24.04-arm` を加え、`go vet ./...` と `go test ./...` を、PR と `main` への push のたびに実行します。Linux だけの手順 (検査、データ競合の検査、sudo のテスト) は、いまと同じく ubuntu-latest だけで動かします。
- **案 B**: A に加えて、`windows-11-arm` も行列に加えます。このリポジトリで `windows-11-arm` のランナーを使った実績はなく、Go のセットアップとテストが通るかは、最初の実行で確かめます。
- **案 C**: arm64 のジョブは、手動の実行 (`workflow_dispatch`) と、リリースの前だけにします。PR ごとの CI の時間は変わりません。
- **判断の影響**: A と B では、PR ごとに実行するジョブが 1 つまたは 2 つ増えます。公開のリポジトリのため、ランナーの料金はかかりません。arm64 でだけ失敗するテストが見つかった場合は、検討用 Markdown に Q を追加して扱いを確認します。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) `ubuntu-24.04-arm` を `test` ジョブの行列に加える
- [ ] B: `ubuntu-24.04-arm` と `windows-11-arm` を加える
- [ ] C: arm64 のジョブは、手動の実行とリリースの前だけにする
- [ ] D: 加えない (U-01 は維持にする)
- [ ] E: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:07 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。`test` ジョブの行列に `ubuntu-24.04-arm` を加える。`windows-11-arm` は加えない。arm64 でだけ失敗するテストが見つかった場合は、Q を追加する。

**Recommendation**

推奨: A  
優先した基準: 配布しているバイナリの種類ごとに自動テストがあること、実績のあるランナーを使うこと。  
理由: `ubuntu-24.04-arm` は、このリポジトリの CI ですでに動いています。接続先としての主な利用は Linux です。`windows-11-arm` は実績がなく、失敗した場合の切り分けに時間がかかるため、A の結果を見てから、別の課題として加えることを勧めます。

**Related**

[Q-013](#q-013-bl-096-の未検証の項目の分類)

### Q-017 既定の除外の中を検索する手段

**Status**

解決済み

**Question**

`exclude_dirs` を既定値への追加に変えた後、既定で除外されるディレクトリ (`.git`、`.hg`、`.svn`) の中を検索する手段を、どうしますか。

**Context**

- **経緯と背景**: [Q-006](#q-006-bl-047-で追加する小機能) で E (`exclude_dirs` を既定値への追加に変える) が選ばれました。いまは、`exclude_dirs` を明示すると既定値を置き換えるため、既定の除外を外す方法が 2 つあります。変更の後は、どちらも既定値が残るため、手段を決める必要があります。
- **現状の動作** (`main` の `c37f407`):
    - 除外の判定は `internal/tools/search.go:74` の 1 か所で、`d.IsDir() && path != root && slices.Contains(excludeDirs, d.Name())` です。検索の起点 (`path`) そのものは、名前が `.git` でも除外されません。除外されるのは、起点より下にある同じ名前のディレクトリです。そのため、`path: ".git"` や `path: ".git/hooks"` の検索は、いまも変更の後も、`.git` の中を検索できます。
    - `exclude_dirs` を省くと既定値を使い (`search.go:56-58` は `nil` の場合だけ既定値にします)、空の配列 `[]` を渡すと何も除外しません。この使い方は文書にあります (`docs/ja/tools.md:854` の「空配列 `[]` 指定時は除外なし」)。
    - `exclude_dirs: ["node_modules"]` のように `.git` を含まない配列を渡すと、`.git` の中も検索されます。BL-047 が問題にしたのは、この動作です。
    - `exclude_dirs` の動作を確かめる自動テストは、`internal/tools` と `internal/server` にありません (`exclude_dirs` で検索して 0 件)。変更の際に、テストを新しく加えます。
- **変更の後にできなくなること**: 案 C の場合、作業ツリーと `.git` の中を 1 回の呼び出しでまとめて検索できなくなります (起点を分けて 2 回呼べば検索できます)。
- **各案の動作** (作業ツリーの `src/` と `.git/` と `node_modules/` がある場合):

| 呼び出し | いま | 案 A | 案 B | 案 C |
| --- | --- | --- | --- | --- |
| `exclude_dirs` を省く | `.git` を除外 | 同じ | 同じ | 同じ |
| `exclude_dirs: ["node_modules"]` | `node_modules` だけを除外 (`.git` は検索される) | `.git` と `node_modules` を除外 | `.git` と `node_modules` を除外 | `.git` と `node_modules` を除外 |
| `exclude_dirs: []` | 何も除外しない | 何も除外しない (いまと同じ) | `.git` を除外 | `.git` を除外 |
| `default_excludes: false` (新しい引数) | なし | なし | 何も除外しない (`exclude_dirs` と併用できる) | なし |
| `path: ".git"` | `.git` の中を検索 | 同じ | 同じ | 同じ |

- **互換性のない変更の知らせ方**: 開発ガイド (`docs/ja/development.md:288`) は、変更履歴を GitHub Release のリリース ノートに書き、互換性のない変更はリリース ノートの先頭に明記すると定めています。この規則に従うため、知らせ方についてのユーザーの判断は不要と考えます。あわせて、ツールのスキーマの説明 (`replaces default when set` の文)、`help_get` の search のトピック (`internal/tools/help/search.md:9`)、日英の `tools.md` (854 行と引数の表) を、決まった動作に書き換えます。次のリリースのリリース ノートの先頭に書く文の案は、最終仕様に入れます。
- **判断の影響**: A は、互換性のない範囲が「`.git` を含まない空でない配列を渡して、`.git` の中も検索していた呼び出し」だけになります。B と C は、それに加えて、`[]` で何も除外しない検索をしていた呼び出しの結果が、エラーなしに減ります。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) 空の配列 `exclude_dirs: []` は、いまと同じ「何も除外しない」のままにする。空でない配列だけを既定値への追加にする。起点そのものを除外しない動作は維持し、文書に書く
- [ ] B: 既定の除外を外す新しい引数 `default_excludes` (boolean、既定は `true`) を追加する。`exclude_dirs: []` は既定値だけを除外する
- [ ] C: 新しい手段は設けない。起点を除外されるディレクトリの中にして検索する方法 (`path: ".git"`) だけを文書に書き、まとめて検索できないことを制限に書く
- [ ] D: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:15 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する。空の配列 `exclude_dirs: []` は「何も除外しない」のままにし、空でない配列だけを既定値 (`.git`、`.hg`、`.svn`) への追加にする。検索の起点そのものを除外しない動作は維持し、文書に書く。新しい引数は追加しない。互換性のない範囲は、`.git` などを含まない空でない配列を渡して、既定で除外されるディレクトリの中も検索していた呼び出しだけになる。

**Recommendation**

推奨: A  
優先した基準: 1. 互換性のない範囲を、BL-047 が直したい動作だけに絞ること、2. 文書にある使い方 (`[]` で除外なし) を壊さないこと、3. 引数を増やさないこと。  
理由: BL-047 が問題にしたのは、空でない配列を渡したときに `.git` が検索されることで、A はその場合だけを変えます。`[]` の意味は文書に書かれており、`bridge` も `fs_manifest` で使っています ([Q-018](#q-018-fs_manifest-の-exclude_dirs-の扱い))。A の欠点は、空の配列と空でない配列で規則が切り替わることで、スキーマの説明とヘルプに明記して補います。B は規則が単純ですが、引数が 1 つ増え、`[]` を使う既存の呼び出しの結果が黙って変わります。C は、まとめて検索する手段がなくなります。

**Related**

[Q-006](#q-006-bl-047-で追加する小機能)、[Q-018](#q-018-fs_manifest-の-exclude_dirs-の扱い)

### Q-018 fs_manifest の exclude_dirs の扱い

**Status**

解決済み

**Question**

`exclude_dirs` を既定値への追加に変える対象に、`fs_manifest` を含めますか。

**Context**

- **経緯と背景**: [Q-006](#q-006-bl-047-で追加する小機能) の E の説明は、`search_grep` と `search_find` を対象に書いていました。確認したところ、`fs_manifest` も、同じ名前と同じ説明の引数 `exclude_dirs` を持ち (`internal/tools/search.go:621`)、同じ走査の処理 `walkFiles` を使っています (`search.go:638`)。対象に含めるかを決める必要があります。
- **`bridge` との関係**: `transfer_pull` は、接続先のツリーの一覧を得るために、`fs_manifest` を `exclude_dirs: []` で呼びます (`internal/bridge/transfer.go:709`)。何も除外せずに一覧を得てから、`transfer_pull` の引数 `exclude` (既定値なし) を `bridge` の側で適用します (`transfer.go:524`)。`fs_manifest` で `[]` が「既定値だけを除外する」に変わると、`transfer_pull` は `.git` などを黙って取得しなくなります。`bridge` を同時に直しても、手元と接続先の `backscratcher` の版が異なる組み合わせでは、同じことが起きます。
- **[Q-017](#q-017-既定の除外の中を検索する手段) との関係**: Q-017 で A (`[]` は何も除外しないまま) を選ぶ場合、`fs_manifest` を対象に含めても、`bridge` の呼び出しの動作は変わりません。Q-017 で B または C を選ぶ場合、`fs_manifest` を対象に含めると、上の問題が起きます。
- **各案**:
    - 案 A: 3 つのツール (`search_grep`、`search_find`、`fs_manifest`) を同じ規則にします。同じ名前の引数が、どのツールでも同じ意味になります。
    - 案 B: `search_grep` と `search_find` だけを変えます。`fs_manifest` の `exclude_dirs` は、いまと同じ「指定すると既定値を置き換える」のままです。同じ名前の引数の意味が、ツールによって異なります。
- **判断の影響**: A では、`fs_manifest` を直接呼ぶエージェントにも、`exclude_dirs: ["node_modules"]` で `.git` が除外される利点が及びます。`transfer_pull` で `.git` を含めて取得できることを確かめるテストを、どちらの案でも加えます。

**Answer**

選択方式: 単一選択

- [x] A: (推奨。Q-017 で A を選ぶ場合) 3 つのツールを同じ規則にする
- [ ] B: `search_grep` と `search_find` だけを変え、`fs_manifest` は変えない
- [ ] C: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 08:15 JST (検討用 Markdown の保存の時刻)

**Assessment**

A が選択され、補足はない。推奨案と一致する (Q-017 が A のため)。`search_grep`、`search_find`、`fs_manifest` の 3 つのツールを同じ規則にする。`[]` の意味が変わらないため、`bridge` の `transfer_pull` の呼び出しは変えない。`transfer_pull` で `.git` を含めて取得できることを確かめるテストを加える。

**Recommendation**

推奨: Q-017 で A を選ぶ場合は A、Q-017 で B または C を選ぶ場合は B  
優先した基準: 1. `transfer_pull` の結果を変えないこと (版の異なる組み合わせを含む)、2. 同じ名前の引数の意味をツールの間でそろえること。  
理由: Q-017 の A では `[]` の意味が変わらないため、`fs_manifest` を含めても `bridge` に影響がなく、引数の意味をそろえられます。Q-017 の B または C では、`fs_manifest` を含めると転送の結果が黙って変わるため、引数の意味がそろわない欠点を受け入れて、`fs_manifest` を対象から外すことを勧めます。

**Related**

[Q-006](#q-006-bl-047-で追加する小機能)、[Q-017](#q-017-既定の除外の中を検索する手段)

### Q-019 BL-142 (接続の制限時間の後にセッションが終わる不具合) の扱い

**Status**

解決済み

**Question**

実施中に見つかった不具合 BL-142 を、この案件で直しますか。

**Context**

- **経緯と背景**: BL-099 の Windows のコンソールでの確認 (最終仕様 4.2) の手順 4 で、拒否の直後にセッションが終わりました。back-win の計測で、確認の入力とは関係がなく、`session start` の接続の制限時間 (`--connect-timeout`、既定 `60s`) のタイマーが `ready` の後も止まらないことが原因と分かりました (`internal/session/start.go:110-113`)。WSL2 でも `--connect-timeout 3s` で再現しました。前面と `--detach` のどちらのセッションも、起動から 1 分で終わります。
- **混入とリリース**: `4e5ed54` (BL-027 の対策) で入り、最新のリリース `v20261207.0.0` に含まれます。
- **BL-099 の結果**: Windows PowerShell 5.1 では、`ready` から 60 秒以内の実行で、手順 3〜5 (先行入力、Enter だけでの拒否、通常の承認) がすべて期待どおりでした。PowerShell 7.7.0 は `--connect-timeout 0` で確認中です。BL-099 自体は製品の不具合ではありません。
- **修正の規模**: `ready` にした時点でタイマーを止める数行の変更と、回帰テスト 1 つです。外から見える仕様は変わりません (文書の `--connect-timeout` の説明は「接続中の制限時間」のままで正しい)。
- **各案**:
    - 案 A: この案件で直します。PR-01〜PR-05 の後、ほかの PR より先に `fix/bl-142-connect-timeout` でマージし、修正版のリリースを作ります (タグとリリースの作成はマージの後に claude code が行います)。
    - 案 B: この案件で直しますが、リリースは作りません (次のリリースに含めます)。
    - 案 C: この案件では直さず、残課題として残します。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) この案件で優先して直し、修正版のリリースを作る
- [ ] B: この案件で直すが、リリースは作らない
- [ ] C: 直さずに残課題として残す
- [ ] O: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 (検討用 Markdown の保存の時刻)。チャットで「利用に影響する不具合なので直すべき」

**Assessment**

A が選択された。推奨案と一致する。BL-142 をこの案件で優先して直し (`fix/bl-142-connect-timeout`、grok)、マージの後に修正版のリリースを作る。

**Recommendation**

推奨: A  
優先した基準: 1. 利用者への影響 (起動から 1 分ですべてのセッションが終わる)、2. 修正の小ささ。  
理由: 最新のリリースで `session start` が実用にならず、`backscratcher-cli` スキルの利用者にも及びます。修正は小さく、仕様を変えないため、優先して直してリリースするのが妥当です。

**Related**

[Q-011](#q-011-群-m-で実施する検証)

### Q-020 BL-148 (開発ガイドのヘルプの項目名のテスト) の扱い

**Status**

解決済み

**Question**

第 3 ゲートの前の確認で新しく記録した BL-148 を、この案件で直しますか。

**Context**

- **経緯と背景**: 作業 WBS の 4.18 (知見の反映の確認) で、`docs/ja/development.md` の「ツールの追加」に、ヘルプのトピックの項目名がスキーマと一致することを確かめるテスト (`TestHelpLimitFieldsAreSchemaFields`、PR #172) の記載がないことが分かりました。
- **ユーザーの指示**: 「今回新しく記録したもので、追加の簡単な Q で済むものは対策してしまいましょう」。
- **各案**:
    - 案 A: 日英の開発ガイドの「ツールの追加」に 1 文を加える、文書だけの PR を作ります (agy。claude code がレビュー)。
    - 案 B: 残課題として残します。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) この案件で直す (文書だけの PR)
- [ ] B: 残課題として残す
- [ ] O: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 (検討用 Markdown の保存の時刻)

**Assessment**

A が選択された。推奨案と一致する。BL-148 を文書だけの PR で直す (agy)。

**Recommendation**

推奨: A  
優先した基準: 1. 作業の小ささ、2. 開発ガイドの正確さ。  
理由: 1 文の追加で、仕様や動作は変わりません。

**Related**

[Q-020 から Q-025 は、第 3 ゲートの前に追加した質問](#q-025-追加分の設計の承認の扱い)

### Q-021 BL-149 (OpenSSH 8.4 での偽装した問い合わせ) の扱い

**Status**

解決済み

**Question**

OpenSSH 8.4 で、偽装した問い合わせに保存したパスワードを渡さないことを、この案件で確かめますか。

**Context**

- **経緯と背景**: BL-101 (PR #178) の確認では、偽装した問い合わせを送る試験用のサーバーを Debian 11 のコンテナーに用意しませんでした。`docs/ja/ssh-password.md` の検証済みの範囲の OpenSSH 8.4 の行に「8.4 では未確認」と書いています。OpenSSH 8.0p1 と 9.9p1 では確かめています。
- **方法**: キーボード インタラクティブ認証で `alice@hop1's password:` と `(alice@hop1) Password:` を送る試験用の SSH サーバー (Go の小さなプログラム。リポジトリには入れない) を作り、Debian 11 のコンテナーの `ssh` (OpenSSH 8.4p1) から `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` と `PreferredAuthentications publickey,password` で接続し、サーバーが受け取った応答に保存したパスワードが含まれないことを確かめます。試験用のサーバーは grok が作り、実行と判定は claude code が行います。
- **各案**:
    - 案 A: 確かめて、結果で文書の行を書き換えます (合格なら「8.4 では未確認」を消し、8.0p1 の行と同じ記述にします)。
    - 案 B: 確かめず、残課題として残します。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) この案件で確かめ、文書の行を書き換える
- [ ] B: 残課題として残す
- [ ] O: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 (検討用 Markdown の保存の時刻)

**Assessment**

A が選択された。推奨案と一致する。試験用のサーバー (grok が作成、リポジトリには入れない) を Debian 11 のコンテナーで動かし、claude code が確かめて文書の行を書き換える。

**Recommendation**

推奨: A  
優先した基準: 1. 検証済みの範囲の明確さ、2. 作業の小ささ (コンテナーと WSL だけで完結)。  
理由: 手元の環境だけで完結し、利用者の操作は要りません。

**Related**

[Q-020](#q-020-bl-148-開発ガイドのヘルプの項目名のテスト-の扱い)

### Q-022 BL-141 (macOS の amd64 の自動テスト) の扱い

**Status**

解決済み

**Question**

配布している `darwin-amd64` のバイナリに対して、CI の自動テストを加えますか。

**Context**

- **経緯と背景**: CI の `test` ジョブの macOS は arm64 (`macos-latest` = `macos-26-arm64`) だけです。GitHub Actions には Intel の macOS のランナー (`macos-26-intel`、`macos-15-intel`) があり、公開リポジトリでは追加の料金はかかりません。
- **費用と時間**: `test` ジョブが 1 つ増えます。macOS のランナーは起動が遅く、PR の CI の完了が数分遅くなる場合があります。
- **Windows の arm64**: Q-016 で加えないと決めたため、この質問の対象にしません。
- **各案**:
    - 案 A: `test` ジョブの行列に `macos-26-intel` を加えます。開発ガイドの CI の節と、関係する文書の検証済みの範囲に反映します。
    - 案 B: 同じく `macos-15-intel` を加えます (一つ前の版の macOS)。
    - 案 C: CI は変えず、検証済みの範囲に「macOS の amd64: 未検証」を明記します。
    - 案 D: 残課題として残します。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) `macos-26-intel` を CI に加える
- [ ] B: `macos-15-intel` を CI に加える
- [ ] C: CI は変えず、未検証と明記する
- [ ] D: 残課題として残す
- [ ] O: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 (検討用 Markdown の保存の時刻)

**Assessment**

A が選択された。推奨案と一致する。`test` ジョブの行列に `macos-26-intel` を加える (grok)。

**Recommendation**

推奨: A  
優先した基準: 1. 配布物と自動テストの対応、2. 作業の小ささ。  
理由: 行列に 1 行を加えるだけで、配布する 5 種類のバイナリのうち、残る macOS の amd64 に自動テストがつきます。`macos-latest` と同じ版の macOS にそろえます。ランナーで失敗するテストが出た場合は、止めて確認します。

**Related**

[Q-016](#q-016-arm64-の-ci-ジョブの追加)

### Q-023 BL-146 のうち U-10 (Docker Engine での接続) の扱い

**Status**

解決済み

**Question**

コンテナー内での利用 (`container.md`) の「Docker (Docker Engine)」の行を、CI で確かめますか。

**Context**

- **経緯と背景**: Podman の Docker 互換コマンドでの配置と接続は確かめていますが、Docker Engine は「未検証」です。CI の `ubuntu-latest` には Docker Engine が入っています。BL-146 のほかの項目 (Kubernetes、認証付きのプロキシ、各エージェントのサインイン) は、簡単な Q では済まないため、この質問の対象にしません。
- **方法**: CI の `skills` ジョブに手順を加え、Docker Engine で Linux のコンテナーを起動し、`docker cp` で `backscratcher` を配置して、`backscratcher bridge -- docker exec -i <コンテナー> ...` 経由で `exec_run` と `fs_read` を呼び、結果を確かめます (`container.md` の手順のとおり)。実装は grok。
- **各案**:
    - 案 A: CI に加え、`container.md` の行を「検証済」(CI の `ubuntu-latest` の Docker Engine の版) にします。
    - 案 B: claude code が手元で 1 回だけ確かめます (この WSL に Docker Engine を入れる必要があります)。CI には加えません。
    - 案 C: 残課題として残します。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) CI で確かめ、文書の行を書き換える
- [ ] B: 手元で 1 回だけ確かめる
- [ ] C: 残課題として残す
- [ ] O: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 (検討用 Markdown の保存の時刻)

**Assessment**

A が選択された。推奨案と一致する。CI の `ubuntu-latest` の Docker Engine で、`container.md` の手順を確かめる (grok)。

**Recommendation**

推奨: A  
優先した基準: 1. 継続的な確認 (Docker の版の更新に気付ける)、2. 環境を変えないこと。  
理由: CI に Docker Engine があり、手元の環境を変えずに、版の更新後も確認が続きます。

**Related**

[Q-013](#q-013-bl-096-の未検証の項目の分類)

### Q-024 BL-145 のうち U-12、U-13 (back-win での確認) の扱い

**Status**

解決済み

**Question**

back-win だけで実施できる 2 つの未検証の項目を、この案件で確かめますか。

**Context**

- **経緯と背景**: Q-013 では、U-12 と U-13 を、back-win の作業が要るため既定で「維持」にしました。BL-145 のほかの項目 (Windows Server の実機、ドメイン、IPv6 だけの環境、`test-bed`) は、簡単な Q では済まないため、この質問の対象にしません。
    - U-12: Windows の接続先での、PowerShell 7 と `curl.exe` 以外の HTTP クライアントの、クライアント経由のプロキシ (`client-proxy.md`)。接続先は同じ機械の `backscratcher.exe` にします。
    - U-13: Windows の手元から、ssh 経由の接続先 (WSL の sshd のコンテナー) での `session` と `call` (`cli-without-mcp.md`)。
- **利用者の操作**: どちらも back-win のエージェントだけで実施でき、利用者の手作業は要らない見込みです。要る場合は、その時点で確認します。
- **各案**:
    - 案 A: U-12 と U-13 の両方を back-win に依頼し、結果で文書の行を書き換えます。
    - 案 B: U-13 だけを依頼します。
    - 案 C: 残課題として残します。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) U-12 と U-13 の両方を back-win で確かめる
- [ ] B: U-13 だけ確かめる
- [ ] C: 残課題として残す
- [ ] O: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 (検討用 Markdown の保存の時刻)

**Assessment**

A が選択された。推奨案と一致する。U-12 と U-13 を back-win に依頼する。

**Recommendation**

推奨: A  
優先した基準: 1. 検証済みの範囲の明確さ、2. 利用者の手間がないこと。  
理由: どちらも back-win だけで完結し、手順は既存の文書のとおりです。

**Related**

[Q-013](#q-013-bl-096-の未検証の項目の分類)

### Q-025 追加分の設計の承認の扱い

**Status**

解決済み

**Question**

Q-020〜Q-024 で選んだ対策について、設計の承認 (第 2 ゲート) をどう扱いますか。

**Context**

- **経緯と背景**: Q-020〜Q-024 は、第 3 ゲートの前に、ユーザーの指示「今回新しく記録したもので、追加の簡単な Q で済むものは対策してしまいましょう」で追加しました。各案の Context に、変更の内容と方法を書いています。
- **各案**:
    - 案 A: この回答をもって、選んだ案の Context に書いた内容を設計として承認したものとします。claude code は、最終仕様に第 9 章 (追加分) を追記してから着手し、終わったら第 3 ゲートの承認を依頼します。
    - 案 B: 最終仕様に第 9 章を追記した時点で、あらためて第 2 ゲートの承認を依頼します。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) この回答で設計の承認とする
- [ ] B: 第 9 章の追記の後に、あらためて承認を依頼する
- [ ] O: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-08 (検討用 Markdown の保存の時刻)。チャットで「記載した。macOS の実機は用意できないので、対象外としてクローズしてよい。」

**Assessment**

A が選択された。推奨案と一致する。この回答で、Q-020〜Q-024 の Context の内容を設計として承認したものとする。最終仕様に第 9 章を追記して着手する。あわせてチャットで「macOS の実機は用意できないので、対象外としてクローズしてよい」との指示があり、BL-143 は対象外としてクローズする (文書の「未検証」の行は残す)。

**Recommendation**

推奨: A  
優先した基準: 1. 作業の速さ、2. 確認の手間。  
理由: どれも小さく、変更の内容は Context に書いた範囲で確定しています。

**Related**

[Q-020](#q-020-bl-148-開発ガイドのヘルプの項目名のテスト-の扱い)
