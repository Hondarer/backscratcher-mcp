<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-23 22:48:39 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261223-symmetry-followup-overview.md`、`261223-symmetry-followup-design.md`、`261223-symmetry-followup-discussion.md`、`261223-symmetry-followup-lightadr.md` (削除あり)
下流文書: `261223-symmetry-leftovers-overview.md`、`261223-symmetry-leftovers-discussion.md`、`261223-symmetry-leftovers-lightadr.md`、`261223-symmetry-leftovers-design.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。「整理状態」が「随時追記中」なら第 3 ゲート前に整理します。残課題を対策する場合は新規案件として開始し、このファイルは削除せず継続作業の進行に合わせて随時更新します。
-->

# 261223 アドバイザリ対策 残課題一覧

## 案件の識別

案件名: アドバイザリ対策  
作成日: 2026-12-23  
整理状態: 整理済み

`BL-001`〜`BL-003` と `BL-008` は、この案件で解決したため一覧にありません。

## 残課題一覧

Table: 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| [BL-004](#bl-004-時間切れのジョブの-signal-の説明) | 時間切れのジョブの signal の説明 | 作業中摘出 | 中 / 低 | 対応済み |
| [BL-005](#bl-005-net_check-での接続のリセットの扱い) | net_check での接続のリセットの扱い | 作業中摘出 | 中 / 中 | 対応済み |
| [BL-006](#bl-006-問い合わせの上限の記録についてのコメント) | 問い合わせの上限の記録についてのコメント | 作業中摘出 | 低 / 低 | 対応済み |
| [BL-007](#bl-007-code-server-スキルの古いアーカイブの説明) | code-server スキルの古いアーカイブの説明 | 作業中摘出 | 低 / 低 | 対応済み |

## BL-004 時間切れのジョブの signal の説明

- **現状の事象**: `internal/tools/help/jobs.md` の 69 行と、`internal/tools/exec.go` の 73 行 (ツールの説明) は、`timeout_sec` で止まったジョブには `signal` がないと書いています。実際は、時間切れの前に `job_stop` が送ったシグナルは残ります (`internal/jobs/jobs.go` の `recordSignal`)。
- **本来あるべき姿**: ヘルプとツールの説明が、`docs/ja/tools.md` の説明とコードに一致する状態です。
- **摘出契機**: `BL-001` で文書とコードを照合したときに見つかりました。
- **今回の見送り理由**: 実行ファイルの出力の文は変えないことを、最終仕様で決めているためです。
- **継続作業での経緯と対処**: [261223-symmetry-leftovers-overview.md](261223-symmetry-leftovers-overview.md) で対処しました (PR #376)。方針は [261223-symmetry-leftovers-design.md](261223-symmetry-leftovers-design.md) にあります。`internal/tools/help/commands.md` の 37 行も同じ誤りのため、対象に加えます。
- **放置した場合のリスク**: `job_status` などの結果に `timed_out` と `signal` の両方があるときに、エージェントが結果を誤って解釈する可能性があります。ジョブの動作には影響しません。
- **推奨される対応策**: 2 か所の文に、時間切れの前に送ったシグナルは残ることを加えます。

## BL-005 net_check での接続のリセットの扱い

- **現状の事象**: `net_check` は、TLS 1.3 でサーバーがクライアント証明書を求めた場合に、証明書の判定を短い時間だけ待ちます。待つ間に接続がリセットされると、`internal/tools/net_tls.go` の `waitClientCertVerdict` がエラーを返さないため、成功と報告します。コードを読んで見つけたもので、実際の接続では再現していません。
- **本来あるべき姿**: 証明書を拒否された可能性があることを、結果から判断できる状態です。
- **摘出契機**: `BL-001` で文書とコードを照合したときに見つかりました。
- **今回の見送り理由**: ツールの動作の変更で、この案件の範囲に含まれないためです。
- **継続作業での経緯と対処**: [261223-symmetry-leftovers-overview.md](261223-symmetry-leftovers-overview.md) で対処しました (PR #376)。方針は [261223-symmetry-leftovers-design.md](261223-symmetry-leftovers-design.md) にあります。テストで再現しました。`net_check` と、`send` を指定した `net_exchange` の両方で、証明書を拒否された可能性を示すエラーを返します。
- **放置した場合のリスク**: 拒否のアラートを送らずに接続をリセットするサーバーでは、証明書が拒否されても、`net_check` の結果からは分かりません。
- **推奨される対応策**: 待つ間のリセットを、`net_exchange` と同じように証明書の拒否の可能性として報告するかどうかを決めます。先に、リセットするサーバーを使うテストで再現させます。

## BL-006 問い合わせの上限の記録についてのコメント

- **現状の事象**: `internal/remotedns/resolver.go` の `register` のコメントは、ストリームの上限で拒否した問い合わせを、どちらの側の拒否でも `bridge` が記録すると書いています。実際は、接続先が上限で拒否した場合は `bridge` に通知しないため、`bridge` は記録しません (接続先の操作ログの `remote_dns_limit` には残ります)。
- **本来あるべき姿**: コメントが動作と一致する状態です。
- **摘出契機**: `BL-001` で文書とコードを照合したときに見つかりました。
- **今回の見送り理由**: 最終仕様の範囲に含まれないコードの変更のためです。
- **継続作業での経緯と対処**: [261223-symmetry-leftovers-overview.md](261223-symmetry-leftovers-overview.md) で対処しました (PR #376)。方針は [261223-symmetry-leftovers-design.md](261223-symmetry-leftovers-design.md) にあります。コードを再確認し、記載のとおりでした。
- **放置した場合のリスク**: コードを変更する人が、記録の範囲を誤解する可能性があります。動作には影響しません。
- **推奨される対応策**: コメントを `bridge` 側の拒否だけに直します。

## BL-007 code-server スキルの古いアーカイブの説明

- **現状の事象**: `.agents/skills/backscratcher-code-server/SKILL.md` の 172 行は、版を上げた後の接続先に、古い版の配布アーカイブが必ず残るように読めます。実際に残るのは、その版の `install` が成功していない場合だけです (`install.sh` は、成功するとアーカイブを削除します)。
- **本来あるべき姿**: `docs/ja/code-server.md` の「版の更新」の説明と一致する状態です。
- **摘出契機**: `BL-001` で文書とコードを照合したときに見つかりました。
- **今回の見送り理由**: 最終仕様で直す `SKILL.md` は `backscratcher-cli` だけのためです。
- **継続作業での経緯と対処**: [261223-symmetry-leftovers-overview.md](261223-symmetry-leftovers-overview.md) で対処しました (PR #376)。方針は [261223-symmetry-leftovers-design.md](261223-symmetry-leftovers-design.md) にあります。`-remote-dns-v1` の複製も、作った場合だけ残るため、あわせて直します。
- **放置した場合のリスク**: エージェントが、必要な空き容量を約 300 MiB 多く見積もる可能性があります。
- **推奨される対応策**: アーカイブが残る条件を加えます。
