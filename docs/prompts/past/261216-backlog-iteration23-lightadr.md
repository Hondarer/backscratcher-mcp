<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-16 12:20:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration23-overview.md`、`261216-backlog-iteration23-discussion.md`
下流文書: `261216-backlog-iteration23-design.md`、`261216-backlog-iteration23-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の決定事項の記録として扱います。
-->

# 261216 残課題対策 23 簡易 ADR

ファイル名: `261216-backlog-iteration23-lightadr.md`

## 決定事項一覧

| ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の起点と対策元残課題一覧) | 案件の起点と対策元残課題一覧 | 2026-12-16 | ユーザー指示 (対話) |
| [LADR-002](#ladr-002-本案件の対象範囲とフェーズ) | 本案件の対象範囲とフェーズ | 2026-12-16 | [Q-001](261216-backlog-iteration23-discussion.md#q-001-本案件の対象範囲) |
| [LADR-003](#ladr-003-推進体制と委譲順序および事前承認) | 推進体制と委譲順序および事前承認 | 2026-12-16 | [Q-002](261216-backlog-iteration23-discussion.md#q-002-推進体制と委譲方針) |
| [LADR-004](#ladr-004-検証範囲とリリース方針) | 検証範囲とリリース方針 | 2026-12-16 | [Q-003](261216-backlog-iteration23-discussion.md#q-003-検証範囲とリリース方針) |
| [LADR-005](#ladr-005-bl-016-remote-dns-が効かない-linux-の環境への対策) | BL-016 remote-dns が効かない Linux の環境への対策 | 2026-12-16 | [Q-004](261216-backlog-iteration23-discussion.md#q-004-bl-016-remote-dns-が効かない-linux-の環境への対策) |
| [LADR-006](#ladr-006-bl-059-テストのカバレッジの計測) | BL-059 テストのカバレッジの計測 | 2026-12-16 | [Q-005](261216-backlog-iteration23-discussion.md#q-005-bl-059-テストのカバレッジの計測) |
| [LADR-007](#ladr-007-bl-060-python-のスクリプトの静的検査) | BL-060 Python のスクリプトの静的検査 | 2026-12-16 | [Q-006](261216-backlog-iteration23-discussion.md#q-006-bl-060-python-のスクリプトの静的検査) |
| [LADR-008](#ladr-008-bl-061-上流のツールの版の固定と更新の方法) | BL-061 上流のツールの版の固定と更新の方法 | 2026-12-16 | [Q-007](261216-backlog-iteration23-discussion.md#q-007-bl-061-上流のツールの版の固定と更新の方法) |

## LADR-001 案件の起点と対策元残課題一覧

決定者: Tetsuo Honda  
最終更新日: 2026-12-16

### 背景と課題

先行案件 `261216-backlog-iteration22` の実装と並行して、その次の案件を計画する必要がありました。

### 得られた事実

- 対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) では、優先度「中」1 件と「低」15 件が未着手です。
- 先行案件 `261216-backlog-iteration22` は、第 2 ゲートの承認を受けて実装中です。

### 決定

- 本案件 `261216-backlog-iteration23` は、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の未着手課題を対策する継続案件として開始します。
- 対象範囲は [Q-001](261216-backlog-iteration23-discussion.md#q-001-本案件の対象範囲) で決めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-16 11:34 | ユーザー指示 (対話) | 次案件の並行の計画 | 「iteration23の計画を並行着手して」 | 新規に決定 |

## LADR-002 本案件の対象範囲とフェーズ

決定者: Tetsuo Honda  
最終更新日: 2026-12-16

### 背景と課題

未着手課題 (優先度「中」1 件、「低」15 件) のうち、本案件で対処する範囲を決める必要がありました。

### 得られた事実

- `BL-016` (remote-dns の適用外の環境) は `internal/remotedns/` と remote-dns の文書に、CI の改善の 4 課題 (`BL-058`〜`BL-061`) は `.github/workflows/`、`Makefile`、`internal/term/`、開発の文書にかかり、変更が重なりません。
- 先行案件 `261216-backlog-iteration22` の実装は `main` にマージ済みです (PR #325、#326)。

### 決定

- 本案件の対象は、フェーズ 1 の `BL-016` と、フェーズ 2 の `BL-058`、`BL-059`、`BL-060`、`BL-061` の 5 課題です。
- 2 つのフェーズを別々の worktree で並行して委譲し、各フェーズの実装は別の PR として CI 全 14 ジョブの通過を確認してから `main` へマージします。第 3 ゲートとリリースは、両フェーズの完了後に 1 回行います。
- 各課題の具体的な振る舞いは、版 2 の確認項目 (Q-004〜Q-007) で決めます。`BL-058` (`internal/term` の Windows の単体テスト) は既存の CI の `test (windows-latest)` で動くテストを加える変更で、確認項目を作らずに最終仕様で定めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-16 12:09 | [Q-001](261216-backlog-iteration23-discussion.md#q-001-本案件の対象範囲) (Tetsuo Honda) | A (remote-dns の適用外の環境) と B (CI の改善) | なし (ファイルへの記入) | 新規に決定 |

## LADR-003 推進体制と委譲順序および事前承認

決定者: Tetsuo Honda  
最終更新日: 2026-12-16

### 背景と課題

本案件の推進体制、作業の委譲順序、安全性オプションと git 操作の事前承認範囲を決める必要がありました。

### 得られた事実

- 先行案件 `261216-backlog-iteration22` の体制 ([LADR-003](261216-backlog-iteration22-lightadr.md#ladr-003-推進体制と委譲順序および事前承認)) で、2 フェーズの並行の委譲を行い、実装をマージしています。

### 決定

- 本セッション (Claude Code) が推進・管理・レビュー・git 操作を担います。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲します。`grok` は使いません。
- `kiro-cli` と `claude` には上限を設けず、リミットに達した場合は次の委譲先へ移り、すべて尽きたら報告して停止します。
- Fable による調査が必要な作業は `claude` (`claude --model fable`) を選びます。
- 委譲先の安全性オプション解除と、git 操作 (ブランチ作成、コミット、push、PR 作成、確認後の `main` マージ) を事前承認とします。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-16 12:09 | [Q-002](261216-backlog-iteration23-discussion.md#q-002-推進体制と委譲方針) (Tetsuo Honda) | A: 前案件と同じ | なし (ファイルへの記入) | 新規に決定 |

## LADR-004 検証範囲とリリース方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-16

### 背景と課題

本案件の受入条件 (検証範囲) とリリース方針を決める必要がありました。remote-dns の動作は、接続先の libc と動かすプログラムの作りで変わります。

### 得られた事実

- 先行案件までは、単体テスト、ローカルの `make check`、CI 全 14 ジョブ、日英ドキュメントと埋め込みヘルプの一致を受入条件としました。

### 決定

- 受入条件は、追加・変更した仕様に対応する単体テストの通過、ローカルの `make check` の通過、PR 上の CI 全 14 ジョブの通過、日英ドキュメントと埋め込みヘルプが最終仕様と一致し `AGENTS.md` の文書規約に適合することです。
- CI で確認できない環境の項目 (setuid のプログラム、CI にない Linux の配布物など) は、ドキュメントの検証済みの範囲に「未検証」と記載します。
- 外部のモジュールを加える場合は、`govulncheck` の通過とライセンスの確認を受入条件に含めます。
- 案件完了後に GitHub Release を発行します (最終実行は第 3 ゲートで判断)。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-16 12:09 | [Q-003](261216-backlog-iteration23-discussion.md#q-003-検証範囲とリリース方針) (Tetsuo Honda) | A: 前案件と同じ、CI で確認できない項目は未検証と記載、完了後にリリース | なし (ファイルへの記入) | 新規に決定 |

## LADR-005 BL-016 remote-dns が効かない Linux の環境への対策

決定者: Tetsuo Honda  
最終更新日: 2026-12-16

### 背景と課題

Linux の接続先で、remote-dns の `LD_PRELOAD` のアダプターが効かない環境 (musl、静的リンク、Go の純粋なリゾルバー、Node.js の `dns.resolve*`、setuid) への対策の範囲を決める必要がありました。

### 得られた事実

- アダプターを作れない接続先では、`--remote-dns` を付けた接続先が起動時に止まります。起動できても、`getaddrinfo` を通らないプログラムは黙って接続先の DNS で名前を引きます。
- 手元へ中継する DNS サーバー (`--remote-dns-listen`) と OS の設定の自動化 (`--remote-dns-configure`) は、Windows の接続先で使われています。

### 決定

- Linux の接続先は、アダプターを用意できない場合に止まらず、アダプターなしで起動し、理由を `sys_get_info` と `dns_status` に出します。`--remote-dns-listen` がなければ remote-dns は働かないため、その旨を示します。今のまま止める指定 (`--remote-dns-require`) を加えます。
- アダプターが働く場合、`exec_run`・`job_start` の環境に `GODEBUG=netdns=cgo` を加え、cgo を使う Go のプログラムを `getaddrinfo` へ向けます。利用者が `GODEBUG` に `netdns` を指定している場合は上書きしません。
- Linux でも `--remote-dns-listen` の DNS サーバーを、アダプターの有無によらず使えるようにします。
- 接続先が root で動く場合、`--remote-dns-configure` で `/etc/resolv.conf` を DNS サーバーへ向け、切断時に元へ戻します。root でない場合はエラーにします。強制終了で残った変更は、Windows と同じく、次の起動と `backscratcher remote-dns cleanup` で戻します。
- musl 向けのアダプターは作りません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-16 12:16 | [Q-004](261216-backlog-iteration23-discussion.md#q-004-bl-016-remote-dns-が効かない-linux-の環境への対策) (Tetsuo Honda) | B (推奨): A に加えて、Linux で DNS サーバーを単独で使えるようにする | なし (ファイルへの記入) | 新規に決定 |

## LADR-006 BL-059 テストのカバレッジの計測

決定者: Tetsuo Honda  
最終更新日: 2026-12-16

### 背景と課題

テストのカバレッジを計測して示す形を決める必要がありました。

### 得られた事実

- `Makefile` と CI に、カバレッジの計測はありません。

### 決定

- `make cover` を加え、CI の `test (ubuntu-latest)` で計測して、パッケージごとの率と全体の率をジョブの要約に出します。率の下限は設けず、外部のサービスへは送りません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-16 12:16 | [Q-005](261216-backlog-iteration23-discussion.md#q-005-bl-059-テストのカバレッジの計測) (Tetsuo Honda) | A (推奨): `make cover` と CI のジョブの要約への出力 (下限なし) | なし (ファイルへの記入) | 新規に決定 |

## LADR-007 BL-060 Python のスクリプトの静的検査

決定者: Tetsuo Honda  
最終更新日: 2026-12-16

### 背景と課題

同梱するスキルの Python のスクリプトを検査する道具を決める必要がありました。

### 得られた事実

- Python のファイルは `backscratcher-code-server` のスキルの 2 つで、検査がありません。

### 決定

- `python3 -m py_compile` と、版を固定した `ruff check` (既定の規則) を、CI の `skills` ジョブと `make check-python` (`make check` に含める) に加えます。手元に `ruff` がなければ飛ばし、CI では必須にします。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-16 12:16 | [Q-006](261216-backlog-iteration23-discussion.md#q-006-bl-060-python-のスクリプトの静的検査) (Tetsuo Honda) | A (推奨): `py_compile` と版を固定した `ruff check` | なし (ファイルへの記入) | 新規に決定 |

## LADR-008 BL-061 上流のツールの版の固定と更新の方法

決定者: Tetsuo Honda  
最終更新日: 2026-12-16

### 背景と課題

CI で使う上流のツールの版の固定と更新の方法を決める必要がありました。

### 得られた事実

- `govulncheck` は `@latest`、`PSScriptAnalyzer` は版の指定なしで入れています。Go のモジュールと GitHub Actions は Dependabot が週に 1 回更新しています。

### 決定

- `govulncheck` を `go.mod` の `tool` の指定にし、`go tool govulncheck` で実行して、Dependabot の `gomod` の更新に含めます。配布するバイナリには含まれません。
- `PSScriptAnalyzer` (`Install-Module -RequiredVersion`) と `ruff` (`pip install ruff==X.Y.Z`) はワークフローで版を指定し、更新の手順を `docs/ja/development.md`・`docs/en/development.md` に書きます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-16 12:16 | [Q-007](261216-backlog-iteration23-discussion.md#q-007-bl-061-上流のツールの版の固定と更新の方法) (Tetsuo Honda) | A (推奨): `govulncheck` は `go.mod` の `tool`、`PSScriptAnalyzer` と `ruff` はワークフローで版を指定 | なし (ファイルへの記入) | 新規に決定 |
