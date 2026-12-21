<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-22 06:08:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53Q5mrPWqKn1DY9c5Xs
稼働 OS: Linux (WSL2)
上流文書: 未作成
下流文書: `261221-refactoring-iteration1-overview.md`、`261221-refactoring-iteration1-discussion.md`、`261221-refactoring-iteration1-lightadr.md`、`261221-refactoring-iteration1-design.md`、`261221-refactoring-iteration1-backlog.md` (BL-001〜BL-038 の継続案件。削除あり)
再開手順: agree-before-implement の SKILL.md を環境内で探して読み込み、残課題一覧から対象を選びます。対策は新規案件として開始し、継続作業の記録を各課題に追記します。
-->

# 261221 Backscratcher コード調査 残課題一覧

## 案件の識別

- 案件名　Backscratcher コード調査
- 作成日　2026-12-21
- 整理状態　整理済み
- 継続案件　`261221-refactoring-iteration1` (BL-001〜BL-038 を対応済み。新たな残課題は `261221-refactoring-iteration1-backlog.md`)
- 調査対象　コミット `9956673`、Linux amd64 (WSL2)、Go 1.27.5
- 作業範囲　現行仕様と実装の照合、再現確認、改善案の提示。全件ともコードの変更は今回の対象外です。優先度と対応策は調査に基づく提案です。

## 残課題一覧

先に確認したいのは BL-001 と BL-002 です。どちらも読み取った内容が元ファイルと異なり、利用者が欠落に気付きにくい事例です。BL-003〜006 は入力条件や呼び出し順に依存します。BL-007〜019 は保守上の懸念です。BL-020〜027 は文書と実装の照合、BL-028〜038 は MCP 内蔵ヘルプと初期化時の案内から見つけました。いずれも今回の調査範囲は確認と提案までで、仕様変更や修正は未着手です。

Table: 課題と対応状況

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| [BL-001](#bl-001-長い行の末尾が欠けても全文取得と判定される) | 長い行の末尾が欠けても全文取得と判定される | 作業中摘出 | 高 | 対応済み |
| [BL-002](#bl-002-リソース判定で不正な-utf-8-が置換文字に変わる) | リソース判定で不正な UTF-8 が置換文字に変わる | 作業中摘出 | 高 | 対応済み |
| [BL-003](#bl-003-小さい読み取り幅で継続すると日本語を復元できない) | 小さい読み取り幅で継続すると日本語を復元できない | 作業中摘出 | 中 | 対応済み |
| [BL-004](#bl-004-行範囲の終了位置があふれると同じ開始行を返す) | 行範囲の終了位置があふれると同じ開始行を返す | 作業中摘出 | 低 | 対応済み |
| [BL-005](#bl-005-読み取りと一覧取得が要求の取り消しを参照しない) | 読み取りと一覧取得が要求の取り消しを参照しない | 作業中摘出 | 中 | 対応済み |
| [BL-006](#bl-006-監査集計の保留中に記録を無効化すると-panic-が起きる) | 監査集計の保留中に記録を無効化すると panic が起きる | 作業中摘出 | 低 | 対応済み |
| [BL-007](#bl-007-監査集計に利用されていない初期化経路がある) | 監査集計に利用されていない初期化経路がある | 作業中摘出 | 低 | 対応済み |
| [BL-008](#bl-008-テスト専用の転送関数と状態参照が本体に混在する) | テスト専用の転送関数と状態参照が本体に混在する | 作業中摘出 | 低 | 対応済み |
| [BL-009](#bl-009-転送結果の構築関数が未使用の送信先を要求する) | 転送結果の構築関数が未使用の送信先を要求する | 作業中摘出 | 低 | 対応済み |
| [BL-010](#bl-010-アーカイブとコンテナログで検索式の変換が重複する) | アーカイブとコンテナログで検索式の変換が重複する | 作業中摘出 | 低 | 対応済み |
| [BL-011](#bl-011-ファイル種別の外部表記を別々に定義している) | ファイル種別の外部表記を別々に定義している | 作業中摘出 | 低 | 対応済み |
| [BL-012](#bl-012-ファイル形式の判定と本文の取得で同じパスを開き直す) | ファイル形式の判定と本文の取得で同じパスを開き直す | 作業中摘出 | 中 | 対応済み |
| [BL-013](#bl-013-接続状態の確認と削除で対象パスの選択処理が重複する) | 接続状態の確認と削除で対象パスの選択処理が重複する | 作業中摘出 | 低 | 対応済み |
| [BL-014](#bl-014-入力が送信中でも未送信と読めるコメントがある) | 入力が送信中でも未送信と読めるコメントがある | 作業中摘出 | 中 | 対応済み |
| [BL-015](#bl-015-ブリッジの接続と子プロセス終了の責任を追いにくい) | ブリッジの接続と子プロセス終了の責任を追いにくい | 作業中摘出 | 中 | 対応済み |
| [BL-016](#bl-016-検索のページ再開条件が走査と結果整形にまたがる) | 検索のページ再開条件が走査と結果整形にまたがる | 作業中摘出 | 中 | 対応済み |
| [BL-017](#bl-017-ジョブの標準入力と実行枠で異なる同期規則が混在する) | ジョブの標準入力と実行枠で異なる同期規則が混在する | 作業中摘出 | 中 | 対応済み |
| [BL-018](#bl-018-優先フレームの送信処理が二重に記述されている) | 優先フレームの送信処理が二重に記述されている | 作業中摘出 | 中 | 対応済み |
| [BL-019](#bl-019-ホスト許可と拒否で共通の名前解決手順が重複する) | ホスト許可と拒否で共通の名前解決手順が重複する | 作業中摘出 | 中 | 対応済み |
| [BL-020](#bl-020-終了済みジョブの保持上限が終了時に適用されない) | 終了済みジョブの保持上限が終了時に適用されない | 作業中摘出 | 高 | 対応済み |
| [BL-021](#bl-021-ジョブの終了を待つ手順だけでは最終出力を読み切れない) | ジョブの終了を待つ手順だけでは最終出力を読み切れない | 作業中摘出 | 中 | 対応済み |
| [BL-022](#bl-022-強制終了時に全子孫の停止を保証するように読める) | 強制終了時に全子孫の停止を保証するように読める | 作業中摘出 | 中 | 対応済み |
| [BL-023](#bl-023-タイムアウトの既定値と上限の適用先が曖昧である) | タイムアウトの既定値と上限の適用先が曖昧である | 作業中摘出 | 中 | 対応済み |
| [BL-024](#bl-024-sys_get_info-の出力表に-deny_private-の有無が載っていない) | sys_get_info の出力表に deny_private の有無が載っていない | 作業中摘出 | 中 | 対応済み |
| [BL-025](#bl-025-リファレンスの使用-sdk-が依存定義より古い) | リファレンスの使用 SDK が依存定義より古い | 作業中摘出 | 低 | 対応済み |
| [BL-026](#bl-026-通信仕様の進捗通知欄から対応ツールと単位を把握できない) | 通信仕様の進捗通知欄から対応ツールと単位を把握できない | 作業中摘出 | 低 | 対応済み |
| [BL-027](#bl-027-帯域測定の割合が合計-100-パーセントを超える理由が分からない) | 帯域測定の割合が合計 100 パーセントを超える理由が分からない | 作業中摘出 | 低 | 対応済み |
| [BL-028](#bl-028-分割転送で先頭から-offset-を指定すると古い末尾が残る) | 分割転送で先頭から offset を指定すると古い末尾が残る | 作業中摘出 | 高 | 対応済み |
| [BL-029](#bl-029-読んだ改行種別をそのまま書き込みに渡せない) | 読んだ改行種別をそのまま書き込みに渡せない | 作業中摘出 | 中 | 対応済み |
| [BL-030](#bl-030-初期化時の推奨手順に非公開のツールが含まれる) | 初期化時の推奨手順に非公開のツールが含まれる | 作業中摘出 | 中 | 対応済み |
| [BL-031](#bl-031-制限の確認先として-policy-を開いても現在の設定が出ない) | 制限の確認先として policy を開いても現在の設定が出ない | 作業中摘出 | 中 | 対応済み |
| [BL-032](#bl-032-転送ツールの有無から接続方式や互換性を誤診する) | 転送ツールの有無から接続方式や互換性を誤診する | 作業中摘出 | 中 | 対応済み |
| [BL-033](#bl-033-転送結果で失敗や削除の行も省略され得ることが伝わらない) | 転送結果で失敗や削除の行も省略され得ることが伝わらない | 作業中摘出 | 中 | 対応済み |
| [BL-034](#bl-034-全トピックの取得量が表示される出力上限を超える) | 全トピックの取得量が表示される出力上限を超える | 作業中摘出 | 低 | 対応済み |
| [BL-035](#bl-035-一覧の件数上限がトピックによって異なる) | 一覧の件数上限がトピックによって異なる | 作業中摘出 | 低 | 対応済み |
| [BL-036](#bl-036-windows-の標準入力が常に-utf-8-になるように読める) | Windows の標準入力が常に UTF-8 になるように読める | 作業中摘出 | 低 | 対応済み |
| [BL-037](#bl-037-job_write-の入力変換失敗時は-close-が予約されない) | job_write の入力変換失敗時は close が予約されない | 作業中摘出 | 中 | 対応済み |
| [BL-038](#bl-038-一括置換の結果で行番号と抜粋の上限が案内されない) | 一括置換の結果で行番号と抜粋の上限が案内されない | 作業中摘出 | 低 | 対応済み |

### 調査方法と限界

Go 実装 291 本、Go テスト 334 本、スクリプト 68 本を機械走査しました。Go の関数名の参照候補を実装とテストで比較し、連続 12 行の完全一致を全ファイルで調べました。候補の呼び出し経路と仕様を個別に確認しました。重複開始行は最初の一致だけを示し、コメント、同一ファイル内の繰り返し、配布用複製も含みます。項目欄の空欄は、個別の仕様適合を保証しません。

既存の `go test ./...` と `go vet ./...` は正常終了しました。BL-001〜006 は Go の `-overlay` で一時テストを加えて内部関数を呼び出し、応答値や例外を観測しました。追加の再現テストはリポジトリに含めていません。MCP 経由での全事例の再現、Windows・macOS、実機接続、スクリプト全体の動作、全関数の逐行確認は未検証です。

### 文書と MCP 内蔵ヘルプの照合範囲

履歴を除く追跡対象の Markdown 56 本を走査しました。日英 17 組の見出し、検証範囲、オプション名、数値、ツールの入出力項目を比較し、候補を日本語の正本、対応する実装、英語版で確認しました。検証表の行順だけが異なる箇所は、項目を照合して判断しました。JSON の例 116 ブロックは構文を確認し、複数の例が並ぶものは個別の JSON 値として読みました。例の全コマンドや外部接続は実行していません。

MCP は実装と同じサーバーを Go のテスト内で起動し、メモリー上の通信路で接続しました。読み取り専用、書き込み可能、書き込み可能で `job_start`、`search_grep`、`fs_edit` をそれぞれ選んだ計 5 構成です。各構成で `resources/list` にヘルプが 13 件あり、`help_get` と `backscratcher://help/<topic>` の本文は 65 組すべて一致しました。両方が同じ本文を使うので、同じ誤りも両経路に現れます。

空の topic は overview と一致し、all には全 13 本の本文が含まれました。各構成の `initialize.instructions` と `tools/list` も照合しました。SSH 経由の bridge はコードと文書の比較に限っています。個別課題の完了条件は今後の確認項目で、実施済みの検証は経緯欄に記載します。

Table: オンラインヘルプを読む際の照合結果

| 対象 | 確認した点 | 関連課題 |
| --- | --- | --- |
| initialize | 選択したツールと推奨操作、転送時のローカルパス、出力上限 | BL-030、BL-032、BL-034 |
| files、encoding、windows | 読み取りの切れ目、改行指定、入力文字コード、OS ごとの条件 | BL-001〜003、BL-029、BL-036 |
| jobs、commands | 終了条件、保持数、プロセスの停止範囲、入力の再送、タイムアウト | BL-014、BL-020〜023、BL-037 |
| overview、policy、limits | 公開範囲、制限の確認先、進捗、出力バイト数、件数 | BL-024、BL-026、BL-031、BL-034、BL-035 |
| transfer | 転送ツールがない場合の処理、接続の診断、結果の省略 | BL-028、BL-032、BL-033 |
| network、admin | 一覧の上限、ログの進捗と総数の有無 | BL-026、BL-035 |
| edit、search | 置換条件、検索件数、ページ再開に関する説明を確認 | BL-038（edit） |

<details>
<summary>文書 56 本と関連する課題 ID を表示</summary>

Table: 文書別の調査範囲

| パス | 行数 | 関連課題 |
| --- | ---: | --- |
| `.agents/skills/backscratcher-cli/SKILL.md` | 196 |  |
| `.agents/skills/backscratcher-code-server/SKILL.md` | 179 |  |
| `.agents/skills/backscratcher-coding-agents/SKILL.md` | 83 |  |
| `.agents/skills/backscratcher-connect/SKILL.md` | 419 |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/SKILL.md` | 162 |  |
| `AGENTS.md` | 66 |  |
| `README.md` | 451 | [BL-022](#bl-022-強制終了時に全子孫の停止を保証するように読める) |
| `SECURITY.md` | 29 |  |
| `docs/README.md` | 59 |  |
| `docs/en/cli-without-mcp.md` | 470 |  |
| `docs/en/client-proxy.md` | 232 |  |
| `docs/en/client.md` | 505 | [BL-032](#bl-032-転送ツールの有無から接続方式や互換性を誤診する), [BL-033](#bl-033-転送結果で失敗や削除の行も省略され得ることが伝わらない) |
| `docs/en/code-server.md` | 324 |  |
| `docs/en/coding-agents.md` | 355 |  |
| `docs/en/container.md` | 131 |  |
| `docs/en/development.md` | 763 | [BL-022](#bl-022-強制終了時に全子孫の停止を保証するように読める), [BL-025](#bl-025-リファレンスの使用-sdk-が依存定義より古い), [BL-027](#bl-027-帯域測定の割合が合計-100-パーセントを超える理由が分からない), [BL-036](#bl-036-windows-の標準入力が常に-utf-8-になるように読める) |
| `docs/en/operations.md` | 387 |  |
| `docs/en/port-forward.md` | 252 |  |
| `docs/en/reference.md` | 552 | [BL-002](#bl-002-リソース判定で不正な-utf-8-が置換文字に変わる), [BL-005](#bl-005-読み取りと一覧取得が要求の取り消しを参照しない), [BL-023](#bl-023-タイムアウトの既定値と上限の適用先が曖昧である), [BL-024](#bl-024-sys_get_info-の出力表に-deny_private-の有無が載っていない), [BL-025](#bl-025-リファレンスの使用-sdk-が依存定義より古い), [BL-026](#bl-026-通信仕様の進捗通知欄から対応ツールと単位を把握できない), [BL-030](#bl-030-初期化時の推奨手順に非公開のツールが含まれる), [BL-031](#bl-031-制限の確認先として-policy-を開いても現在の設定が出ない) |
| `docs/en/remote-dns.md` | 472 |  |
| `docs/en/session-env.md` | 210 |  |
| `docs/en/ssh-password.md` | 254 |  |
| `docs/en/ssh-proxy.md` | 272 |  |
| `docs/en/tools.md` | 2624 | [BL-001](#bl-001-長い行の末尾が欠けても全文取得と判定される), [BL-003](#bl-003-小さい読み取り幅で継続すると日本語を復元できない), [BL-014](#bl-014-入力が送信中でも未送信と読めるコメントがある), [BL-020](#bl-020-終了済みジョブの保持上限が終了時に適用されない), [BL-021](#bl-021-ジョブの終了を待つ手順だけでは最終出力を読み切れない), [BL-023](#bl-023-タイムアウトの既定値と上限の適用先が曖昧である), [BL-024](#bl-024-sys_get_info-の出力表に-deny_private-の有無が載っていない), [BL-028](#bl-028-分割転送で先頭から-offset-を指定すると古い末尾が残る), [BL-029](#bl-029-読んだ改行種別をそのまま書き込みに渡せない), [BL-031](#bl-031-制限の確認先として-policy-を開いても現在の設定が出ない), [BL-034](#bl-034-全トピックの取得量が表示される出力上限を超える), [BL-035](#bl-035-一覧の件数上限がトピックによって異なる), [BL-036](#bl-036-windows-の標準入力が常に-utf-8-になるように読める), [BL-037](#bl-037-job_write-の入力変換失敗時は-close-が予約されない), [BL-038](#bl-038-一括置換の結果で行番号と抜粋の上限が案内されない) |
| `docs/en/user-guide.md` | 781 | [BL-021](#bl-021-ジョブの終了を待つ手順だけでは最終出力を読み切れない), [BL-022](#bl-022-強制終了時に全子孫の停止を保証するように読める) |
| `docs/en/vscode-remote-ssh.md` | 382 |  |
| `docs/ja/cli-without-mcp.md` | 470 |  |
| `docs/ja/client-proxy.md` | 232 |  |
| `docs/ja/client.md` | 505 | [BL-032](#bl-032-転送ツールの有無から接続方式や互換性を誤診する), [BL-033](#bl-033-転送結果で失敗や削除の行も省略され得ることが伝わらない) |
| `docs/ja/code-server.md` | 326 |  |
| `docs/ja/coding-agents.md` | 357 |  |
| `docs/ja/container.md` | 131 |  |
| `docs/ja/development.md` | 762 | [BL-022](#bl-022-強制終了時に全子孫の停止を保証するように読める), [BL-025](#bl-025-リファレンスの使用-sdk-が依存定義より古い), [BL-027](#bl-027-帯域測定の割合が合計-100-パーセントを超える理由が分からない), [BL-036](#bl-036-windows-の標準入力が常に-utf-8-になるように読める) |
| `docs/ja/operations.md` | 387 |  |
| `docs/ja/port-forward.md` | 252 |  |
| `docs/ja/reference.md` | 552 | [BL-002](#bl-002-リソース判定で不正な-utf-8-が置換文字に変わる), [BL-005](#bl-005-読み取りと一覧取得が要求の取り消しを参照しない), [BL-023](#bl-023-タイムアウトの既定値と上限の適用先が曖昧である), [BL-024](#bl-024-sys_get_info-の出力表に-deny_private-の有無が載っていない), [BL-025](#bl-025-リファレンスの使用-sdk-が依存定義より古い), [BL-026](#bl-026-通信仕様の進捗通知欄から対応ツールと単位を把握できない), [BL-030](#bl-030-初期化時の推奨手順に非公開のツールが含まれる), [BL-031](#bl-031-制限の確認先として-policy-を開いても現在の設定が出ない) |
| `docs/ja/remote-dns.md` | 472 |  |
| `docs/ja/session-env.md` | 210 |  |
| `docs/ja/ssh-password.md` | 254 |  |
| `docs/ja/ssh-proxy.md` | 275 |  |
| `docs/ja/tools.md` | 2625 | [BL-001](#bl-001-長い行の末尾が欠けても全文取得と判定される), [BL-003](#bl-003-小さい読み取り幅で継続すると日本語を復元できない), [BL-014](#bl-014-入力が送信中でも未送信と読めるコメントがある), [BL-020](#bl-020-終了済みジョブの保持上限が終了時に適用されない), [BL-021](#bl-021-ジョブの終了を待つ手順だけでは最終出力を読み切れない), [BL-023](#bl-023-タイムアウトの既定値と上限の適用先が曖昧である), [BL-024](#bl-024-sys_get_info-の出力表に-deny_private-の有無が載っていない), [BL-028](#bl-028-分割転送で先頭から-offset-を指定すると古い末尾が残る), [BL-029](#bl-029-読んだ改行種別をそのまま書き込みに渡せない), [BL-031](#bl-031-制限の確認先として-policy-を開いても現在の設定が出ない), [BL-034](#bl-034-全トピックの取得量が表示される出力上限を超える), [BL-035](#bl-035-一覧の件数上限がトピックによって異なる), [BL-036](#bl-036-windows-の標準入力が常に-utf-8-になるように読める), [BL-037](#bl-037-job_write-の入力変換失敗時は-close-が予約されない), [BL-038](#bl-038-一括置換の結果で行番号と抜粋の上限が案内されない) |
| `docs/ja/user-guide.md` | 781 | [BL-021](#bl-021-ジョブの終了を待つ手順だけでは最終出力を読み切れない), [BL-022](#bl-022-強制終了時に全子孫の停止を保証するように読める) |
| `docs/ja/vscode-remote-ssh.md` | 385 |  |
| `internal/tools/help/admin.md` | 101 |  |
| `internal/tools/help/commands.md` | 50 | [BL-023](#bl-023-タイムアウトの既定値と上限の適用先が曖昧である) |
| `internal/tools/help/edit.md` | 48 | [BL-038](#bl-038-一括置換の結果で行番号と抜粋の上限が案内されない) |
| `internal/tools/help/encoding.md` | 27 | [BL-029](#bl-029-読んだ改行種別をそのまま書き込みに渡せない), [BL-036](#bl-036-windows-の標準入力が常に-utf-8-になるように読める) |
| `internal/tools/help/files.md` | 103 | [BL-001](#bl-001-長い行の末尾が欠けても全文取得と判定される), [BL-002](#bl-002-リソース判定で不正な-utf-8-が置換文字に変わる), [BL-003](#bl-003-小さい読み取り幅で継続すると日本語を復元できない), [BL-028](#bl-028-分割転送で先頭から-offset-を指定すると古い末尾が残る), [BL-029](#bl-029-読んだ改行種別をそのまま書き込みに渡せない) |
| `internal/tools/help/jobs.md` | 70 | [BL-014](#bl-014-入力が送信中でも未送信と読めるコメントがある), [BL-020](#bl-020-終了済みジョブの保持上限が終了時に適用されない), [BL-021](#bl-021-ジョブの終了を待つ手順だけでは最終出力を読み切れない), [BL-022](#bl-022-強制終了時に全子孫の停止を保証するように読める), [BL-037](#bl-037-job_write-の入力変換失敗時は-close-が予約されない) |
| `internal/tools/help/limits.md` | 16 | [BL-026](#bl-026-通信仕様の進捗通知欄から対応ツールと単位を把握できない), [BL-034](#bl-034-全トピックの取得量が表示される出力上限を超える), [BL-035](#bl-035-一覧の件数上限がトピックによって異なる) |
| `internal/tools/help/network.md` | 97 | [BL-035](#bl-035-一覧の件数上限がトピックによって異なる) |
| `internal/tools/help/overview.md` | 84 | [BL-032](#bl-032-転送ツールの有無から接続方式や互換性を誤診する), [BL-034](#bl-034-全トピックの取得量が表示される出力上限を超える) |
| `internal/tools/help/policy.md` | 26 | [BL-031](#bl-031-制限の確認先として-policy-を開いても現在の設定が出ない) |
| `internal/tools/help/search.md` | 48 |  |
| `internal/tools/help/transfer.md` | 51 | [BL-028](#bl-028-分割転送で先頭から-offset-を指定すると古い末尾が残る), [BL-032](#bl-032-転送ツールの有無から接続方式や互換性を誤診する), [BL-033](#bl-033-転送結果で失敗や削除の行も省略され得ることが伝わらない) |
| `internal/tools/help/windows.md` | 30 | [BL-036](#bl-036-windows-の標準入力が常に-utf-8-になるように読める) |

</details>

### ファイル別の調査範囲

<details>
<summary>693 本の走査結果と関連する課題 ID を表示</summary>

Table: ファイル別の走査結果


| パス | 行数 | 重複開始行 | 項目 |
|---|---:|---:|---|
| `.agents/skills/backscratcher-code-server/scripts/lib/common.sh` | 188 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/lib/language-packs.mjs` | 152 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/lib/posix.sh` | 114 | 1 |  |
| `.agents/skills/backscratcher-code-server/scripts/lib/resolve_extensions.py` | 179 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/linux/download.sh` | 44 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/linux/install.sh` | 145 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/linux/prepare-remote-dns.sh` | 10 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/linux/remote-dns/patch.mjs` | 146 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/linux/remote-dns/session.mjs` | 60 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/linux/start.sh` | 101 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/linux/uninstall.sh` | 41 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/windows/common.ps1` | 208 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/windows/download.ps1` | 220 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/windows/install.ps1` | 190 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/windows/start.ps1` | 74 |  |  |
| `.agents/skills/backscratcher-code-server/scripts/windows/uninstall.ps1` | 39 |  |  |
| `.agents/skills/backscratcher-code-server/tests/config-acl.test.ps1` | 50 |  |  |
| `.agents/skills/backscratcher-code-server/tests/engine-range.test.ps1` | 44 |  |  |
| `.agents/skills/backscratcher-code-server/tests/engine-range.test.py` | 31 |  |  |
| `.agents/skills/backscratcher-code-server/tests/extensions.test.sh` | 88 |  |  |
| `.agents/skills/backscratcher-code-server/tests/install-prune.test.sh` | 135 |  |  |
| `.agents/skills/backscratcher-code-server/tests/language-packs.test.mjs` | 141 |  |  |
| `.agents/skills/backscratcher-code-server/tests/no-proxy.test.ps1` | 48 |  |  |
| `.agents/skills/backscratcher-code-server/tests/no-proxy.test.sh` | 48 |  |  |
| `.agents/skills/backscratcher-code-server/tests/remote-dns.test.mjs` | 132 |  |  |
| `.agents/skills/backscratcher-code-server/tests/version-consistency.test.mjs` | 96 |  |  |
| `.agents/skills/backscratcher-connect/scripts/deploy.sh` | 485 | 37 |  |
| `.agents/skills/backscratcher-connect/scripts/detect.sh` | 51 |  |  |
| `.agents/skills/backscratcher-connect/scripts/lib/posix.sh` | 114 | 1 |  |
| `.agents/skills/backscratcher-connect/scripts/probe.sh` | 133 |  |  |
| `.agents/skills/backscratcher-connect/scripts/ps.sh` | 23 |  |  |
| `.agents/skills/backscratcher-connect/scripts/remote.sh` | 123 |  |  |
| `.agents/skills/backscratcher-connect/scripts/status.sh` | 173 | 16 | [BL-013](#bl-013-接続状態の確認と削除で対象パスの選択処理が重複する) |
| `.agents/skills/backscratcher-connect/scripts/target.sh` | 131 |  |  |
| `.agents/skills/backscratcher-connect/scripts/uninstall.sh` | 171 | 58 | [BL-013](#bl-013-接続状態の確認と削除で対象パスの選択処理が重複する) |
| `.agents/skills/backscratcher-connect/tests/deploy-targets.test.sh` | 187 |  |  |
| `.agents/skills/backscratcher-connect/tests/deploy.test.sh` | 320 |  |  |
| `.agents/skills/backscratcher-connect/tests/detect.test.sh` | 60 |  |  |
| `.agents/skills/backscratcher-connect/tests/docker-engine.test.sh` | 108 | 13 |  |
| `.agents/skills/backscratcher-connect/tests/kubectl.test.sh` | 155 | 13 |  |
| `.agents/skills/backscratcher-connect/tests/probe.test.sh` | 203 |  |  |
| `.agents/skills/backscratcher-connect/tests/remote-dns-musl.test.sh` | 193 |  |  |
| `.agents/skills/backscratcher-connect/tests/remote.test.sh` | 175 |  |  |
| `.agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh` | 650 | 120 |  |
| `.agents/skills/backscratcher-connect/tests/ssh-windows-space.test.sh` | 291 | 20 |  |
| `.agents/skills/backscratcher-connect/tests/ssh-windows.test.sh` | 576 | 32 |  |
| `.agents/skills/backscratcher-connect/tests/status.test.sh` | 102 |  |  |
| `.agents/skills/backscratcher-connect/tests/target.test.sh` | 138 |  |  |
| `.agents/skills/backscratcher-connect/tests/uninstall.test.sh` | 125 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/client/fetch.ps1` | 63 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/client/fetch.sh` | 79 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/client/ssh-key.ps1` | 56 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/client/ssh-key.sh` | 60 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/lib/posix.sh` | 114 | 1 |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/authorize.sh` | 98 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/cleanup.sh` | 65 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/common.sh` | 127 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/place.sh` | 130 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/start.sh` | 95 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/status.sh` | 85 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/tests/options-doc.test.mjs` | 26 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/tests/require.test.sh` | 39 |  |  |
| `.agents/skills/backscratcher-vscode-remote-ssh/tests/scripts.test.sh` | 268 |  |  |
| `cmd/backscratcher/args_test.go` | 122 |  |  |
| `cmd/backscratcher/argsb64.go` | 154 |  |  |
| `cmd/backscratcher/argsb64_test.go` | 186 |  |  |
| `cmd/backscratcher/cli_test.go` | 144 |  |  |
| `cmd/backscratcher/completion_test.go` | 93 |  |  |
| `cmd/backscratcher/compress_test.go` | 55 |  |  |
| `cmd/backscratcher/deploy_test.go` | 49 |  |  |
| `cmd/backscratcher/dns_test.go` | 31 |  |  |
| `cmd/backscratcher/docsync_test.go` | 338 |  |  |
| `cmd/backscratcher/forward_test.go` | 133 | 48 |  |
| `cmd/backscratcher/init_test.go` | 54 |  |  |
| `cmd/backscratcher/jobwarn_test.go` | 104 | 23 |  |
| `cmd/backscratcher/limits_test.go` | 50 |  |  |
| `cmd/backscratcher/main.go` | 436 |  |  |
| `cmd/backscratcher/main_test.go` | 11 |  |  |
| `cmd/backscratcher/private_test.go` | 34 |  |  |
| `cmd/backscratcher/probe_test.go` | 27 |  |  |
| `cmd/backscratcher/profile.go` | 136 |  |  |
| `cmd/backscratcher/profile_test.go` | 190 |  |  |
| `cmd/backscratcher/proxy_test.go` | 42 |  |  |
| `cmd/backscratcher/register.go` | 208 |  |  |
| `cmd/backscratcher/register_test.go` | 227 |  |  |
| `cmd/backscratcher/remote_script_test.go` | 57 |  |  |
| `cmd/backscratcher/remotedns_other_test.go` | 25 |  |  |
| `cmd/backscratcher/shellquote.go` | 61 |  |  |
| `cmd/backscratcher/signals_unix.go` | 12 |  |  |
| `cmd/backscratcher/signals_unix_test.go` | 150 |  |  |
| `cmd/backscratcher/signals_windows.go` | 4 |  |  |
| `cmd/backscratcher/vscode_skill_test.go` | 31 |  |  |
| `internal/argsb64/argsb64.go` | 45 |  |  |
| `internal/askpass/askpass_test.go` | 127 |  |  |
| `internal/askpass/askpass_unix.go` | 194 |  |  |
| `internal/askpass/askpass_windows.go` | 29 |  |  |
| `internal/audit/audit.go` | 488 |  |  |
| `internal/audit/audit_test.go` | 117 |  |  |
| `internal/audit/hardening_test.go` | 255 |  |  |
| `internal/audit/tally.go` | 88 |  | [BL-006](#bl-006-監査集計の保留中に記録を無効化すると-panic-が起きる), [BL-007](#bl-007-監査集計に利用されていない初期化経路がある) |
| `internal/bridge/annotations_test.go` | 100 |  |  |
| `internal/bridge/audit.go` | 161 |  |  |
| `internal/bridge/audit_test.go` | 321 |  |  |
| `internal/bridge/bridge.go` | 1058 |  | [BL-015](#bl-015-ブリッジの接続と子プロセス終了の責任を追いにくい), [BL-032](#bl-032-転送ツールの有無から接続方式や互換性を誤診する) |
| `internal/bridge/bridge_test.go` | 469 |  |  |
| `internal/bridge/catalog.go` | 53 |  |  |
| `internal/bridge/compress_test.go` | 161 |  |  |
| `internal/bridge/dns.go` | 18 |  |  |
| `internal/bridge/dns_test.go` | 32 |  |  |
| `internal/bridge/features.go` | 72 |  |  |
| `internal/bridge/features_test.go` | 245 |  |  |
| `internal/bridge/forward.go` | 62 |  |  |
| `internal/bridge/forward_test.go` | 179 | 110 |  |
| `internal/bridge/help_overview_test.go` | 44 |  |  |
| `internal/bridge/keepalive_test.go` | 168 |  |  |
| `internal/bridge/link_test.go` | 312 |  |  |
| `internal/bridge/main_test.go` | 10 |  |  |
| `internal/bridge/private_test.go` | 137 | 17 |  |
| `internal/bridge/proxy.go` | 29 |  |  |
| `internal/bridge/proxy_idle_test.go` | 156 |  |  |
| `internal/bridge/proxy_rules_test.go` | 82 |  |  |
| `internal/bridge/proxy_test.go` | 107 |  |  |
| `internal/bridge/pull_paths_test.go` | 96 |  |  |
| `internal/bridge/reconnect.go` | 359 |  |  |
| `internal/bridge/reconnect_harness_test.go` | 242 |  |  |
| `internal/bridge/reconnect_test.go` | 466 |  |  |
| `internal/bridge/space_test.go` | 43 |  |  |
| `internal/bridge/toolscache.go` | 88 |  |  |
| `internal/bridge/transfer.go` | 433 |  | [BL-032](#bl-032-転送ツールの有無から接続方式や互換性を誤診する), [BL-033](#bl-033-転送結果で失敗や削除の行も省略され得ることが伝わらない) |
| `internal/bridge/transfer_delete.go` | 258 |  |  |
| `internal/bridge/transfer_delete_test.go` | 501 |  |  |
| `internal/bridge/transfer_dirs_test.go` | 267 |  |  |
| `internal/bridge/transfer_init_test.go` | 22 |  |  |
| `internal/bridge/transfer_links.go` | 114 |  |  |
| `internal/bridge/transfer_links_test.go` | 329 |  |  |
| `internal/bridge/transfer_mod_time_test.go` | 85 |  |  |
| `internal/bridge/transfer_pull.go` | 320 |  |  |
| `internal/bridge/transfer_pull_resume_test.go` | 239 |  |  |
| `internal/bridge/transfer_push.go` | 400 |  |  |
| `internal/bridge/transfer_resume_test.go` | 279 |  |  |
| `internal/bridge/transfer_stream_test.go` | 468 |  |  |
| `internal/bridge/version_test.go` | 77 |  |  |
| `internal/bytesize/bytesize.go` | 19 |  |  |
| `internal/bytesize/bytesize_test.go` | 11 |  |  |
| `internal/channel/abort_test.go` | 327 |  |  |
| `internal/channel/channel.go` | 851 | 284 | [BL-018](#bl-018-優先フレームの送信処理が二重に記述されている) |
| `internal/channel/channel_test.go` | 716 |  |  |
| `internal/channel/compress.go` | 249 |  |  |
| `internal/channel/compress_measure_test.go` | 237 |  |  |
| `internal/channel/compress_test.go` | 510 |  |  |
| `internal/channel/connection.go` | 188 |  |  |
| `internal/channel/connection_test.go` | 148 |  |  |
| `internal/channel/control_test.go` | 172 |  |  |
| `internal/channel/deny_cidr_test.go` | 47 |  |  |
| `internal/channel/eof.go` | 113 |  |  |
| `internal/channel/eof_test.go` | 77 |  |  |
| `internal/channel/fair_test.go` | 285 |  |  |
| `internal/channel/flight.go` | 111 |  |  |
| `internal/channel/flight_test.go` | 234 |  |  |
| `internal/channel/framing_test.go` | 663 |  |  |
| `internal/channel/hello.go` | 88 |  |  |
| `internal/channel/helpers_test.go` | 149 |  |  |
| `internal/channel/history.go` | 64 |  |  |
| `internal/channel/keepalive.go` | 59 |  |  |
| `internal/channel/keepalive_test.go` | 288 |  |  |
| `internal/channel/limits_test.go` | 355 |  |  |
| `internal/channel/listen.go` | 129 |  |  |
| `internal/channel/meter.go` | 47 |  |  |
| `internal/channel/negotiation.go` | 250 |  |  |
| `internal/channel/options.go` | 110 |  |  |
| `internal/channel/protocol.go` | 170 |  |  |
| `internal/channel/proxy_idle_test.go` | 135 |  |  |
| `internal/channel/race_off_test.go` | 5 |  |  |
| `internal/channel/race_on_test.go` | 5 |  |  |
| `internal/channel/relay.go` | 247 |  |  |
| `internal/channel/share_test.go` | 125 |  | [BL-027](#bl-027-帯域測定の割合が合計-100-パーセントを超える理由が分からない) |
| `internal/channel/status.go` | 257 |  |  |
| `internal/channel/stream.go` | 581 |  |  |
| `internal/channel/transfer_test.go` | 91 |  |  |
| `internal/channel/transport.go` | 99 |  |  |
| `internal/channel/wire.go` | 259 |  |  |
| `internal/cli/args.go` | 396 |  | [BL-008](#bl-008-テスト専用の転送関数と状態参照が本体に混在する) |
| `internal/cli/args_test.go` | 153 |  |  |
| `internal/cli/cli.go` | 444 |  |  |
| `internal/cli/cli_test.go` | 372 | 7 |  |
| `internal/cli/completion.go` | 373 |  |  |
| `internal/cli/completion/backscratcher.ps1` | 17 |  |  |
| `internal/cli/completion_test.go` | 234 |  |  |
| `internal/cli/json_args_test.go` | 111 |  |  |
| `internal/cli/multi.go` | 269 |  |  |
| `internal/cli/multi_test.go` | 195 |  |  |
| `internal/cli/pretty_test.go` | 115 |  |  |
| `internal/clientproxy/audit_test.go` | 156 |  |  |
| `internal/clientproxy/connections_test.go` | 225 | 45 |  |
| `internal/clientproxy/gateway.go` | 710 |  | [BL-008](#bl-008-テスト専用の転送関数と状態参照が本体に混在する) |
| `internal/clientproxy/idle_test.go` | 434 |  |  |
| `internal/clientproxy/keepalive_test.go` | 558 | 414 |  |
| `internal/clientproxy/private_test.go` | 123 | 12 |  |
| `internal/clientproxy/proxy_test.go` | 558 | 229 |  |
| `internal/clientproxy/response_test.go` | 148 |  |  |
| `internal/clientproxy/rules.go` | 78 |  |  |
| `internal/clientproxy/rules_test.go` | 133 |  |  |
| `internal/clientproxy/secure_windows_test.go` | 29 |  |  |
| `internal/clientproxy/target.go` | 752 |  | [BL-006](#bl-006-監査集計の保留中に記録を無効化すると-panic-が起きる), [BL-007](#bl-007-監査集計に利用されていない初期化経路がある) |
| `internal/clientproxy/unresolved_test.go` | 264 | 18 |  |
| `internal/cmdline/cmdline.go` | 228 |  |  |
| `internal/cmdline/cmdline_test.go` | 266 |  |  |
| `internal/config/config.go` | 178 |  | [BL-023](#bl-023-タイムアウトの既定値と上限の適用先が曖昧である), [BL-034](#bl-034-全トピックの取得量が表示される出力上限を超える) |
| `internal/config/config_test.go` | 217 |  |  |
| `internal/diskfree/diskfree_unix.go` | 15 |  |  |
| `internal/diskfree/diskfree_windows.go` | 25 |  |  |
| `internal/doclinks/doc.go` | 6 |  |  |
| `internal/doclinks/links_test.go` | 636 |  |  |
| `internal/doclinks/slug_test.go` | 87 |  |  |
| `internal/forward/bridge.go` | 693 |  |  |
| `internal/forward/connections_test.go` | 187 | 46 |  |
| `internal/forward/deny_test.go` | 165 |  |  |
| `internal/forward/forward_test.go` | 806 |  |  |
| `internal/forward/private_test.go` | 198 | 13 |  |
| `internal/forward/socks.go` | 199 |  |  |
| `internal/forward/spec.go` | 166 |  |  |
| `internal/forward/target.go` | 261 |  |  |
| `internal/fswalk/fswalk.go` | 47 |  |  |
| `internal/fswalk/fswalk_test.go` | 64 |  |  |
| `internal/jobs/jobs.go` | 814 |  | [BL-008](#bl-008-テスト専用の転送関数と状態参照が本体に混在する), [BL-014](#bl-014-入力が送信中でも未送信と読めるコメントがある), [BL-017](#bl-017-ジョブの標準入力と実行枠で異なる同期規則が混在する), [BL-020](#bl-020-終了済みジョブの保持上限が終了時に適用されない) |
| `internal/jobs/jobs_end_reason_test.go` | 153 |  |  |
| `internal/jobs/jobs_leftover_linux_test.go` | 39 |  |  |
| `internal/jobs/jobs_leftover_unix_test.go` | 81 | 18 |  |
| `internal/jobs/jobs_limit_test.go` | 291 |  |  |
| `internal/jobs/jobs_pty_test.go` | 51 |  |  |
| `internal/jobs/jobs_stdin_test.go` | 529 |  |  |
| `internal/jobs/jobs_stopall_linux_test.go` | 41 |  |  |
| `internal/jobs/jobs_test.go` | 40 |  |  |
| `internal/jobs/screen.go` | 94 |  |  |
| `internal/jobs/zombie_unix_other_test.go` | 14 |  |  |
| `internal/limit/limit.go` | 166 |  |  |
| `internal/limit/limit_test.go` | 100 |  |  |
| `internal/ownerdir/open_unix_test.go` | 63 |  |  |
| `internal/ownerdir/open_windows_test.go` | 68 |  |  |
| `internal/ownerdir/owner_windows_test.go` | 150 |  |  |
| `internal/ownerdir/ownerdir.go` | 46 |  |  |
| `internal/ownerdir/ownerdir_test.go` | 40 |  |  |
| `internal/ownerdir/ownerdir_unix.go` | 102 |  |  |
| `internal/ownerdir/ownerdir_windows.go` | 261 |  |  |
| `internal/ownerdir/restrict_windows_test.go` | 107 |  |  |
| `internal/policy/dangling_test.go` | 84 |  |  |
| `internal/policy/dial_test.go` | 93 | 12 |  |
| `internal/policy/entry_test.go` | 163 | 16 |  |
| `internal/policy/hosts.go` | 551 | 326 | [BL-019](#bl-019-ホスト許可と拒否で共通の名前解決手順が重複する) |
| `internal/policy/hosts_net_test.go` | 138 |  |  |
| `internal/policy/hosts_test.go` | 194 |  |  |
| `internal/policy/junction_test.go` | 73 |  |  |
| `internal/policy/policy.go` | 700 |  |  |
| `internal/policy/policy_test.go` | 231 |  |  |
| `internal/policy/ports.go` | 68 |  |  |
| `internal/policy/private_test.go` | 237 | 120 |  |
| `internal/policy/program_path_test.go` | 68 |  |  |
| `internal/policy/protected.go` | 20 |  |  |
| `internal/policy/resolve_other.go` | 14 |  |  |
| `internal/policy/resolve_windows.go` | 61 |  |  |
| `internal/proc/alive_linux.go` | 19 |  |  |
| `internal/proc/alive_other.go` | 8 |  |  |
| `internal/proc/alive_windows.go` | 14 |  |  |
| `internal/proc/capture.go` | 27 |  |  |
| `internal/proc/capture_main_other_test.go` | 17 |  |  |
| `internal/proc/capture_test.go` | 436 |  |  |
| `internal/proc/console_other.go` | 7 |  |  |
| `internal/proc/console_windows.go` | 100 |  | [BL-036](#bl-036-windows-の標準入力が常に-utf-8-になるように読める) |
| `internal/proc/console_windows_test.go` | 46 |  |  |
| `internal/proc/deathsig_linux.go` | 15 |  | [BL-022](#bl-022-強制終了時に全子孫の停止を保証するように読める) |
| `internal/proc/deathsig_other.go` | 12 |  |  |
| `internal/proc/env_lookup.go` | 16 |  |  |
| `internal/proc/environment_test.go` | 263 |  |  |
| `internal/proc/exit_test.go` | 93 |  |  |
| `internal/proc/groups.go` | 138 |  |  |
| `internal/proc/groups_linux.go` | 40 |  |  |
| `internal/proc/groups_password_test.go` | 113 |  |  |
| `internal/proc/groups_unix.go` | 75 |  |  |
| `internal/proc/groups_unix_other.go` | 9 |  |  |
| `internal/proc/groups_unix_test.go` | 72 | 37 |  |
| `internal/proc/groups_windows.go` | 12 |  |  |
| `internal/proc/local.go` | 21 |  |  |
| `internal/proc/lookup_unix.go` | 30 |  |  |
| `internal/proc/lookup_windows.go` | 122 |  |  |
| `internal/proc/outside_job_windows_test.go` | 172 |  |  |
| `internal/proc/powershell_test.go` | 27 |  |  |
| `internal/proc/proc.go` | 376 |  |  |
| `internal/proc/proc_unix.go` | 92 |  |  |
| `internal/proc/proc_windows.go` | 314 |  | [BL-022](#bl-022-強制終了時に全子孫の停止を保証するように読める) |
| `internal/proc/shells.go` | 111 |  |  |
| `internal/proc/shells_test.go` | 62 |  |  |
| `internal/proc/signal_linux.go` | 7 |  |  |
| `internal/proc/signal_windows_test.go` | 338 |  |  |
| `internal/proc/sudo_unix_test.go` | 100 | 4 |  |
| `internal/proc/trusted_path_unix_test.go` | 68 |  |  |
| `internal/proc/zombie_linux_test.go` | 8 |  |  |
| `internal/proc/zombie_unix_other_test.go` | 14 |  |  |
| `internal/procfs/procfs.go` | 68 |  |  |
| `internal/procfs/procfs_test.go` | 212 |  |  |
| `internal/profile/profile.go` | 245 |  |  |
| `internal/profile/profile_test.go` | 182 |  |  |
| `internal/pty/pty.go` | 29 |  |  |
| `internal/pty/pty_unix.go` | 87 |  |  |
| `internal/pty/pty_windows.go` | 215 |  |  |
| `internal/pty/pty_windows_test.go` | 95 |  |  |
| `internal/remotedns/adapter_linux_test.go` | 28 |  |  |
| `internal/remotedns/adapter_test.go` | 136 |  |  |
| `internal/remotedns/cleanup_windows.go` | 296 |  |  |
| `internal/remotedns/command.go` | 66 |  |  |
| `internal/remotedns/command_linux.go` | 25 |  |  |
| `internal/remotedns/command_other.go` | 14 |  |  |
| `internal/remotedns/command_test.go` | 38 |  |  |
| `internal/remotedns/command_windows.go` | 38 |  |  |
| `internal/remotedns/native_linux.go` | 115 |  |  |
| `internal/remotedns/native_other.go` | 12 |  |  |
| `internal/remotedns/osconfig.go` | 26 |  |  |
| `internal/remotedns/osconfig_linux.go` | 251 |  |  |
| `internal/remotedns/osconfig_linux_test.go` | 243 |  |  |
| `internal/remotedns/osconfig_other.go` | 14 |  |  |
| `internal/remotedns/osconfig_test.go` | 28 |  |  |
| `internal/remotedns/osconfig_windows.go` | 344 |  |  |
| `internal/remotedns/osconfig_windows_test.go` | 571 |  |  |
| `internal/remotedns/remotedns_test.go` | 497 | 285 |  |
| `internal/remotedns/resolver.go` | 303 |  | [BL-008](#bl-008-テスト専用の転送関数と状態参照が本体に混在する) |
| `internal/remotedns/rules_test.go` | 201 |  |  |
| `internal/remotedns/status_test.go` | 266 |  |  |
| `internal/remotedns/stub.go` | 319 |  |  |
| `internal/remotedns/stub_test.go` | 264 |  |  |
| `internal/remotedns/target.go` | 433 |  | [BL-006](#bl-006-監査集計の保留中に記録を無効化すると-panic-が起きる), [BL-007](#bl-007-監査集計に利用されていない初期化経路がある) |
| `internal/remotedns/trouble_test.go` | 20 |  |  |
| `internal/remotedns/watch.go` | 64 |  |  |
| `internal/remotedns/watch_other.go` | 7 |  |  |
| `internal/remotedns/watch_test.go` | 89 |  |  |
| `internal/remotedns/watch_windows.go` | 157 |  |  |
| `internal/routeproxy/dest_host_test.go` | 18 |  |  |
| `internal/routeproxy/passwordfile.go` | 51 |  |  |
| `internal/routeproxy/perm_unix_test.go` | 65 |  |  |
| `internal/routeproxy/perm_windows_test.go` | 125 |  |  |
| `internal/routeproxy/routeproxy.go` | 532 |  |  |
| `internal/routeproxy/routeproxy_test.go` | 511 |  |  |
| `internal/server/allow_command_env_unix_test.go` | 125 | 3 |  |
| `internal/server/arg_names_test.go` | 51 |  |  |
| `internal/server/atomic_test.go` | 91 |  |  |
| `internal/server/atomic_unix_test.go` | 64 |  |  |
| `internal/server/audit_integration_test.go` | 67 | 4 |  |
| `internal/server/batch_test.go` | 241 | 1 |  |
| `internal/server/bridge_limits_test.go` | 188 |  |  |
| `internal/server/complete_test.go` | 136 |  |  |
| `internal/server/confirm_replay_test.go` | 156 | 22 |  |
| `internal/server/deny_private_test.go` | 89 |  | [BL-024](#bl-024-sys_get_info-の出力表に-deny_private-の有無が載っていない) |
| `internal/server/entry_trailing_unix_test.go` | 114 |  |  |
| `internal/server/expect_sha256_test.go` | 565 |  |  |
| `internal/server/features_test.go` | 648 | 420 | [BL-030](#bl-030-初期化時の推奨手順に非公開のツールが含まれる) |
| `internal/server/file_resource_test.go` | 183 |  |  |
| `internal/server/fs_chmod_unix_test.go` | 197 |  |  |
| `internal/server/fs_chmod_windows_test.go` | 15 |  |  |
| `internal/server/fs_read_sha256_test.go` | 84 |  |  |
| `internal/server/fs_read_tail_test.go` | 143 |  |  |
| `internal/server/fs_read_test.go` | 80 |  |  |
| `internal/server/fs_read_unix_test.go` | 54 |  |  |
| `internal/server/grep_long_line_test.go` | 54 |  |  |
| `internal/server/investigate_test.go` | 368 | 8 |  |
| `internal/server/job_read_until_test.go` | 45 |  |  |
| `internal/server/leftover_unix_test.go` | 60 | 21 |  |
| `internal/server/linked_root_test.go` | 101 |  |  |
| `internal/server/log_query_linux_test.go` | 149 |  |  |
| `internal/server/log_query_test.go` | 52 |  |  |
| `internal/server/main_test.go` | 10 |  |  |
| `internal/server/manifest_dirs_test.go` | 186 |  |  |
| `internal/server/net_cidr_test.go` | 91 |  |  |
| `internal/server/net_proxy_policy_test.go` | 74 | 1 |  |
| `internal/server/net_redirect_policy_test.go` | 88 | 1 |  |
| `internal/server/net_unresolved_test.go` | 168 | 17 |  |
| `internal/server/notify_test.go` | 219 |  |  |
| `internal/server/output_limits_test.go` | 150 | 26 |  |
| `internal/server/output_limits_windows_test.go` | 74 |  |  |
| `internal/server/powershell_test.go` | 171 |  |  |
| `internal/server/proc_kill_windows_test.go` | 63 |  |  |
| `internal/server/processes_test.go` | 65 |  |  |
| `internal/server/progress_redact_test.go` | 70 |  |  |
| `internal/server/prompts_test.go` | 104 |  |  |
| `internal/server/pty_wait_test.go` | 37 |  |  |
| `internal/server/redact_base64_test.go` | 52 | 1 |  |
| `internal/server/redact_errors_test.go` | 98 |  |  |
| `internal/server/screen_test.go` | 69 |  |  |
| `internal/server/search_test.go` | 55 |  |  |
| `internal/server/server.go` | 223 |  |  |
| `internal/server/server_test.go` | 261 | 28 |  |
| `internal/server/session_env_audit_test.go` | 114 |  |  |
| `internal/server/session_env_policy_test.go` | 131 |  |  |
| `internal/server/session_env_startup_test.go` | 433 |  |  |
| `internal/server/session_env_test.go` | 583 | 7 |  |
| `internal/server/session_env_unix_test.go` | 96 | 2 |  |
| `internal/server/session_env_windows_test.go` | 164 | 2 |  |
| `internal/server/stage3_ext_test.go` | 505 |  |  |
| `internal/server/sudo_kill_test.go` | 150 | 4 |  |
| `internal/server/sudo_test.go` | 428 | 204 |  |
| `internal/server/svc_control_linux_test.go` | 37 |  |  |
| `internal/server/svc_status_test.go` | 37 |  |  |
| `internal/server/symlink_test.go` | 163 |  |  |
| `internal/server/sysinvestigation_test.go` | 382 | 79 |  |
| `internal/server/tools_test.go` | 267 | 1 |  |
| `internal/server/zombie_unix_test.go` | 15 |  |  |
| `internal/session/approve.go` | 359 |  |  |
| `internal/session/approve_test.go` | 251 |  |  |
| `internal/session/audit_test.go` | 48 |  |  |
| `internal/session/cmd.go` | 453 |  |  |
| `internal/session/compress_test.go` | 102 |  |  |
| `internal/session/confirm.go` | 138 |  |  |
| `internal/session/confirm_stale_test.go` | 198 |  |  |
| `internal/session/logs_test.go` | 654 | 9 |  |
| `internal/session/longpath_unix_test.go` | 116 |  |  |
| `internal/session/os_unix.go` | 103 |  |  |
| `internal/session/os_windows.go` | 191 |  |  |
| `internal/session/reconnect_test.go` | 68 |  |  |
| `internal/session/session.go` | 287 |  |  |
| `internal/session/session_test.go` | 614 | 402 |  |
| `internal/session/start.go` | 372 |  |  |
| `internal/session/start_name_test.go` | 43 |  |  |
| `internal/session/toolscache_test.go` | 177 |  |  |
| `internal/sessionenv/capture_cleanup_unix.go` | 7 |  |  |
| `internal/sessionenv/capture_cleanup_windows.go` | 20 |  |  |
| `internal/sessionenv/capture_test.go` | 224 |  |  |
| `internal/sessionenv/diff.go` | 163 |  |  |
| `internal/sessionenv/diff_test.go` | 78 |  |  |
| `internal/sessionenv/sessionenv.go` | 186 |  |  |
| `internal/sessionenv/store.go` | 162 |  |  |
| `internal/sessionenv/store_state_test.go` | 49 |  |  |
| `internal/sessionenv/store_test.go` | 114 |  |  |
| `internal/skilllib/doc.go` | 4 |  |  |
| `internal/skilllib/skilllib_test.go` | 81 |  |  |
| `internal/sshpass/askpass.go` | 268 |  |  |
| `internal/sshpass/caller.go` | 82 |  |  |
| `internal/sshpass/caller_darwin.go` | 12 |  |  |
| `internal/sshpass/caller_linux.go` | 11 |  |  |
| `internal/sshpass/caller_other.go` | 11 |  |  |
| `internal/sshpass/caller_self_test.go` | 51 |  |  |
| `internal/sshpass/caller_test.go` | 368 |  |  |
| `internal/sshpass/caller_windows.go` | 32 |  |  |
| `internal/sshpass/cli.go` | 171 |  |  |
| `internal/sshpass/env.go` | 127 |  |  |
| `internal/sshpass/exec_unix.go` | 22 |  |  |
| `internal/sshpass/exec_windows.go` | 33 |  |  |
| `internal/sshpass/firstuse_test.go` | 56 |  |  |
| `internal/sshpass/ppid_other.go` | 24 |  |  |
| `internal/sshpass/ppid_windows.go` | 98 |  |  |
| `internal/sshpass/procname_darwin.go` | 29 |  |  |
| `internal/sshpass/procname_linux.go` | 34 |  |  |
| `internal/sshpass/procname_other.go` | 8 |  |  |
| `internal/sshpass/protect_other.go` | 9 |  |  |
| `internal/sshpass/protect_windows.go` | 53 |  |  |
| `internal/sshpass/protect_windows_test.go` | 40 |  |  |
| `internal/sshpass/ssh.go` | 180 |  |  |
| `internal/sshpass/sshpass_test.go` | 434 |  |  |
| `internal/sshpass/store.go` | 200 |  |  |
| `internal/sshpass/store_perm_unix_test.go` | 72 |  |  |
| `internal/sshpass/store_perm_windows_test.go` | 51 |  |  |
| `internal/sshpass/wrapper_self_test.go` | 119 |  |  |
| `internal/term/flush_darwin.go` | 12 |  |  |
| `internal/term/flush_linux.go` | 12 |  |  |
| `internal/term/flush_other.go` | 8 |  |  |
| `internal/term/flush_unix_test.go` | 125 |  |  |
| `internal/term/prompt_other.go` | 9 |  |  |
| `internal/term/prompt_unix.go` | 72 |  |  |
| `internal/term/prompt_windows.go` | 79 |  |  |
| `internal/term/term.go` | 21 |  |  |
| `internal/term/term_unix.go` | 11 |  |  |
| `internal/term/term_windows.go` | 16 |  |  |
| `internal/term/term_windows_test.go` | 300 |  |  |
| `internal/term/termios_darwin.go` | 8 |  |  |
| `internal/term/termios_linux.go` | 8 |  |  |
| `internal/testutil/special_unix.go` | 17 |  |  |
| `internal/testutil/special_windows.go` | 10 |  |  |
| `internal/testutil/testutil.go` | 256 |  |  |
| `internal/textenc/align.go` | 201 |  |  |
| `internal/textenc/decode.go` | 117 |  |  |
| `internal/textenc/decode_test.go` | 109 |  |  |
| `internal/textenc/system_unix.go` | 34 |  |  |
| `internal/textenc/system_windows.go` | 24 |  |  |
| `internal/textenc/textenc.go` | 402 |  | [BL-029](#bl-029-読んだ改行種別をそのまま書き込みに渡せない), [BL-037](#bl-037-job_write-の入力変換失敗時は-close-が予約されない) |
| `internal/textenc/textenc_test.go` | 359 |  |  |
| `internal/textenc/writer.go` | 194 |  |  |
| `internal/tools/admin.go` | 567 |  | [BL-026](#bl-026-通信仕様の進捗通知欄から対応ツールと単位を把握できない) |
| `internal/tools/admin_fields_linux_test.go` | 68 |  |  |
| `internal/tools/admin_fields_test.go` | 43 |  |  |
| `internal/tools/admin_host.go` | 53 |  |  |
| `internal/tools/admin_host_test.go` | 27 |  |  |
| `internal/tools/admin_journal_linux_test.go` | 188 |  |  |
| `internal/tools/admin_linux.go` | 621 |  |  |
| `internal/tools/admin_linux_test.go` | 71 |  |  |
| `internal/tools/admin_logtimeout_linux_test.go` | 36 |  |  |
| `internal/tools/admin_logtimeout_test.go` | 28 |  |  |
| `internal/tools/admin_other.go` | 30 |  |  |
| `internal/tools/admin_scan_test.go` | 94 |  |  |
| `internal/tools/admin_svc_linux_test.go` | 120 |  |  |
| `internal/tools/admin_svc_other_test.go` | 7 |  |  |
| `internal/tools/admin_svc_windows_test.go` | 304 |  |  |
| `internal/tools/admin_windows.go` | 532 |  |  |
| `internal/tools/admin_windows_test.go` | 114 |  |  |
| `internal/tools/ansi.go` | 99 |  |  |
| `internal/tools/ansi_test.go` | 23 |  |  |
| `internal/tools/archive.go` | 688 | 454 | [BL-010](#bl-010-アーカイブとコンテナログで検索式の変換が重複する) |
| `internal/tools/archive_test.go` | 448 |  |  |
| `internal/tools/args.go` | 167 |  |  |
| `internal/tools/args_test.go` | 105 |  |  |
| `internal/tools/atomic.go` | 100 |  |  |
| `internal/tools/atomic_unix.go` | 31 |  |  |
| `internal/tools/atomic_windows.go` | 9 |  |  |
| `internal/tools/audit_args_test.go` | 67 |  |  |
| `internal/tools/audit_hardening_test.go` | 96 |  |  |
| `internal/tools/batch.go` | 229 |  |  |
| `internal/tools/catalog_test.go` | 17 |  |  |
| `internal/tools/cgroup_linux.go` | 299 |  |  |
| `internal/tools/cgroup_linux_test.go` | 219 |  |  |
| `internal/tools/complete.go` | 109 |  |  |
| `internal/tools/compress.go` | 78 |  |  |
| `internal/tools/compress_test.go` | 293 |  |  |
| `internal/tools/confirm_clip_test.go` | 38 |  |  |
| `internal/tools/confirm_state_test.go` | 103 |  |  |
| `internal/tools/container.go` | 430 | 265 | [BL-010](#bl-010-アーカイブとコンテナログで検索式の変換が重複する) |
| `internal/tools/container_engine.go` | 185 |  |  |
| `internal/tools/container_test.go` | 360 |  |  |
| `internal/tools/cpupercent.go` | 42 |  |  |
| `internal/tools/cpupercent_test.go` | 206 |  |  |
| `internal/tools/cpuusage.go` | 96 |  |  |
| `internal/tools/cpuusage_test.go` | 111 |  |  |
| `internal/tools/crossdev_unix.go` | 11 |  |  |
| `internal/tools/crossdev_windows.go` | 12 |  |  |
| `internal/tools/data_query.go` | 382 |  |  |
| `internal/tools/data_query_test.go` | 170 |  |  |
| `internal/tools/diff.go` | 379 |  |  |
| `internal/tools/diff_test.go` | 198 |  |  |
| `internal/tools/diskfree_unix.go` | 8 |  |  |
| `internal/tools/diskfree_windows.go` | 6 |  |  |
| `internal/tools/diskio.go` | 129 |  |  |
| `internal/tools/diskio_linux.go` | 12 |  |  |
| `internal/tools/diskio_other.go` | 6 |  |  |
| `internal/tools/diskio_test.go` | 138 |  |  |
| `internal/tools/diskio_windows.go` | 72 |  |  |
| `internal/tools/edit.go` | 434 |  | [BL-038](#bl-038-一括置換の結果で行番号と抜粋の上限が案内されない) |
| `internal/tools/edit_diff.go` | 281 |  |  |
| `internal/tools/edit_diff_test.go` | 94 |  |  |
| `internal/tools/env.go` | 402 |  |  |
| `internal/tools/env_test.go` | 323 |  |  |
| `internal/tools/exec.go` | 733 |  | [BL-014](#bl-014-入力が送信中でも未送信と読めるコメントがある), [BL-021](#bl-021-ジョブの終了を待つ手順だけでは最終出力を読み切れない), [BL-023](#bl-023-タイムアウトの既定値と上限の適用先が曖昧である), [BL-026](#bl-026-通信仕様の進捗通知欄から対応ツールと単位を把握できない), [BL-036](#bl-036-windows-の標準入力が常に-utf-8-になるように読める), [BL-037](#bl-037-job_write-の入力変換失敗時は-close-が予約されない) |
| `internal/tools/exec_jobwrite_test.go` | 132 |  |  |
| `internal/tools/exec_limit.go` | 68 |  |  |
| `internal/tools/exec_limit_test.go` | 219 |  |  |
| `internal/tools/exec_until_test.go` | 166 |  |  |
| `internal/tools/file_resource.go` | 221 |  | [BL-002](#bl-002-リソース判定で不正な-utf-8-が置換文字に変わる), [BL-008](#bl-008-テスト専用の転送関数と状態参照が本体に混在する), [BL-012](#bl-012-ファイル形式の判定と本文の取得で同じパスを開き直す) |
| `internal/tools/file_resource_test.go` | 50 |  |  |
| `internal/tools/files.go` | 279 | 139 | [BL-005](#bl-005-読み取りと一覧取得が要求の取り消しを参照しない), [BL-011](#bl-011-ファイル種別の外部表記を別々に定義している) |
| `internal/tools/files_mod_time_test.go` | 171 |  |  |
| `internal/tools/files_read.go` | 580 |  | [BL-001](#bl-001-長い行の末尾が欠けても全文取得と判定される), [BL-003](#bl-003-小さい読み取り幅で継続すると日本語を復元できない), [BL-004](#bl-004-行範囲の終了位置があふれると同じ開始行を返す), [BL-005](#bl-005-読み取りと一覧取得が要求の取り消しを参照しない), [BL-012](#bl-012-ファイル形式の判定と本文の取得で同じパスを開き直す) |
| `internal/tools/files_write.go` | 285 |  | [BL-028](#bl-028-分割転送で先頭から-offset-を指定すると古い末尾が残る), [BL-029](#bl-029-読んだ改行種別をそのまま書き込みに渡せない) |
| `internal/tools/fs_du.go` | 264 |  |  |
| `internal/tools/fs_du_test.go` | 180 |  |  |
| `internal/tools/fs_du_unix.go` | 17 |  |  |
| `internal/tools/fs_du_windows.go` | 6 |  |  |
| `internal/tools/fsops.go` | 639 |  | [BL-026](#bl-026-通信仕様の進捗通知欄から対応ツールと単位を把握できない) |
| `internal/tools/fsops_cancel_test.go` | 93 |  |  |
| `internal/tools/fsops_entry_test.go` | 196 | 19 |  |
| `internal/tools/fsops_links_test.go` | 135 |  |  |
| `internal/tools/fsstat_test.go` | 53 |  |  |
| `internal/tools/gitignore.go` | 167 |  |  |
| `internal/tools/gitignore_test.go` | 114 |  |  |
| `internal/tools/glob.go` | 103 |  |  |
| `internal/tools/glob_test.go` | 66 |  |  |
| `internal/tools/godebug_test.go` | 60 |  |  |
| `internal/tools/help.go` | 199 |  | [BL-030](#bl-030-初期化時の推奨手順に非公開のツールが含まれる), [BL-031](#bl-031-制限の確認先として-policy-を開いても現在の設定が出ない), [BL-032](#bl-032-転送ツールの有無から接続方式や互換性を誤診する), [BL-034](#bl-034-全トピックの取得量が表示される出力上限を超える) |
| `internal/tools/help_env_test.go` | 85 |  |  |
| `internal/tools/help_overview_test.go` | 17 |  |  |
| `internal/tools/help_redact_test.go` | 50 |  |  |
| `internal/tools/help_schema_test.go` | 217 |  |  |
| `internal/tools/listen_linux.go` | 143 |  |  |
| `internal/tools/listen_linux_test.go` | 121 |  |  |
| `internal/tools/listen_other.go` | 12 |  |  |
| `internal/tools/listen_windows.go` | 69 |  |  |
| `internal/tools/log_file.go` | 452 |  |  |
| `internal/tools/log_file_test.go` | 295 |  |  |
| `internal/tools/log_follow.go` | 442 |  |  |
| `internal/tools/log_follow_test.go` | 222 |  |  |
| `internal/tools/log_merge.go` | 394 |  |  |
| `internal/tools/log_merge_test.go` | 271 |  |  |
| `internal/tools/log_time.go` | 155 |  |  |
| `internal/tools/main_test.go` | 32 |  |  |
| `internal/tools/net.go` | 44 |  |  |
| `internal/tools/net_check.go` | 242 |  |  |
| `internal/tools/net_config.go` | 249 |  |  |
| `internal/tools/net_config_linux.go` | 128 |  |  |
| `internal/tools/net_config_linux_test.go` | 60 |  |  |
| `internal/tools/net_config_other.go` | 12 |  |  |
| `internal/tools/net_config_test.go` | 101 |  |  |
| `internal/tools/net_config_windows.go` | 32 |  |  |
| `internal/tools/net_conn.go` | 186 |  | [BL-035](#bl-035-一覧の件数上限がトピックによって異なる) |
| `internal/tools/net_conn_linux.go` | 117 |  |  |
| `internal/tools/net_conn_linux_test.go` | 58 |  |  |
| `internal/tools/net_conn_other.go` | 12 |  |  |
| `internal/tools/net_conn_test.go` | 66 |  |  |
| `internal/tools/net_conn_windows.go` | 17 |  |  |
| `internal/tools/net_connect_to_test.go` | 167 |  |  |
| `internal/tools/net_dns.go` | 181 |  |  |
| `internal/tools/net_dns_test.go` | 288 |  |  |
| `internal/tools/net_exchange.go` | 234 |  |  |
| `internal/tools/net_exchange_read_test.go` | 252 |  |  |
| `internal/tools/net_exchange_test.go` | 61 |  |  |
| `internal/tools/net_exchange_unix_test.go` | 48 |  |  |
| `internal/tools/net_http.go` | 663 |  |  |
| `internal/tools/net_http_test.go` | 94 |  |  |
| `internal/tools/net_stats_linux.go` | 43 |  |  |
| `internal/tools/net_stats_linux_test.go` | 33 |  |  |
| `internal/tools/net_stats_other.go` | 8 |  |  |
| `internal/tools/net_stats_test.go` | 61 |  |  |
| `internal/tools/net_stats_windows.go` | 31 |  |  |
| `internal/tools/net_stats_windows_test.go` | 15 |  |  |
| `internal/tools/net_system.go` | 170 |  |  |
| `internal/tools/net_tls.go` | 287 |  |  |
| `internal/tools/net_tls_info_test.go` | 119 |  |  |
| `internal/tools/net_tls_test.go` | 420 |  |  |
| `internal/tools/net_unresolved_test.go` | 256 | 20 |  |
| `internal/tools/notify.go` | 208 |  |  |
| `internal/tools/notify_test.go` | 152 |  |  |
| `internal/tools/pager.go` | 99 |  | [BL-035](#bl-035-一覧の件数上限がトピックによって異なる) |
| `internal/tools/pager_slice_test.go` | 36 |  |  |
| `internal/tools/pager_test.go` | 93 |  |  |
| `internal/tools/policy.go` | 378 |  |  |
| `internal/tools/proc_inspect.go` | 164 |  |  |
| `internal/tools/proc_inspect_linux.go` | 199 |  |  |
| `internal/tools/proc_inspect_linux_test.go` | 152 |  |  |
| `internal/tools/proc_inspect_other.go` | 12 |  |  |
| `internal/tools/proc_inspect_test.go` | 22 |  |  |
| `internal/tools/proc_inspect_windows.go` | 100 |  |  |
| `internal/tools/processes_linux.go` | 98 |  |  |
| `internal/tools/processes_other.go` | 47 |  |  |
| `internal/tools/processes_windows.go` | 114 |  |  |
| `internal/tools/progress.go` | 192 |  |  |
| `internal/tools/progress_test.go` | 243 |  | [BL-026](#bl-026-通信仕様の進捗通知欄から対応ツールと単位を把握できない) |
| `internal/tools/prompts.go` | 230 |  |  |
| `internal/tools/prompts_test.go` | 106 |  |  |
| `internal/tools/register_sysinfo.go` | 32 |  |  |
| `internal/tools/registry.go` | 80 |  |  |
| `internal/tools/registry_other.go` | 26 |  |  |
| `internal/tools/registry_windows.go` | 356 |  |  |
| `internal/tools/sample.go` | 57 |  |  |
| `internal/tools/sample_test.go` | 73 |  |  |
| `internal/tools/sched.go` | 124 |  |  |
| `internal/tools/sched_cron.go` | 156 |  |  |
| `internal/tools/sched_systemd.go` | 147 |  |  |
| `internal/tools/sched_systemd_linux.go` | 64 |  |  |
| `internal/tools/sched_systemd_other.go` | 12 |  |  |
| `internal/tools/sched_tasks.go` | 117 |  |  |
| `internal/tools/sched_tasks_other.go` | 12 |  |  |
| `internal/tools/sched_tasks_windows.go` | 20 |  |  |
| `internal/tools/sched_test.go` | 230 |  |  |
| `internal/tools/search.go` | 151 |  |  |
| `internal/tools/search_cursor_test.go` | 227 |  |  |
| `internal/tools/search_find.go` | 171 |  |  |
| `internal/tools/search_grep.go` | 780 |  | [BL-008](#bl-008-テスト専用の転送関数と状態参照が本体に混在する), [BL-016](#bl-016-検索のページ再開条件が走査と結果整形にまたがる) |
| `internal/tools/search_manifest.go` | 117 |  |  |
| `internal/tools/search_test.go` | 736 |  |  |
| `internal/tools/session_env_test.go` | 205 |  |  |
| `internal/tools/shells_test.go` | 30 |  |  |
| `internal/tools/sqlite_query.go` | 446 |  |  |
| `internal/tools/sqlite_query_test.go` | 240 |  |  |
| `internal/tools/sysinfo_linux.go` | 171 |  |  |
| `internal/tools/sysinfo_linux_test.go` | 72 |  |  |
| `internal/tools/sysinfo_other.go` | 12 |  |  |
| `internal/tools/sysinfo_windows.go` | 71 |  |  |
| `internal/tools/system.go` | 510 |  | [BL-024](#bl-024-sys_get_info-の出力表に-deny_private-の有無が載っていない) |
| `internal/tools/system_ext_test.go` | 59 |  |  |
| `internal/tools/system_test.go` | 13 |  |  |
| `internal/tools/target.go` | 729 |  |  |
| `internal/tools/target_darwin.go` | 28 |  |  |
| `internal/tools/target_linux.go` | 22 |  |  |
| `internal/tools/target_otherunix.go` | 22 |  |  |
| `internal/tools/target_test.go` | 703 | 362 |  |
| `internal/tools/target_unix.go` | 51 |  |  |
| `internal/tools/target_unix_test.go` | 127 |  |  |
| `internal/tools/target_windows.go` | 115 |  |  |
| `internal/tools/target_windows_test.go` | 52 |  |  |
| `internal/tools/textlines.go` | 163 | 101 | [BL-012](#bl-012-ファイル形式の判定と本文の取得で同じパスを開き直す) |
| `internal/tools/time_arg.go` | 27 |  |  |
| `internal/tools/tools.go` | 389 |  | [BL-030](#bl-030-初期化時の推奨手順に非公開のツールが含まれる) |
| `internal/transfer/client.go` | 365 |  |  |
| `internal/transfer/proto.go` | 286 |  |  |
| `internal/transfer/target.go` | 790 | 209 | [BL-009](#bl-009-転送結果の構築関数が未使用の送信先を要求する), [BL-011](#bl-011-ファイル種別の外部表記を別々に定義している) |
| `internal/transfer/transfer_test.go` | 924 |  |  |
| `internal/version/version.go` | 5 |  |  |
| `internal/wire/wire.go` | 61 |  |  |
| `scripts/check-completion.ps1` | 46 |  |  |
| `scripts/check-completion.sh` | 128 |  |  |
| `scripts/measure-forward-share.sh` | 353 | 107 |  |
| `scripts/skill-lib/posix.sh` | 114 | 1 |  |

</details>

## BL-001 長い行の末尾が欠けても全文取得と判定される

### 概要と問題点

UTF-8 のファイルに ASCII の a を 65,536 個、続けて「日abc」と改行を保存します。合計 65,543 バイトです。出力上限を既定の 65,536 バイトにして fs_read に line_start=1 を渡すと、返るのは a だけです。それでも eof=true、truncated=false となり、元ファイル全体の sha256 が付きます。tail_lines=1 でも欠落を通知しません。末尾指定では仕様どおりハッシュは付きません。

readLine は上限より 1 バイト多く保持し、残りを改行まで読み捨てます。余分な 1 バイトは「日」の先頭なので trimPartialRune が削ります。変換後の長さは上限と等しくなり、上限超過を検出できません。入力を最後まで消費したことと、選択した行を欠落なく返したことを独立に判定する必要があります。

### 経緯と見送り理由

行指定と末尾指定の両方で内部ハンドラーを実行して再現しました。docs/ja/tools.md の fs_read は上限による欠落を truncated で通知し、全文を取得した場合にハッシュを返すと定めています。両経路で同じ欠落情報を扱えるようにする必要があります。

### 影響範囲とリスク

AI が取得内容に修正を加え、expect_sha256 を付けて全文を書き戻す場合に影響します。元ファイルに他の変更がなければハッシュは一致するため、欠けた「日abc」と改行の復元には役立ちません。書き戻しによる消失は想定される結果で、実ファイルの上書きは行っていません。

### 推奨される対応策

保持しなかった入力の有無を readLine から返し、文字境界調整で落とした分も含めて判定します。末尾指定では各行に欠落情報を持たせ、対象に残った行について集計します。

**完了条件**　再現入力で truncated=true、sha256 なしを確認します。上限にちょうど収まる行、終端改行なし、途中で切れる 2〜4 バイト文字、長い先行行の後に短い最終行だけを選ぶ場合も確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-008](261221-refactoring-iteration1-discussion.md#q-008-bl-001-長い行の欠落の通知方法) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 2 (ファイルの読み取り) で対処しました ([#357](https://github.com/Hondarer/backscratcher-mcp/pull/357))。

**参照箇所**　[internal/tools/files_read.go](../../../internal/tools/files_read.go)（213–275,392–477 行）

## BL-002 リソース判定で不正な UTF-8 が置換文字に変わる

### 概要と問題点

ASCII の a を 8,191 個と 0xff を 1 バイト並べたファイルを読み取ると、fileResource は末尾が「�」のテキスト 8,194 バイトを返し、blob は空でした。a を 8,190 個に減らすと 8,191 バイトの blob が返ります。どちらの末尾も UTF-8 の文字を構成できない値です。

looksLikeText は先頭 8 KiB を満たした場合だけ、UTF-8 として妥当になるまで末尾を最大 4 バイト削ります。正常な文字の途中で標本が終わる場合を救う処理が、不正なバイトまで取り除きます。docs/ja/reference.md の先頭 8 KiB の判定基準では、この入力は blob に該当します。

### 経緯と見送り理由

形式判定関数とリソース応答を組み立てる関数の両方で確認しました。8,193 バイト目以降の不正な値は判定対象外です。ファイル全体の検査に広げると読み取り量と仕様が変わります。

### 影響範囲とリスク

バイナリを取得して保存・比較するクライアントは、置換後の文字列から元の 0xff を復元できません。拡張子から MIME を決める前に text と blob が分岐するため、拡張子を変えても判定の原因は残ります。

### 推奨される対応策

有効な文字を順に検査し、標本末尾にある未完の文字だけ続きを最大 3 バイト確認します。不正な先頭バイト、孤立した継続バイト、実際のファイル末尾で途切れた文字は blob とします。

**完了条件**　8,191、8,192 バイトの両入力で blob が元のバイト列と一致すること、境界をまたいで完成する「日」は text になること、NUL を含む入力は blob のままであることを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-009](261221-refactoring-iteration1-discussion.md#q-009-bl-002-標本末尾の-utf-8-判定)、[Q-050](261221-refactoring-iteration1-discussion.md#q-050-bl-002-と-bl-012-の形式判定の標本) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 2 (ファイルの読み取り) で対処しました ([#357](https://github.com/Hondarer/backscratcher-mcp/pull/357))。

**参照箇所**　[internal/tools/file_resource.go](../../../internal/tools/file_resource.go)（116–173,195–220 行）

## BL-003 小さい読み取り幅で継続すると日本語を復元できない

### 概要と問題点

UTF-8 の「日本語」に charset=utf-8、max_bytes=1 を指定すると、初回は「�」と next_offset=1、続いて offset=1 で読むと「�」と next_offset=4 になります。返された位置を忠実に使っても「日」が復元できません。

DecodePrefix が完全な文字を 1 つも返せないとき、実際には続きがあっても末尾として再度変換します。次回は PartialPrefix が文字途中の残りを飛ばします。利用者が文字途中を指定した場合の仕様が、サーバー自身の返した継続位置にも適用されます。

### 経緯と見送り理由

連続した 2 回の内部呼び出しで再現しました。日英のツール仕様と内蔵の files は、分割時に末尾の不完全な文字を次回に回すと明記しています。正常な文字を置換して位置を進める結果はこの保証と矛盾します。1 文字の必要幅が max_bytes を超えるときにどのエラーを返すかは別途決める必要があります。

### 影響範囲とリスク

小さな固定幅でログを読むクライアントでは、正常なテキストに置換文字が混入します。消費量を単に 0 にすると、同じ位置を繰り返すクライアントが停止できません。

### 推奨される対応策

上限を守り、完全な文字が 1 つも入らないときは読み取り幅の拡大を促すエラーを返す案を推奨します。実際の EOF にある壊れた文字とは区別します。

**完了条件**　1、2、3 バイト幅で「日本語」を読み、失敗時に同じ位置から幅を広げて復元できること、正常な継続位置が必ず進むことを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-010](261221-refactoring-iteration1-discussion.md#q-010-bl-003-1-文字が読み取り幅に収まらない場合) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 2 (ファイルの読み取り) で対処しました ([#357](https://github.com/Hondarer/backscratcher-mcp/pull/357))。

**参照箇所**　[internal/tools/files_read.go](../../../internal/tools/files_read.go)（492–548 行）、[日本語版](../../ja/tools.md)・[英語版](../../en/tools.md)（199–201 行）、[files](../../../internal/tools/help/files.md)（12 行）

## BL-004 行範囲の終了位置があふれると同じ開始行を返す

### 概要と問題点

64 ビット環境で abc と改行を含むファイルに line_start=1、max_lines=9223372036854775807 を渡すと、エラーなしで本文は空、eof=false、next_line=1 になりました。

ループ条件に使う line_start と件数の和が int の最大値を超えて負になり、1 行目から条件を満たしません。有効な要求なら最初の行を返し、受理できない範囲なら入力エラーを示す必要があります。

### 経緯と見送り理由

Go の構造体を直接渡して確認しました。MCP の数値変換やスキーマ検証を経て同じ値が届くかは未検証です。通常の件数での発生は確認していません。

### 影響範囲とリスク

最大値を無制限の代用とする呼び出し元が next_line を使い続けると、空の応答を繰り返す可能性があります。

### 推奨される対応策

開始行まで読み飛ばす処理と残り件数による終了判定を分けます。入力範囲を制限する場合は利用者に見える制約として明示します。

**完了条件**　最大値、最大値の直前、通常の 1 行指定、ファイル末尾より後の開始を試し、同じ行を再要求させる空応答がないことを確認します。MCP 経由の受理範囲も調べます。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-011](261221-refactoring-iteration1-discussion.md#q-011-bl-004-行範囲の終了位置のあふれ)、[Q-046](261221-refactoring-iteration1-discussion.md#q-046-max_lines-の上限の値)、[Q-049](261221-refactoring-iteration1-discussion.md#q-049-上限を超える指定の扱いの統一)、[Q-053](261221-refactoring-iteration1-discussion.md#q-053-負の数の指定の扱い) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 2 (ファイルの読み取り) で対処しました ([#357](https://github.com/Hondarer/backscratcher-mcp/pull/357)、[#358](https://github.com/Hondarer/backscratcher-mcp/pull/358))。

**参照箇所**　[internal/tools/files_read.go](../../../internal/tools/files_read.go)（225–274 行）

## BL-005 読み取りと一覧取得が要求の取り消しを参照しない

### 概要と問題点

取り消し済みの context を渡しても fsRead は abc と改行を通常どおり返し、fsList も空ディレクトリの一覧をエラーなしで返しました。両ハンドラーは引数の context を捨てています。

行指定では開始位置までの読み飛ばしや長い行の読み捨てがあり、末尾の行番号を求める場合には改行数の集計もあります。fsList は os.ReadDir 後に項目ごとに Info を取ります。出力件数やバイト数を絞っても途中の作業量は比例して減りません。

### 経緯と見送り理由

取り消し済みの直接呼び出しと反復箇所を確認しました。docs/ja/development.md の長時間処理のキャンセル方針に照らし、実行中の取り消しから停止までの時間と MCP 側の応答は追加検証が必要です。

### 影響範囲とリスク

大きなログや遅い共有ディレクトリで利用者が要求を取り消して再試行すると、古い要求と新しい要求が同じストレージを読み続ける可能性があります。負荷の実測はしていません。

### 推奨される対応策

処理開始時と一定量の読み取りごとに ctx.Err() を確認します。行境界だけの確認では改行のないファイルに効きません。既に開始した OS 呼び出しが戻るまでの待機は別に扱います。

**完了条件**　取り消し済みの要求、長い 1 行の途中、項目列挙中の取り消しを分けて試し、以後の読み取りや属性取得が止まり、ファイルが閉じられることを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-012](261221-refactoring-iteration1-discussion.md#q-012-bl-005-取り消しを確認する対象)、[Q-051](261221-refactoring-iteration1-discussion.md#q-051-取り消しを確認する範囲) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 2 (ファイルの読み取り) で対処しました ([#357](https://github.com/Hondarer/backscratcher-mcp/pull/357)、[#360](https://github.com/Hondarer/backscratcher-mcp/pull/360))。

**参照箇所**　[internal/tools/files_read.go](../../../internal/tools/files_read.go)（62,228,335,392,463 行）、[internal/tools/files.go](../../../internal/tools/files.go)（169–193 行）

## BL-006 監査集計の保留中に記録を無効化すると panic が起きる

### 概要と問題点

SetRecord に記録関数を渡し、同じ集計期間内に Add を 2 回呼びます。初回は即時記録され、2 回目は保留されます。ここで SetRecord(nil) を呼ぶと、その後の tick と Close のどちらでも nil 関数呼び出しによる panic を再現できます。

Add は記録関数の有無を確認しますが、tick と Close は保留件数があれば関数が残っていると仮定しています。排他制御があっても、この順序は単一の実行経路で成立します。

### 経緯と見送り理由

After をテスト用関数に差し替え、タイマー処理と終了処理を別の集計器で実行しました。現行のプロキシと DNS の呼び出し元では関数の設定のみを確認し、運用中に nil にする箇所は見つかりませんでした。

### 影響範囲とリスク

今後、設定の切り替えで集計を無効化すると、切り替え時点より遅れてプロセスが停止するおそれがあります。単純に nil を検査するだけでは保留していた監査件数が失われます。

### 推奨される対応策

途中変更が必要なら、無効化前に従来の記録先へ保留分を一度だけ渡し、タイマーを止める案を検討します。初期化専用にする場合は nil の扱いを含めて契約を明示します。

**完了条件**　保留なし、保留あり、無効化後のタイマー発火、Close の再呼び出し、再有効化で停止や二重記録がないことを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-014](261221-refactoring-iteration1-discussion.md#q-014-bl-006-記録関数の途中変更の契約)、[Q-048](261221-refactoring-iteration1-discussion.md#q-048-記録関数を初期化で固定するか) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 7 (保守の整理) で対処しました ([#359](https://github.com/Hondarer/backscratcher-mcp/pull/359))。

**参照箇所**　[internal/audit/tally.go](../../../internal/audit/tally.go)（27–88 行）、[internal/clientproxy/target.go](../../../internal/clientproxy/target.go)（90 行）、[internal/remotedns/target.go](../../../internal/remotedns/target.go)（269 行）

## BL-007 監査集計に利用されていない初期化経路がある

### 概要と問題点

NewTally は record だけを設定したポインターを返します。実際の 2 か所は構造体内に集計器を値で持ち、ゼロ値に SetRecord を呼んでいます。

初期化時に検査や既定値を追加するとき、コンストラクターだけを直しても運用中の集計器には反映されません。初期化の責任を 1 か所に集める余地があります。

### 経緯と見送り理由

Go テストを含めて NewTally の参照を検索し、定義以外の呼び出しは見つかりませんでした。BL-006 で設定変更の契約を見直す場合は残す入口の判断が変わります。

### 影響範囲とリスク

対象はプロキシ認証失敗と DNS の制限イベントの集計です。現時点で不要な処理が実行される証拠はありません。保守時に変更先を取り違えることが懸念です。

### 推奨される対応策

ゼロ値を維持するなら NewTally を削除します。初期化を必須にするなら両利用元も移し、未初期化時の Add と Close の扱いを決めます。

**完了条件**　両利用元で初回の即時記録、期間内の集計、終了時の残件記録が変わらないことを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-015](261221-refactoring-iteration1-discussion.md#q-015-bl-007-newtally-の扱い)、[Q-048](261221-refactoring-iteration1-discussion.md#q-048-記録関数を初期化で固定するか) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 7 (保守の整理) で対処しました ([#359](https://github.com/Hondarer/backscratcher-mcp/pull/359))。

**参照箇所**　[internal/audit/tally.go](../../../internal/audit/tally.go)（23–31 行）、[internal/clientproxy/target.go](../../../internal/clientproxy/target.go)（90 行）、[internal/remotedns/target.go](../../../internal/remotedns/target.go)（269 行）

## BL-008 テスト専用の転送関数と状態参照が本体に混在する

### 概要と問題点

buildArgs は buildArgsHints の助言を捨て、grepFile と grepFileMultiline は対応する Status 版の状態を捨てます。runningCount と idlePlainCount はロックを取得してテストが観測する件数を返します。RegisterGateway は空の許可・拒否規則で登録する省略形です。

本体の呼び出しが使う戻り値の一部をテスト用の入口が隠しています。検索結果だけを検証しても、走査状態の変化を見落とす可能性があります。件数取得用のロックはテストでも必要です。

### 経緯と見送り理由

各名前を実装とテストに分けて検索しました。FileResourceURI は internal/server/file_resource_test.go からも参照されます。単純に tools のテストファイルへ移すと別パッケージから参照できません。

### 影響範囲とリスク

引数や戻り値の追加時に、本体とテスト専用の呼び出しを両方保守する必要があります。一括削除すると、テストのコンパイルや並行実行時の安全な観測を損ないます。

### 推奨される対応策

転送だけの関数はテストから本体を直接呼ぶ形を検討します。件数取得はロックごと同じパッケージの _test.go へ移します。URI 生成は共有を維持し、インターフェース経由のメソッドも単純な参照数では削除しません。

**完了条件**　各パッケージと server のテストを実行し、特に引数の助言と検索状態を検証するケース、件数を並行して観測するケースを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-039](261221-refactoring-iteration1-discussion.md#q-039-bl-008-テスト専用関数の整理) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 7 (保守の整理) で対処しました ([#359](https://github.com/Hondarer/backscratcher-mcp/pull/359))。

**参照箇所**　[internal/cli/args.go](../../../internal/cli/args.go)（81 行）、[internal/jobs/jobs.go](../../../internal/jobs/jobs.go)（322 行）、[internal/clientproxy/gateway.go](../../../internal/clientproxy/gateway.go)（466 行）、[internal/tools/search_grep.go](../../../internal/tools/search_grep.go)（523,694 行）、[internal/remotedns/resolver.go](../../../internal/remotedns/resolver.go)（101 行）、[internal/tools/file_resource.go](../../../internal/tools/file_resource.go)（68 行）

## BL-009 転送結果の構築関数が未使用の送信先を要求する

### 概要と問題点

refuse、finish、ok は第 1 引数に *frameWriter を取りますが、いずれも名前が _ で書き込みを行いません。stat、mkdir、symlink、remove もこの引数を渡すために受け取っています。

refuse はヘッダー送信前の失敗として最終ヘッダーとトレーラーを作り、finish は送信済みヘッダーに続くトレーラーを作ります。Serve が監査を記録してから残りを送ります。run のコメントは戻る時点で報告済みと読め、実際の最終送信時点とずれています。

### 経緯と見送り理由

引数の参照先を Serve まで追跡しました。manifest、pull、push には途中で書き込む処理があり、操作関数すべてから一律に削除できません。

### 影響範囲とリスク

転送プロトコルを変更するとき、補助関数が既に送信したと誤認して最終応答を省いたり、逆にそこで送信を追加して二重応答にしたりするおそれがあります。現在の二重送信は確認していません。

### 推奨される対応策

結果だけを作る関数と、そのためだけに送信先を受け取る 4 操作から引数を外します。run と Serve のコメントに、どこまで送信済みかを明記します。

**完了条件**　ヘッダー前の拒否、ヘッダー後の失敗、成功、通信中断について、フレーム数・順序・監査記録と remove の removed 値を確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-027](261221-refactoring-iteration1-discussion.md#q-027-bl-009-転送結果の構築関数の引数) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 5 (書き込みと転送) で対処しました ([#361](https://github.com/Hondarer/backscratcher-mcp/pull/361))。

**参照箇所**　[internal/transfer/target.go](../../../internal/transfer/target.go)（109–132,169–206,657–790 行）

## BL-010 アーカイブとコンテナログで検索式の変換が重複する

### 概要と問題点

archive_read と container_logs はどちらも grep が空なら正規表現を作らず、case_sensitive が偽なら先頭に (?i) を付け、コンパイル失敗を同じ文言で返します。続いて文字コードを検証します。

同じログを稼働中のコンテナと保存済みアーカイブで調べる利用者には、同じ検索式の意味が一致することが重要です。現在は 2 か所を同じように変更しないと一致を維持できません。

### 経緯と見送り理由

連続行の比較で見つけました。現状の動作差は確認していません。前後のパス検証や取得条件には各ツール固有の制約があります。

### 影響範囲とリスク

片方だけ大小文字の既定値や不正な式の扱いが変わると、障害調査で同じ行を抽出できず、ログそのものが異なるように見えます。

### 推奨される対応策

検索式と大小文字指定から正規表現またはエラーを返す関数を共有します。入力元の検査、文字コード、行の取得方法は呼び出し元に残します。

**完了条件**　空文字、大小文字の両設定、式内のフラグ、不正な括弧を同じ入力表で両ツールに与え、一致行とエラーの内容を比較します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-040](261221-refactoring-iteration1-discussion.md#q-040-bl-010-検索式の変換の共有) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 7 (保守の整理) で対処しました ([#359](https://github.com/Hondarer/backscratcher-mcp/pull/359))。

**参照箇所**　[internal/tools/archive.go](../../../internal/tools/archive.go)（454–469 行）、[internal/tools/container.go](../../../internal/tools/container.go)（265–280 行）

## BL-011 ファイル種別の外部表記を別々に定義している

### 概要と問題点

両パッケージの fileType は同じ fs.FileMode を同じ順序で調べ、file、dir、symlink、other のいずれかに変換します。

ファイル一覧と転送前の情報取得では、同じ対象を同じ追跡条件で調べたときの種別が揃う必要があります。リンク自体を調べるか、リンク先を見るかはこの関数を呼ぶ前に決まります。

### 経緯と見送り理由

重複区間を比較し、現在の変換結果に差はありませんでした。共通処理の配置にはパッケージの依存方向を確認する必要があります。

### 影響範囲とリスク

一方だけ特殊ファイルの分類を変更すると、一覧で認識した種別と転送時の判定が一致しなくなります。属性全体を統合すると、リンク先の区切り文字や日時の表現まで変えるおそれがあります。

### 推奨される対応策

共通の下位パッケージに置けるなら種別変換だけを共有します。依存が増える場合は両者に同じ期待値のテストを用意する案もあります。

**完了条件**　通常ファイル、ディレクトリ、正常なリンク、切れたリンク、名前付きパイプについて、追跡指定と種別変換を分けて確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-028](261221-refactoring-iteration1-discussion.md#q-028-bl-011-ファイル種別変換の共有) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 5 (書き込みと転送) で対処しました ([#361](https://github.com/Hondarer/backscratcher-mcp/pull/361))。

**参照箇所**　[internal/tools/files.go](../../../internal/tools/files.go)（141–152 行）、[internal/transfer/target.go](../../../internal/transfer/target.go)（686–697 行）

## BL-012 ファイル形式の判定と本文の取得で同じパスを開き直す

### 概要と問題点

リソース取得は looksLikeText でファイルの先頭を読み、閉じてから fsRead で同じパスを再度開きます。fsRead と openRegular はそれぞれ、開く前の Stat と開いた後のファイルの Stat で通常ファイルかを検査します。

ログのローテーションなどで 2 回の open の間にファイルが置き換わると、古い内容で決めた形式で新しい内容を読みます。開く前の検査には名前付きパイプなどを避ける目的があり、開いた後の検査とは役割が異なります。

### 経緯と見送り理由

呼び出し経路を追って確認しました。置換タイミングを制御した実験は未実施です。通常ファイル以外のエラー文言も regularFile と requireRegular で異なります。

### 影響範囲とリスク

テキストからバイナリに入れ替わると、形式判定自体が正しくても置換文字が混入し得ます。BL-002 の判定修正だけではこの時間差は残ります。同じファイルへの直接の追記や上書きは別の問題です。

### 推奨される対応策

既に開いたファイルから形式を判定し、同じハンドルで本文を読む処理を切り出します。ポリシー確認、前後の種別検査、クローズの責任、監査とマスキングの適用位置を維持します。

**完了条件**　判定後にパスを差し替えても同一のファイルから読むこと、先頭の二重消費がないこと、ディレクトリや特殊ファイルの拒否、失敗時のクローズを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-013](261221-refactoring-iteration1-discussion.md#q-013-bl-012-形式判定と本文取得の同一ハンドル化)、[Q-050](261221-refactoring-iteration1-discussion.md#q-050-bl-002-と-bl-012-の形式判定の標本) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 2 (ファイルの読み取り) で対処しました ([#357](https://github.com/Hondarer/backscratcher-mcp/pull/357))。

**参照箇所**　[internal/tools/file_resource.go](../../../internal/tools/file_resource.go)（131–145,195–220 行）、[internal/tools/files_read.go](../../../internal/tools/files_read.go)（62–82,165–184 行）、[internal/tools/textlines.go](../../../internal/tools/textlines.go)（25–66 行）

## BL-013 接続状態の確認と削除で対象パスの選択処理が重複する

### 概要と問題点

どちらも明示パスを safe_path で検査し、省略時は route、os、persistent を使って default_paths を呼びます。候補を順に検査して不正なものを警告付きで除外し、空になれば終了します。

確認した場所と削除を試みる場所の対応は、利用者が削除前に対象を把握するうえで重要です。個々の検査関数は共有されていても、候補の選択順や失敗時の扱いは二重に記述されています。

### 経緯と見送り理由

両スクリプトの一致区間を比較しました。現時点で対象の食い違いは確認していません。配布用の共通ライブラリ複製と、この 2 コマンド内の重複は区別しています。

### 影響範囲とリスク

新しい配置先を片方だけに追加すると、確認できたインストールが削除後にも残ったり、確認一覧に出ない場所が削除候補になったりする可能性があります。

### 推奨される対応策

候補列挙と検証を接続スキル内で共有します。検査結果の表示、実際の削除、purge による追加処理は各コマンドに残します。

**完了条件**　実際の削除を行わずに候補を比較します。明示パス不正時の終了値 2、既定候補なしの 1、不正候補と有効候補が混在した場合の警告と順序を確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-041](261221-refactoring-iteration1-discussion.md#q-041-bl-013-接続スキルの候補選択の共有) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 7 (保守の整理) で対処しました ([#359](https://github.com/Hondarer/backscratcher-mcp/pull/359))。

**参照箇所**　[.agents/skills/backscratcher-connect/scripts/status.sh](../../../.agents/skills/backscratcher-connect/scripts/status.sh)（51–73 行）、[.agents/skills/backscratcher-connect/scripts/uninstall.sh](../../../.agents/skills/backscratcher-connect/scripts/uninstall.sh)（58–80 行）

## BL-014 入力が送信中でも未送信と読めるコメントがある

### 概要と問題点

jobWrite は j.Write のエラー分岐に This input was not sent. と記載しています。先行入力がまだ書き込み中のまま待ち時間を使い切った場合には該当しますが、今回の送信を開始した後の期限切れにも同じ分岐を通ります。

Job.Write は 10 秒を先行入力の待機と今回の送信で共有します。今回の送信が始まっていれば残りをバックグラウンドで書き続けます。待機中の期限切れ直後に先行入力が完了し、今回の送信が始まる経路もあります。

### 経緯と見送り理由

docs/ja/tools.md の job_write と stdinStillWriting、stdinNotRead のメッセージを照合しました。現行の利用者向け説明は両者を区別しており、確認した不一致は内部コメントです。

### 影響範囲とリスク

将来このコメントを根拠にエラー時の自動再送を加えると、対話型ジョブに同じ行を二度送る可能性があります。close 指定時には既に進行中の書き込み後に EOF が予約される点も重要です。

### 推奨される対応策

コメントを未送信と送信継続の条件に分け、close の意味を併記します。コメント修正のためにタイムアウト値や再送動作を変更する必要はありません。

**完了条件**　先行入力待ち、今回の送信開始後、close 同時指定を分け、入力の重複がなく、進行中のデータの後に EOF が届くことを既存テストと照合します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-021](261221-refactoring-iteration1-discussion.md#q-021-bl-014-job_write-のコメント修正) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 4 (ジョブ) で対処しました ([#360](https://github.com/Hondarer/backscratcher-mcp/pull/360))。

**参照箇所**　[internal/tools/exec.go](../../../internal/tools/exec.go)（425–440 行）、[internal/jobs/jobs.go](../../../internal/jobs/jobs.go)（555–615 行）

## BL-015 ブリッジの接続と子プロセス終了の責任を追いにくい

### 概要と問題点

同じファイルに Options の既定値と引数確認、コマンド起動、通信路、Relay の接続・終了、ツールやリソースの中継があります。子プロセスには Connect と OpenStream の入口があり、processStream.Close は一度だけ書き込み側を閉じます。

入力を閉じる操作には子プロセスの終了待ち、終了要求、強制終了までが含まれます。通信路の Close を追うには processInput.Close まで読み、さらに Relay の終了処理と照らす必要があります。

### 経緯と見送り理由

起動と停止の経路を比較して抽出しました。現在の終了漏れは確認していません。再接続や終了待ちの意味を維持しながら責務ごとに移す必要があります。

### 影響範囲とリスク

接続方式を追加する際に終了処理を別に実装すると、一方だけ終了待ちが抜けたり二重に終了処理を始めたりする可能性があります。引数の変更と通信処理の変更も同じファイルに集中します。

### 推奨される対応策

まず commandTransport、process、processStream、processInput と終了待ち定数を同じパッケージの専用ファイルへ移します。次にフラグ処理と中継処理を分け、Relay の生成・接続・終了は一緒に読めるようにします。

**完了条件**　通常終了、入力を閉じても終了しない子、二重 Close、再接続後の旧プロセス終了について、移動前後の終了順と戻り値を比較します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-042](261221-refactoring-iteration1-discussion.md#q-042-bl-015-ブリッジのファイル分割) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 7 (保守の整理) で対処しました ([#359](https://github.com/Hondarer/backscratcher-mcp/pull/359))。

**参照箇所**　[internal/bridge/bridge.go](../../../internal/bridge/bridge.go)（77–355,403–536,607–845,1000–1058 行）

## BL-016 検索のページ再開条件が走査と結果整形にまたがる

### 概要と問題点

searchGrep は検索の走査と出力制限を扱い、nextGrepCursor はグループ化前の最後の一致位置から再開情報を作ります。内容検索ではパスと行番号に加えて同一行の件数 Dup が必要です。ファイル単位の結果では最後のパスを使います。

1 ページ全体が前ページ末尾と同じ行なら、前回までの Dup を引き継ぎます。また WalkDir の順序では a/b が a.txt より先です。文字列全体の比較やグループ化後の件数で代用すると同じ位置に戻れません。

### 経緯と見送り理由

カーソルの生成と消費を対にして読みました。現行の欠落や重複は確認していません。検索条件の照合と結果整形のどちらも再開位置に影響するため、変更時に守る条件を先に固定する必要があります。

### 影響範囲とリスク

同一行に複数の一致がある検索や階層をまたぐページ境界で、不適切な整理により結果が二重になったり飛んだりします。単一ページのテストでは検出できません。

### 推奨される対応策

カーソルの形式、検索条件の照合、走査順比較、再開判定をまとめます。行単位と複数行の読み取りを別にし、結果をグループ化する前に再開情報を確定する順序を明示します。

**完了条件**　同一行が 3 ページにまたがる場合、a/b と a.txt の境界、ファイル単位の検索でページを連結し、同じ入力の一括取得と順序・件数が一致することを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-043](261221-refactoring-iteration1-discussion.md#q-043-bl-016-検索の再開条件の集約) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 7 (保守の整理) で対処しました ([#359](https://github.com/Hondarer/backscratcher-mcp/pull/359))。

**参照箇所**　[internal/tools/search_grep.go](../../../internal/tools/search_grep.go)（154–352,388–482,529–780 行）

## BL-017 ジョブの標準入力と実行枠で異なる同期規則が混在する

### 概要と問題点

Manager の実行枠管理と、Job の標準入力の直列化、完了通知、EOF 予約が同居しています。Write は stdinMu の下で送信を予約し、実際の書き込みはロック外の別のゴルーチンで続けます。

書き込み中の CloseStdin は closeRequested を立てて戻ります。finishStdinWrite が入力を切り離し、待機者を起こし、ロックを解放してから閉じます。パイプと疑似端末では Close の具体的な処理も異なります。

### 経緯と見送り理由

BL-014 のタイムアウトを調べる中で、要求の終了と実際の書き込み完了が異なることを確認しました。現状のデッドロックを報告する項目ではありません。

### 影響範囲とリスク

送信の待ち時間を変更する際にロック中の入出力を増やすと、停止や次の入力が待たされる可能性があります。予約中の EOF を先に送ると、最後の入力が欠けます。

### 推奨される対応策

入力の予約、書き込み開始、完了、通知、クローズを専用ファイルへまとめます。各関数で必要なロックと、ロック外で行う入出力を記述します。実行枠やジョブ保持件数の変更は分けます。

**完了条件**　読み取りの遅い子への連続書き込み、送信中の close、ジョブ停止、疑似端末の EOF を試し、入力順、通知漏れ、実行枠の解放を確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-022](261221-refactoring-iteration1-discussion.md#q-022-bl-017-標準入力処理の分離) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 4 (ジョブ) で対処しました ([#360](https://github.com/Hondarer/backscratcher-mcp/pull/360))。

**参照箇所**　[internal/jobs/jobs.go](../../../internal/jobs/jobs.go)（146–260,328–398,550–690 行）

## BL-018 優先フレームの送信処理が二重に記述されている

### 概要と問題点

writer はループ冒頭と送信候補を選んだ後の 2 か所で nextImmediate、nextControl を順に試します。いずれも書き込み失敗なら終了し、送れたらループ先頭に戻ります。

候補を選んでいる間にも制御フレームが到着します。直前の接続を閉じて枠を再利用するとき、先の close が後の open より前に相手へ届く必要があります。重複するのは判定手順で、2 回目の確認にも固有の目的があります。

### 経緯と見送り理由

一致する 12 行と直前のコメントを照合しました。確認回数の削減は通信順を変えるので、単純な重複削除は見送るべきです。

### 影響範囲とリスク

片方だけ優先順やエラー処理を変えると、負荷と到着時刻に依存して挙動が変わります。再確認を省くと相手側では枠がまだ埋まった状態で新規要求を受けるおそれがあります。

### 推奨される対応策

優先フレームがなかった場合、送信した場合、書き込みが失敗した場合を区別できる補助関数にします。呼び出し位置とループの継続・終了判断は writer に残します。

**完了条件**　TestCloseAndImmediateReopenAtTransferLimit と TestCloseUnderLoadKeepsTheSession を繰り返し、送信失敗後に通常データの送信へ進まないことも確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-044](261221-refactoring-iteration1-discussion.md#q-044-bl-018-優先フレーム送信の補助関数) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 7 (保守の整理) で対処しました ([#359](https://github.com/Hondarer/backscratcher-mcp/pull/359))。

**参照箇所**　[internal/channel/channel.go](../../../internal/channel/channel.go)（274–362 行）

## BL-019 ホスト許可と拒否で共通の名前解決手順が重複する

### 概要と問題点

Match と Touches はホストの正規化、名前規則との照合、ポートに合う CIDR の選択、必要になった時点でのアドレス取得を繰り返し実装しています。どちらも 1 回の判定内で取得結果を再利用します。

許可ではアドレスが 1 件以上あり、単一の規則が全アドレスを含む場合に一致します。拒否では 1 件でもその規則に含まれれば一致します。複数の規則を合算して全件を覆うことと、単一規則で全件を覆うことにも違いがあります。

### 経緯と見送り理由

重複箇所と末尾の述語を比較しました。現行の規則違反は確認していません。名前解決失敗で空の結果になった場合も含め、判定条件を保持する必要があります。

### 影響範囲とリスク

片方だけ名前解決の時期やポートの扱いを変えると、許可と拒否で不要な問い合わせや判定差が生じます。全件一致の空集合を真として扱うと許可を誤るおそれがあります。

### 推奨される対応策

候補の選択と遅延解決を共通化し、許可と拒否の述語を名前付きで残します。呼び出しをまたぐ結果の保存や、名前一致時の追加解決は導入しません。

**完了条件**　同一範囲内の複数 IP、範囲内外の混在、別々の規則でのみ全件を覆う場合、解決失敗を比較します。名前一致とポート不一致では問い合わせがなく、複数の候補があっても各判定の問い合わせが 1 回以内であることを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-045](261221-refactoring-iteration1-discussion.md#q-045-bl-019-ホスト照合の共通化)、[Q-054](261221-refactoring-iteration1-discussion.md#q-054-拒否と許可の名前解決の共有) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 7 (保守の整理) で対処しました ([#359](https://github.com/Hondarer/backscratcher-mcp/pull/359))。

**参照箇所**　[internal/policy/hosts.go](../../../internal/policy/hosts.go)（315–368 行）

## BL-020 終了済みジョブの保持上限が終了時に適用されない

### 概要と問題点

日英の状態遷移図と本文は、終了済みジョブを直近 50 件まで保持すると説明しています。組み込みヘルプも同じ件数です。ところが 1 セッションで短いジョブを 1 件ずつ起動し、毎回終了を待つと、51 件目の終了後も job_list に job-1 から job-51 までが残りました。

Manager.Start は新しいジョブを登録した時点で pruneLocked を呼びます。このジョブはまだ終了件数に入りません。endJob は実行枠を返して完了を通知するだけです。52 件目の終了後には job-1 が消え、job-2 から job-52 までの 51 件が残りました。いずれも一覧の truncated は false でした。

### 経緯と見送り理由

インメモリ MCP で printf abcdef を 52 回逐次実行しました。並列終了時の超過量は未計測です。また pruneLocked は開始時刻順に削除します。「直近」を終了順とするか開始順とするかは、長時間ジョブがある場合に結果が異なるため確認が必要です。

### 影響範囲とリスク

終了後に新規起動がなければ、上限を超えたジョブの状態と出力バッファーがセッション内に残ります。複数のジョブが最後にまとめて終了する使い方では、超過が 1 件に限られる根拠もありません。無制限に蓄積し続けることを示す結果ではありません。

### 推奨される対応策

文書の上限を維持するなら、完了を通知する処理と保持件数の整理を同じ排他区間で行う案を検討します。実行中のジョブは除外し、古さの基準は状態遷移図、本文、ヘルプで一致させます。

**完了条件**　50 件、51 件、複数同時終了、先に開始したジョブが後で終了する場合を確認します。追加の起動をしなくても終了済みが 50 件以内になり、保持対象の ID が job_list と job_read で一致することを確かめます。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-016](261221-refactoring-iteration1-discussion.md#q-016-bl-020-終了済みジョブの古さの基準) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 4 (ジョブ) で対処しました ([#360](https://github.com/Hondarer/backscratcher-mcp/pull/360))。

**参照箇所**　[docs/ja/tools.md](../../../docs/ja/tools.md)（460,469 行）、[docs/en/tools.md](../../../docs/en/tools.md)（459,468 行）、[internal/tools/help/jobs.md](../../../internal/tools/help/jobs.md)（6 行）、[internal/jobs/jobs.go](../../../internal/jobs/jobs.go)（210–255,400–445 行）

## BL-021 ジョブの終了を待つ手順だけでは最終出力を読み切れない

### 概要と問題点

組み込みヘルプは増分読み取りを status.running が false になるまで繰り返すよう案内します。ツール仕様ではこの条件は終了待ちに使い、未読の有無は別の項目 more で説明しています。利用ガイドの例も終了時に出力が空のケースだけです。

通常の job_read は今回読んだ末尾 next_offset と総出力量を比べて more を設定します。子プロセスが終了したかどうかとは独立です。printf abcdef の終了後、offset=0、max_bytes=3 で取得すると、output は abc、next_offset=3、status.running=false、more=true でした。

### 経緯と見送り理由

インメモリ MCP で再現しました。終了を知りたいだけなら現在の条件で足ります。全出力を回収する手順に適用すると不足します。画面全体を取得する screen=true は別経路です。

### 影響範囲とリスク

ビルドやテストが終了直前に大量の出力を出すと、終了コードは取得できても最後のエラーや集計が表示されません。未読分と、既に保持範囲から失われた dropped の分は区別する必要があります。

### 推奨される対応策

終了待ちと出力回収を別の目的として説明します。通常出力は終了後も more=true の間は next_offset から読み、終了済みで more が偽または省略された時点で終了します。位置が進まない場合と dropped の報告も明記します。

**完了条件**　例に終了済みで未読がある応答と次の読み取りを加え、abc と def を順に復元できることを確認します。終了前の一時的な more=false で監視を終えないことも示します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-017](261221-refactoring-iteration1-discussion.md#q-017-bl-021-終了待ちと出力回収の説明) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 4 (ジョブ) で対処しました ([#360](https://github.com/Hondarer/backscratcher-mcp/pull/360))。

**参照箇所**　[docs/ja/tools.md](../../../docs/ja/tools.md)（534,551 行）、[docs/en/tools.md](../../../docs/en/tools.md)（533,550 行）、[docs/ja/user-guide.md](../../../docs/ja/user-guide.md)（549–555 行）、[docs/en/user-guide.md](../../../docs/en/user-guide.md)（549–555 行）、[internal/tools/help/jobs.md](../../../internal/tools/help/jobs.md)（4,62 行）、[internal/tools/exec.go](../../../internal/tools/exec.go)（507–524 行）

## BL-022 強制終了時に全子孫の停止を保証するように読める

### 概要と問題点

組み込みヘルプは backscratcher 自体が強制終了されても全ジョブとその子、背景プロセスが終了すると断定しています。README は通常の切断時の終了処理を要約しています。開発ガイドには OS ごとに残留し得る条件があります。

通常の終了処理では記録したグループなどに終了を要求できます。サーバー自身が突然終了した場合、Linux の親終了シグナルは直接の子が対象で、その子が終わっても動き続ける孫があり得ます。Windows では Job Object の設定失敗時に警告を出して起動を続けます。macOS の疑似端末では最初のプロセスグループが対象です。

### 経緯と見送り理由

開発ガイドの 2 つの表と OS 別実装を照合しました。今回、実機の強制終了試験は行っていません。通常の接続終了と、後処理を実行できない強制終了で説明を分ける必要があります。

### 影響範囲とリスク

エージェントが終了を確認せずに作業を終えると、残った開発サーバーによるポート占有や、次の作業での二重起動を見落とすおそれがあります。意図的に常駐させることを推奨するものではありません。

### 推奨される対応策

通常終了の処理、突然終了時の OS による保護、保証できない条件を区別します。外部文書を読めないエージェント向けにヘルプ本文にも要点を残し、利用ガイドから詳細表を参照できるようにします。

**完了条件**　通常終了、Linux の孫プロセス、macOS の疑似端末、Windows の設定失敗について、各説明が開発ガイドにある対象範囲を超えず、常駐用途を対象外とする方針とも一致することを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-018](261221-refactoring-iteration1-discussion.md#q-018-bl-022-強制終了時の説明の分け方) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 4 (ジョブ) で対処しました ([#360](https://github.com/Hondarer/backscratcher-mcp/pull/360))。

**参照箇所**　[internal/tools/help/jobs.md](../../../internal/tools/help/jobs.md)（6–12 行）、[README.md](../../../README.md)（91,315 行）、[docs/ja/user-guide.md](../../../docs/ja/user-guide.md)（110–117 行）、[docs/en/user-guide.md](../../../docs/en/user-guide.md)（110–117 行）、[docs/ja/development.md](../../../docs/ja/development.md)（625–631,652–661 行）、[docs/en/development.md](../../../docs/en/development.md)（625–631,652–661 行）、[internal/proc/deathsig_linux.go](../../../internal/proc/deathsig_linux.go)（8–11 行）、[internal/proc/proc_windows.go](../../../internal/proc/proc_windows.go)（48–57 行）

## BL-023 タイムアウトの既定値と上限の適用先が曖昧である

### 概要と問題点

起動オプション表は --max-timeout をツール引数で指定できる時間の上限と説明しています。一方、job_start は省略時に無制限で、明示した timeout_sec にもこの上限を適用しません。組み込みの commands は既定値と最大値の両方が実行時間を制限するように読めます。

既定設定の exec_run は省略時 60 秒、明示した 120 秒は 120 秒、3,600 秒は 1,800 秒になります。ClampTimeout は正の指定値を既定値までに制限しません。job_start は正の指定を直接時間に変換します。

### 経緯と見送り理由

時間の解決処理とツール別仕様を照合しました。数値例は分岐から求めたもので長時間の実測ではありません。ジョブにも上限を適用する変更は既存のツール仕様に影響します。

### 影響範囲とリスク

管理者が --max-timeout で全ジョブが停止すると見込むと、終了しないジョブが実行枠を占有します。反対に短い既定値が絶対上限と解釈されると、不要なバックグラウンド化を招きます。

### 推奨される対応策

オプション表に job_start の例外を明記します。組み込みヘルプには省略時の値と明示時の上限を別々に示し、起動時初期化の --init-timeout とも区別します。

**完了条件**　省略、既定値より短い指定、既定値超過、最大値超過を exec_run と job_start で並べ、日英の説明と実装が同じ結果を示すことを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-019](261221-refactoring-iteration1-discussion.md#q-019-bl-023-job_start-の時間上限)、[Q-049](261221-refactoring-iteration1-discussion.md#q-049-上限を超える指定の扱いの統一) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 3 (引数の範囲) で対処しました ([#358](https://github.com/Hondarer/backscratcher-mcp/pull/358))。

**参照箇所**　[docs/ja/reference.md](../../../docs/ja/reference.md)（100–105 行）、[docs/en/reference.md](../../../docs/en/reference.md)（100–105 行）、[docs/ja/tools.md](../../../docs/ja/tools.md)（347,474 行）、[docs/en/tools.md](../../../docs/en/tools.md)（347,473 行）、[internal/tools/help/commands.md](../../../internal/tools/help/commands.md)（12 行）、[internal/config/config.go](../../../internal/config/config.go)（93–94,149–159 行）、[internal/tools/exec.go](../../../internal/tools/exec.go)（333,362–366 行）

## BL-024 sys_get_info の出力表に deny_private の有無が載っていない

### 概要と問題点

--deny-private が有効な場合、sys_get_info は最上位に deny_private=true を返します。無効な場合はフィールドを省略します。日英のツール出力表には restrictions や permit_proxy の行がありますが、deny_private の行がありません。

起動オプションの説明にはこの出力の記載があり、Go 側の JSON タグにも omitempty があります。restrictions の文字列やプロキシ設定だけを見ても、専用の真偽値がどこに現れるか分かりません。

### 経緯と見送り理由

入力・出力構造体の JSON 名と同名のツール節を照合して抽出し、TestDenyPrivate の有効時と無効時の検査を確認しました。自動抽出は埋め込み型や独自の JSON 変換を網羅しません。

### 影響範囲とリスク

出力表でクライアントの型を定義すると、専用フィールドを取り込めなかったり、無効時にも false が必ず付くと誤認したりします。接続できない理由を調べるときに、実際に適用中の制限を見落とします。

### 推奨される対応策

出力表に任意の boolean として追加し、有効時のみ true が出ることを記します。ネットワークツール等の対象範囲と、任意の子プロセス通信への適用範囲はリファレンスを参照させます。

**完了条件**　有効・無効の例を既存テストと比較し、最上位の位置、省略条件、プロキシ側の設定との区別を日英で確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-035](261221-refactoring-iteration1-discussion.md#q-035-bl-024-deny_private-の出力表) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[docs/ja/tools.md](../../../docs/ja/tools.md)（1565–1613 行）、[docs/en/tools.md](../../../docs/en/tools.md)（1564–1612 行）、[docs/ja/reference.md](../../../docs/ja/reference.md)（303 行）、[docs/en/reference.md](../../../docs/en/reference.md)（303 行）、[internal/tools/system.go](../../../internal/tools/system.go)（154–158,298 行）、[internal/server/deny_private_test.go](../../../internal/server/deny_private_test.go)（26–29,58–60 行）

## BL-025 リファレンスの使用 SDK が依存定義より古い

### 概要と問題点

日英の通信仕様にある使用 SDK は github.com/modelcontextprotocol/go-sdk v1.9.0 です。調査対象の go.mod は v1.9.1 を直接指定しています。両言語で同じ旧版を示すため、翻訳同士の比較では検出できません。

開発ガイドのサイズ表にも v1.9.0 が出ますが、こちらは make size の測定条件です。現在の依存版を説明する欄と、特定版で得た数値に付ける版の意味が異なります。

### 経緯と見送り理由

依存定義と記載箇所を比較しました。配布済みバイナリの依存版や v1.9.1 でのサイズは測定していません。既存の測定値を別バージョンに帰属させないよう対象を区別します。

### 影響範囲とリスク

通信の差異を調べる人が異なる SDK のソースを読んだり、再現環境に別の版を選んだりする原因になります。この版差で特定の通信障害が起きることは確認していません。

### 推奨される対応策

現行の使用 SDK 欄を go.mod と揃えます。依存更新時にこの欄だけ照合する確認を追加し、サイズ表を更新する場合は再測定した値を使います。

**完了条件**　日英の使用 SDK が選択された依存版と一致し、測定表の数値と測定時の版の組み合わせが保持されることを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-036](261221-refactoring-iteration1-discussion.md#q-036-bl-025-使用-sdk-の版と照合) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[docs/ja/reference.md](../../../docs/ja/reference.md)（351 行）、[docs/en/reference.md](../../../docs/en/reference.md)（351 行）、[go.mod](../../../go.mod)（13 行）、[docs/ja/development.md](../../../docs/ja/development.md)（53–66 行）、[docs/en/development.md](../../../docs/en/development.md)（53–66 行）

## BL-026 通信仕様の進捗通知欄から対応ツールと単位を把握できない

### 概要と問題点

日英の通信仕様は exec_run、exec_sudo と net_request_http の保存時を挙げています。組み込みヘルプにはさらに fs_copy、log_query、待機中の job_read、ブリッジ転送があります。通信仕様の表では記載が例示か網羅かも明示されていません。

fs_copy は総バイトとコピー済みバイト、log_query は総数を持たない読み取り件数、job_read は待機中の経過秒と待機秒数を通知します。すべての通知から同じ方法で完了率を算出することはできません。

### 経緯と見送り理由

進捗処理を呼ぶ箇所を追い、コピー、ログ、待機、待機なし、トークンなしの既存テスト 5 件を再実行しました。ブリッジ経由の通知表示は今回の再実行に含めていません。

### 影響範囲とリスク

クライアント実装者が表だけを見てトークンを送らなかったり、総数のないログ取得を停止中と表示したりする可能性があります。

### 推奨される対応策

通信仕様で列挙が例示ならその旨を示し、ツール別に条件、単位、総数の有無を確認できる参照先を付けます。接続先とブリッジ固有の通知も分けます。

**完了条件**　トークンなしと待機なしの場合を含め、既存の進捗テストの期待値を日英の文書と組み込みヘルプから読み取れることを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-037](261221-refactoring-iteration1-discussion.md#q-037-bl-026-進捗通知の説明) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[docs/ja/reference.md](../../../docs/ja/reference.md)（347 行）、[docs/en/reference.md](../../../docs/en/reference.md)（347 行）、[internal/tools/help/limits.md](../../../internal/tools/help/limits.md)（11 行）、[internal/tools/fsops.go](../../../internal/tools/fsops.go)（184,349–350 行）、[internal/tools/admin.go](../../../internal/tools/admin.go)（336 行）、[internal/tools/exec.go](../../../internal/tools/exec.go)（501–505 行）、[internal/tools/progress_test.go](../../../internal/tools/progress_test.go)（105–232 行）

## BL-027 帯域測定の割合が合計 100 パーセントを超える理由が分からない

### 概要と問題点

帯域制限計測で forward が 50.0%、mcp が 51.8% と記載されています。合計は 101.8% です。両方を同一時間内に回線を通ったバイトの内訳と解釈すると整合しません。

TestShareOnSlowLink は計測区間のリンク書き込み量を分母にします。forward は相手側で読み取った量、MCP は書き込みが完了したメッセージの量を分子にします。測定の開始・終了時に並列送信中のメッセージがあり、回線通過とメッセージ完了の時刻は一致しません。

### 経緯と見送り理由

測定コードのカウンター差分、計算式、測定窓に関するコメントを確認しました。帯域試験は再実行していません。文書の数値だけで計算誤りや帯域超過とは判断できません。

### 影響範囲とリスク

後続の性能比較で、計測境界の違いをスケジューリングの偏りと解釈したり、合計を合わせるために測定値を恣意的に変更したりするおそれがあります。

### 推奨される対応策

分母と各分子の観測位置、区間境界での誤差、概算値であることを測定条件に追記します。厳密な内訳が必要な場合は同じ観測点でクラス別に測定する別の試験を設計します。

**完了条件**　測定値を変更せず、なぜ合計が 100% に固定されないかを日英どちらからも説明でき、計算式がテストと一致することを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-038](261221-refactoring-iteration1-discussion.md#q-038-bl-027-帯域測定の説明) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[docs/ja/development.md](../../../docs/ja/development.md)（518–523 行）、[docs/en/development.md](../../../docs/en/development.md)（518–523 行）、[internal/channel/share_test.go](../../../internal/channel/share_test.go)（21–29,60–69 行）

## BL-028 分割転送で先頭から offset を指定すると古い末尾が残る

### 概要と問題点

transfer は bridge の転送ツールがない場合に、バイナリを base64 と offset で分割して書くよう案内しています。最初の断片で offset を省く必要がある場合に触れていません。一方、files は全面置換の最初の断片で overwrite を使うよう案内します。

既存ファイル abcdef に新しい内容 XYZ を base64 の WFla として offset=0 で書くと、MCP の fs_write は正常終了し、ファイルは XYZdef になりました。書き込み位置の指定があると、値が 0 でも O_TRUNC が外れるためです。

### 経緯と見送り理由

一時ファイルで既存の長い宛先への書き込みを再現しました。部分更新や再開では既存の残りを保持する動作が必要です。修正対象は転送手順であり、位置指定の意味を一律に変更すると別の用途を壊します。

### 影響範囲とリスク

短いバイナリへの更新で古いデータが混入します。ヘルプ末尾のハッシュ照合で不一致を検出できても、宛先は既に変更されています。送信元が空なら断片自体がなく、既存ファイルがそのまま残る可能性もあります。

### 推奨される対応策

全面置換は最初に offset なしの overwrite を使い、2 回目以降だけ append または書いたバイト数を offset に指定します。再開と部分更新は別手順にし、全体のハッシュ照合を残します。空ファイルへの置換も明示します。

**完了条件**　既存の長い宛先、新規宛先、空ファイル、途中再開の例でサイズと内容が一致することを確認します。転送元のバイト位置と base64 文字数を混同しない例にします。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-023](261221-refactoring-iteration1-discussion.md#q-023-bl-028-分割転送の手順) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 5 (書き込みと転送) で対処しました ([#361](https://github.com/Hondarer/backscratcher-mcp/pull/361))。

**参照箇所**　[internal/tools/help/transfer.md](../../../internal/tools/help/transfer.md)（45–51 行）、[internal/tools/help/files.md](../../../internal/tools/help/files.md)（30–31,45 行）、[docs/ja/tools.md](../../../docs/ja/tools.md)（935–945 行）、[docs/en/tools.md](../../../docs/en/tools.md)（934–945 行）、[internal/tools/files_write.go](../../../internal/tools/files_write.go)（152–162,203–213 行）

## BL-029 読んだ改行種別をそのまま書き込みに渡せない

### 概要と問題点

encoding と日英の改行説明は、全面書き換えで fs_read の charset、bom、newline を fs_write へ渡すよう案内します。読み取り結果の cr と mixed は、書き込みで受理する keep、lf、crlf に含まれません。

CR のみで区切った 2 行と、CR と LF が混在した 2 行を用意しました。読み取った newline を同じ内容の書き込みに渡すと、両方とも unknown newline で拒否され、許容値として keep、lf、crlf が表示されました。

### 経緯と見送り理由

書き込み可能なインメモリ MCP で確認しました。読み取り時の newline は返却範囲の観測結果です。混在の情報だけから各位置の元の改行は復元できません。

### 影響範囲とリスク

手順をそのまま実行すると、内容を変えていなくても保存できません。再試行で機械的に lf に統一すると、混在を意図しているデータや既存の差分に影響します。拒否時にファイルが壊れたという結果ではありません。

### 推奨される対応策

改行を保持した本文なら newline を省略するか keep を使います。lf と crlf は変換したい場合に指定します。改行を正規化した本文から mixed を復元できない点を含め、読み取りの分類と書き込みの指定値を別に説明します。

**完了条件**　lf、crlf、cr、mixed、改行なしについて、文字コードと BOM を含めて変更なしの読み書きで元のバイト列が保たれる例を確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-024](261221-refactoring-iteration1-discussion.md#q-024-bl-029-読んだ改行種別の書き込み) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 5 (書き込みと転送) で対処しました ([#361](https://github.com/Hondarer/backscratcher-mcp/pull/361))。

**参照箇所**　[internal/tools/help/encoding.md](../../../internal/tools/help/encoding.md)（23–26 行）、[internal/tools/help/files.md](../../../internal/tools/help/files.md)（34 行）、[docs/ja/tools.md](../../../docs/ja/tools.md)（205–206,890,939 行）、[docs/en/tools.md](../../../docs/en/tools.md)（205–206,889,938 行）、[internal/textenc/textenc.go](../../../internal/textenc/textenc.go)（369–401 行）、[internal/tools/files_write.go](../../../internal/tools/files_write.go)（46–61 行）

## BL-030 初期化時の推奨手順に非公開のツールが含まれる

### 概要と問題点

個別にツールを選択して接続し、initialize の instructions と tools/list を比較しました。job_start のみ選択すると job_read と job_write、search_grep のみなら search_find、fs_edit のみなら fs_write、fs_mkdir、fs_remove などが未公開でも推奨されます。

Instructions は案内文の先頭のツールだけを Enabled で判定します。公開判定は個々のツール単位なので、同じ文の後半で挙げる操作まで使えるとは限りません。常時公開される core はこの選択とは別です。

### 経緯と見送り理由

3 通りの個別選択で再現しました。既存の TestInstructionsMatchToolSelection はグループ選択と読み取り専用時の代表的な文を検査します。全機能の参考資料である静的な早見表と、現在の接続向けに生成する instructions では役割が異なります。

### 影響範囲とリスク

ジョブを開始した後で結果を読めない、または作業途中で案内された代替操作を呼べない状況になります。実際に未公開操作が許可されることを示す結果ではありません。

### 推奨される対応策

関連ツールごとに文を分けて公開状態を調べます。完了まで複数の操作を要する手順は必要な操作が揃うときだけ推奨し、静的ヘルプでは利用前に tools/list を確認するよう案内します。

**完了条件**　個別選択とグループからの一部除外を既存テストへ加え、推奨した各操作がその接続で公開されていることを確認します。禁止事項を説明するための名前とは区別します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-029](261221-refactoring-iteration1-discussion.md#q-029-bl-030-初期化時の推奨の生成) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[internal/tools/help.go](../../../internal/tools/help.go)（151–175 行）、[internal/tools/tools.go](../../../internal/tools/tools.go)（166–185 行）、[internal/server/features_test.go](../../../internal/server/features_test.go)（99–139 行）、[docs/ja/reference.md](../../../docs/ja/reference.md)（181–190 行）、[docs/en/reference.md](../../../docs/en/reference.md)（181–190 行）

## BL-031 制限の確認先として policy を開いても現在の設定が出ない

### 概要と問題点

policy は有効な制限が help_get の先頭に出ると説明します。ところが読み取り専用の接続で topic=policy を取得しても、返るのはオプションの一般説明です。同じ接続の overview には Restrictions 表が出ます。

接続先の要約が付くのは overview、limits と、全件をまとめる all の先頭です。トピックを省略すると overview になります。個別の policy や files には付きません。日英のツール一覧の注記はこの条件を一部説明しています。

### 経緯と見送り理由

読み取り専用と個別選択の接続で、policy と overview を比較しました。対応するリソースでも同じ結果です。制限表がない静的トピックから実際の権限は判断できません。

### 影響範囲とリスク

エージェントが一般的なオプション一覧を現在の設定と取り違えたり、表がないため無制限だと判断したりするおそれがあります。制限の実施自体は別の処理です。

### 推奨される対応策

policy 冒頭とリファレンスで、現在の制限を読むには sys_get_info または topic 省略時の help_get を使うと具体的に示します。概説を読む操作と現在の設定を調べる操作を区別します。

**完了条件**　読み取り専用、個別選択、制限なしの各接続で、案内された操作から現在の設定を確認できることを確かめます。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-030](261221-refactoring-iteration1-discussion.md#q-030-bl-031-policy-トピックでの現在の制限) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[internal/tools/help/policy.md](../../../internal/tools/help/policy.md)（3 行）、[internal/tools/help.go](../../../internal/tools/help.go)（35–65,89–120 行）、[docs/ja/reference.md](../../../docs/ja/reference.md)（181,217 行）、[docs/ja/tools.md](../../../docs/ja/tools.md)（308–329 行）、[docs/en/reference.md](../../../docs/en/reference.md)（181,217 行）、[docs/en/tools.md](../../../docs/en/tools.md)（308–329 行）

## BL-032 転送ツールの有無から接続方式や互換性を誤診する

### 概要と問題点

transfer の冒頭は転送ツールがなければ bridge を使わずに登録したと説明し、後段では異なるリリースを使うと起動に失敗すると説明します。しかし bridge --no-transfer では転送ツールを追加しません。また、版文字列だけが異なる場合は警告を出して中継を続けます。

起動の可否を左右するのは必要なプロトコルや file_transfer 機能の交渉です。接続先の instructions はローカルファイルを使えないと述べますが、転送ありの bridge はこの文章に手元のファイルを扱う案内を追加します。接続先の一般ツールと手元の転送ツールの区別が必要です。

### 経緯と見送り理由

オプション登録、初期化文の組み立て、版の警告処理、日英の手順を照合しました。異なる実行ファイルを実機へ配置しての試験は未実施です。

### 影響範囲とリスク

転送を意図的に無効化した接続でも登録ミスと判断したり、警告だけで稼働できるセッションを停止して再配備したりするおそれがあります。

### 推奨される対応策

tools/list の確認から始め、直接接続、転送無効の bridge、転送有効の bridge を区別します。版の警告と機能交渉失敗を分け、ローカルパスを受け取るのは手元の転送ツールであると明示します。

**完了条件**　3 通りの接続方式と、版違いのみ、必要機能なしの事例で、案内された診断が起動の成否と公開ツールに一致することを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-025](261221-refactoring-iteration1-discussion.md#q-025-bl-032-転送ツールの有無による診断) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 5 (書き込みと転送) で対処しました ([#361](https://github.com/Hondarer/backscratcher-mcp/pull/361))。

**参照箇所**　[internal/tools/help/transfer.md](../../../internal/tools/help/transfer.md)（3–8,19 行）、[internal/tools/help/overview.md](../../../internal/tools/help/overview.md)（5,55 行）、[internal/tools/help.go](../../../internal/tools/help.go)（123–129 行）、[internal/bridge/bridge.go](../../../internal/bridge/bridge.go)（314,642–650,710–717,942–962 行）、[internal/bridge/transfer.go](../../../internal/bridge/transfer.go)（28–31 行）、[docs/ja/client.md](../../../docs/ja/client.md)（61,96–99 行）、[docs/en/client.md](../../../docs/en/client.md)（61,96–99 行）

## BL-033 転送結果で失敗や削除の行も省略され得ることが伝わらない

### 概要と問題点

transfer は 500 行を超えたときに unchanged、次に sent と would-send を除き、失敗、スキップ、削除を保持すると説明します。日英の利用文書には、優先して残す行だけで 500 件を超えれば 501 件目以降も省略するという条件があります。

TransferOutput.finish は優先度による削減後、まだ多ければ単純に先頭 500 件へ切り詰めます。例えば would-delete が 501 件だけなら、最後の 1 件のパスは files に残りません。

### 経緯と見送り理由

実装の最終スライスと日英の出力表を比較しました。例は分岐から導いたもので、実際の削除は行っていません。

### 影響範囲とリスク

大量の同期で dry_run の一覧だけを全削除候補とみなすと、未確認のパスが残った状態で実行を判断しかねません。同様に再試行対象を失敗行だけから作ると漏れが生じます。

### 推奨される対応策

truncated=true のときに個別行が完全とは限らない点を明記します。総件数と個別行を区別し、全件確認が必要な場合は対象範囲を分けて同じ条件で再度プレビューする手順を示します。

**完了条件**　優先行だけが 500 件と 501 件の例、通常の送信行と混在する例で、どの行が省略されるかと件数の読み方を確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-026](261221-refactoring-iteration1-discussion.md#q-026-bl-033-転送結果の省略の説明) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 5 (書き込みと転送) で対処しました ([#361](https://github.com/Hondarer/backscratcher-mcp/pull/361))。

**参照箇所**　[internal/tools/help/transfer.md](../../../internal/tools/help/transfer.md)（39–43 行）、[internal/bridge/transfer.go](../../../internal/bridge/transfer.go)（36–37,206–235 行）、[docs/ja/client.md](../../../docs/ja/client.md)（162 行）、[docs/en/client.md](../../../docs/en/client.md)（162 行）

## BL-034 全トピックの取得量が表示される出力上限を超える

### 概要と問題点

limits は各呼び出しが表示中の出力上限に収まると説明します。既定の 64 KiB で topic=all を呼ぶと、読み取り専用設定では Markdown 本文だけで 93,995 バイトでした。全 13 トピックを含み、通常の一覧用の切り詰めフラグはありません。

helpGet は接続先の要約と全トピックを連結して単一の TextContent として返します。本文の長さは接続先や制限に依存します。初期化文と overview のトピック列挙には all がありませんが、入力スキーマとツール仕様では受理します。

### 経緯と見送り理由

5 通りの接続で本文を計測しました。数字はテキストの UTF-8 バイト数で、通信ヘッダーや JSON 全体の大きさではありません。all は集約用の引数で、同名のリソースは一覧にありません。

### 影響範囲とリスク

出力予算を見積もるクライアントでは、想定より大きいヘルプで会話の領域を消費します。全件取得を通常の分割可能な結果として扱っても、続きの位置は返りません。

### 推奨される対応策

出力上限が適用される単位とヘルプの例外を明記します。必要なトピックだけを取得する案内を優先し、all の用途とリソース一覧との違いも示します。機械的に途中で切ると説明を失う点に注意します。

**完了条件**　上限の小さい設定と既定設定で単独取得、全件取得、リソース一覧の関係を確認し、全件を要求する前に応答の性質が分かる説明にします。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-031](261221-refactoring-iteration1-discussion.md#q-031-bl-034-topic-all-の扱い)、[Q-047](261221-refactoring-iteration1-discussion.md#q-047-topic-all-の最終像) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[internal/tools/help/limits.md](../../../internal/tools/help/limits.md)（3 行）、[internal/tools/help/overview.md](../../../internal/tools/help/overview.md)（7,84 行）、[internal/tools/help.go](../../../internal/tools/help.go)（35–50,123–131,176–188 行）、[internal/config/config.go](../../../internal/config/config.go)（90 行）、[docs/ja/tools.md](../../../docs/ja/tools.md)（81–85,308–329 行）、[docs/en/tools.md](../../../docs/en/tools.md)（81–85,308–329 行）

## BL-035 一覧の件数上限がトピックによって異なる

### 概要と問題点

limits は max_entries と max_results の上限をまとめて 10,000 と説明します。network の net_list_connections は既定 500、上限 5,000 と明記します。日英のツール仕様と実装は後者に一致します。

fs_list の上限は 10,000 ですが、net_list_connections は maxConnEntries を使います。さらに出力バイト上限が先に働く場合があり、指定件数は返却保証件数ではありません。

### 経緯と見送り理由

同じ引数名を持つツールのコードと組み込みヘルプを比較しました。大量の接続を作る実測はしていません。

### 影響範囲とリスク

クライアントが要求した件数未満なら最後のページと判定すると、まだ残っている接続を読み落とします。上限を増やすだけでは解消しません。

### 推奨される対応策

limits の数字に対象ツール名を付け、個別上限がある場合はトピックや入力スキーマを参照させます。継続は件数に頼らず truncated と next_offset で判断します。

**完了条件**　fs_list と net_list_connections で同じ max_entries=10000 を指定した場合の有効上限を、各案内から正しく判別できるようにします。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-032](261221-refactoring-iteration1-discussion.md#q-032-bl-035-件数上限の説明) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[internal/tools/help/limits.md](../../../internal/tools/help/limits.md)（5 行）、[internal/tools/help/network.md](../../../internal/tools/help/network.md)（61–63 行）、[internal/tools/net_conn.go](../../../internal/tools/net_conn.go)（20,69,84 行）、[internal/tools/pager.go](../../../internal/tools/pager.go)（7–12 行）、[docs/ja/tools.md](../../../docs/ja/tools.md)（1911 行）、[docs/en/tools.md](../../../docs/en/tools.md)（1910 行）

## BL-036 Windows の標準入力が常に UTF-8 になるように読める

### 概要と問題点

windows と encoding は PowerShell の標準入力が非表示の UTF-8 コンソールで渡ることを前提に説明しています。開発ガイドには、端末から直接起動した場合などの例外があります。

Windows で疑似端末を使わず PowerShell 系の shell で実行するとき、UTF8Console が利用できなければ stdinDefault はコンソールの文字コードを返します。argv 指定と疑似端末ではこの分岐に入りません。

### 経緯と見送り理由

Windows 向け分岐と開発ガイドの条件表を照合しました。今回の WSL2 上では Windows 実機の文字化けは未検証です。

### 影響範囲とリスク

日本語を含む入力を渡すエージェントが、起動経路による差を見落として、内容を繰り返し変換したり誤った文字コードを指定したりするおそれがあります。

### 推奨される対応策

通常の SSH 経由の前提と直接起動時の例外を分け、shell、argv、疑似端末、stdin_charset 明示時の扱いを開発ガイドと一致させます。

**完了条件**　非 UTF-8 の Windows 環境で PowerShell の標準入力を各起動経路で比較し、実機未検証の条件はそのまま明示します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-033](261221-refactoring-iteration1-discussion.md#q-033-bl-036-windows-の標準入力の説明) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[internal/tools/help/windows.md](../../../internal/tools/help/windows.md)（5 行）、[internal/tools/help/encoding.md](../../../internal/tools/help/encoding.md)（19 行）、[internal/tools/exec.go](../../../internal/tools/exec.go)（132–155 行）、[internal/proc/console_windows.go](../../../internal/proc/console_windows.go)（40 行）、[docs/ja/development.md](../../../docs/ja/development.md)（584–598 行）、[docs/en/development.md](../../../docs/en/development.md)（584–598 行）、[docs/ja/tools.md](../../../docs/ja/tools.md)（215,349 行）、[docs/en/tools.md](../../../docs/en/tools.md)（215,349 行）

## BL-037 job_write の入力変換失敗時は close が予約されない

### 概要と問題点

内蔵の jobs と日英のツール仕様は、input と close を同時指定したとき、入力がタイムアウトまたは拒否されても EOF を予約すると説明しています。入力を指定文字コードに変換できなかった場合には当てはまりません。

stdin_open=true、stdin_charset=shift_jis で cat を起動し、Shift_JIS では表せない絵文字 1 文字と close=true を job_write に渡しました。変換エラーが返り、直後の job_read は status.running=true、status.stdin_open=true でした。close だけを別途送る必要がありました。

### 経緯と見送り理由

インメモリ MCP で再現しました。jobWrite は符号化エラーで直ちに戻ります。CloseStdin を呼ぶエラー処理は j.Write を試みた後です。BL-014 は書き込み開始後の送信有無の問題で、今回は送信を試みる前に失敗した場合の EOF の扱いです。

### 影響範囲とリスク

エージェントが EOF は予約済みと判断して完了を待つと、標準入力の終了を待つプロセスが動き続けます。逆に、すべての入力検査失敗で強制的に閉じる変更を行うと、別の入力に修正して送る機会を失います。

### 推奨される対応策

書き込み前の引数・文字コード検査と、書き込み待ちの時間切れを分けます。現在の挙動を維持する場合、変換失敗時に終了させたいなら close のみ再要求すると明記します。入力本体の一律再送は勧めません。

**完了条件**　入力変換失敗、先行入力の待機切れ、送信開始後の期限切れの各ケースについて、再送の可否と EOF の予約有無が内蔵ヘルプ、日英文書、テストで一致することを確認します。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-020](261221-refactoring-iteration1-discussion.md#q-020-bl-037-入力変換失敗時の-close)、[Q-052](261221-refactoring-iteration1-discussion.md#q-052-端末の大きさの上限) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 4 (ジョブ) で対処しました ([#360](https://github.com/Hondarer/backscratcher-mcp/pull/360))。

**参照箇所**　[internal/tools/help/jobs.md](../../../internal/tools/help/jobs.md)（37–40 行）、[docs/ja/tools.md](../../../docs/ja/tools.md)（584–596 行）、[docs/en/tools.md](../../../docs/en/tools.md)（583–595 行）、[internal/tools/exec.go](../../../internal/tools/exec.go)（408–444 行）、[internal/textenc/textenc.go](../../../internal/textenc/textenc.go)（75–88 行）

## BL-038 一括置換の結果で行番号と抜粋の上限が案内されない

### 概要と問題点

内蔵の edit は replacements を総置換数、lines を置換後の開始行番号、snippet を前後 2 行付きの抜粋と説明します。日英のツール出力表にある lines の 50 件上限と snippet の 80 行上限は書かれていません。

abc と改行を 100 回並べた一時ファイルに対して、abc を def に変える replace_all=true、dry_run=true の fs_edit を実行しました。replacements は 100、lines の要素数は 50、snippet に表示された def は 80 行でした。

### 経緯と見送り理由

インメモリ MCP で確認しました。spanLines は 50 件で列挙を終え、snippet は前後の文脈も含めた表示対象を最大 80 行まで出します。差分のバイト数制限とは別に適用されています。

### 影響範囲とリスク

行番号の数を変更総数とみなすと過少報告になります。抜粋の末尾に意図しない置換があっても、表示された範囲だけでは確認できません。今回のテストはプレビューで、書き込みはしていません。

### 推奨される対応策

edit の結果説明に 2 つの上限を明記し、総数は replacements で確認するよう案内します。全箇所の確認が必要な場合は対象を絞った再確認を勧めます。

**完了条件**　50 件と 51 件、80 行と 81 行、前後の文脈が重なる場合を比べ、全件数と表示件数の違いが分かる例を加えます。

**継続作業での経緯と対処**　2026-12-21 の継続案件 `261221-refactoring-iteration1` ([261221-refactoring-iteration1-overview.md](261221-refactoring-iteration1-overview.md)) で対応済みです。方針は [Q-034](261221-refactoring-iteration1-discussion.md#q-034-bl-038-一括置換の上限の説明) で確定し、最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の PR 6 (内蔵ヘルプと初期化) で対処しました ([#362](https://github.com/Hondarer/backscratcher-mcp/pull/362))。

**参照箇所**　[internal/tools/help/edit.md](../../../internal/tools/help/edit.md)（37–43 行）、[docs/ja/tools.md](../../../docs/ja/tools.md)（1020–1022 行）、[docs/en/tools.md](../../../docs/en/tools.md)（1019–1021 行）、[internal/tools/edit.go](../../../internal/tools/edit.go)（132–142,387–425 行）

