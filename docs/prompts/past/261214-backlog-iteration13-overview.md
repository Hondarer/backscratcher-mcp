<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-14 20:21:58 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261214-backlog-iteration13-discussion.md`、`261214-backlog-iteration13-lightadr.md`、`261214-backlog-iteration13-design.md`、`261214-backlog-iteration13-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261214 残課題対策 13 全体管理

ファイル名: `261214-backlog-iteration13-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261214-backlog-iteration13-discussion.md](261214-backlog-iteration13-discussion.md)) に、決定事項は簡易 ADR ([261214-backlog-iteration13-lightadr.md](261214-backlog-iteration13-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261214-backlog-iteration13`

検討用 Markdown の版: 2

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) と現行 `internal/channel/`・`internal/bridge/`・`cmd/backscratcher/` 実装の調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261214-backlog-iteration13-discussion.md#q-001-本案件の対象範囲と優先課題の選定)〜[Q-006](261214-backlog-iteration13-discussion.md#q-006-推進体制委譲方針git-運用)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-006)
    - ✅ 1.4. 回答検証、簡易 ADR (`LADR-002`〜`LADR-005`)・対策元 `backlog.md` (`BL-008`/`BL-012` 検討中) 反映、追加質問要否および WBS 見直し
    - ✅ 1.5. 版 2 の詳細確認項目 ([Q-007](261214-backlog-iteration13-discussion.md#q-007-bl-008-maxstreams-の種別別予約枠と転送上限の配分)・[Q-008](261214-backlog-iteration13-discussion.md#q-008-bl-012-ping--pong-キープアライブ-の既定動作と起動オプション)) の作成
    - ✅ 1.6. ユーザー回答の受付と記録 (版 2: Q-007・Q-008)
    - ✅ 1.7. 版 2 回答検証、簡易 ADR (`LADR-006`・`LADR-007`) 反映、第 1 ゲート通過判定
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認 (Q-001〜Q-008 全件解決済み・全 6 観点確認済み)
    - ✅ 2.2. 方針確定・簡易 ADR (`LADR-001`〜`LADR-007`) 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261214-backlog-iteration13-design.md](261214-backlog-iteration13-design.md)) の作成および対策元 `backlog.md` の状態更新
    - ✅ 3.2. 受入条件と整合性の確認 (`check-encoding`・`internal/doclinks` 確認含む)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート: 2026-12-14 12:57 JST 承認)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 PR 作成・CI 通過・`main` マージおよび対策元 `backlog.md` (`対応中`) 更新 (PR #285、`4ebd192`)
    - ✅ 4.2. `internal/channel` v3 ワイヤ実装 + `BL-008` 予約枠 + `BL-012` キープアライブ + 全パッケージ統合・テスト移植・新規テスト作成
    - ✅ 4.3. `TestShareOnSlowLink` 性能・公平性計測および `docs/ja/`・`docs/en/` 同期更新 (7 ペア)
    - ✅ 4.4. ローカル `make check`・実装 PR 作成・CI 全 14 ジョブ通過確認・`main` マージ (PR #286、`3627397`)
    - ✅ 4.5. 受入条件への適合確認・簡易 ADR 最終確認・対策元 `backlog.md` (`対応済`) 更新
- ✅ 5. 成果物の承認の受付とリリース (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・実測値・残課題の提示
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート: 2026-12-14 20:21 JST 承認) および完了 PR・GitHub Release (`v20261214.1.0`) 発行

## 対象と参照資料

対象成果物: `internal/channel/`、`internal/bridge/`、`internal/clientproxy/`、`internal/forward/`、`internal/remotedns/`、`internal/session/`、`internal/server/`、`internal/cli/`、`cmd/backscratcher/`、関連ドキュメント (`docs/ja/`、`docs/en/`)

今回の対象範囲: 対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の **`BL-001`** (`internal/channel` の生バイナリフレーミング化: プロトコル v3)、**`BL-008`** (`MaxStreams` 種別別予約枠)、および **`BL-012`** (チャネル `ping`/`pong` キープアライブ) の 3 課題 ([LADR-002](261214-backlog-iteration13-lightadr.md#ladr-002-本案件の対象範囲))。

書き込み可能な検討文書: この文書、検討用 Markdown ([261214-backlog-iteration13-discussion.md](261214-backlog-iteration13-discussion.md))、簡易 ADR ([261214-backlog-iteration13-lightadr.md](261214-backlog-iteration13-lightadr.md))、最終仕様 ([261214-backlog-iteration13-design.md](261214-backlog-iteration13-design.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))、残課題一覧 (`261214-backlog-iteration13-backlog.md`、必要時)

参照資料と版: `main` (`cfbd03c`)、`v20261214.0.0`、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [LADR-001](261214-backlog-iteration13-lightadr.md#ladr-001-案件の起点と対策元残課題一覧)、[LADR-002](261214-backlog-iteration13-lightadr.md#ladr-002-本案件の対象範囲) ([Q-001](261214-backlog-iteration13-discussion.md#q-001-本案件の対象範囲と優先課題の選定)) |
| 範囲・境界 | 確認済み | [Q-001](261214-backlog-iteration13-discussion.md#q-001-本案件の対象範囲と優先課題の選定)、[Q-002](261214-backlog-iteration13-discussion.md#q-002-プロトコル-v3-への移行方式と旧版-v2-互換性の扱い) ([LADR-002](261214-backlog-iteration13-lightadr.md#ladr-002-本案件の対象範囲)・[LADR-003](261214-backlog-iteration13-lightadr.md#ladr-003-プロトコル-v3-の破壊的移行とハイブリッド-ワイヤ形式)) |
| 入力・根拠 | 確認済み | `main` (`cfbd03c`)、[261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)、`internal/channel/`・`internal/bridge/`・`cmd/backscratcher/main.go` |
| 整合性・依存関係 | 確認済み | [LADR-003](261214-backlog-iteration13-lightadr.md#ladr-003-プロトコル-v3-の破壊的移行とハイブリッド-ワイヤ形式)、[LADR-006](261214-backlog-iteration13-lightadr.md#ladr-006-maxstreams-の種別別予約枠と転送上限の配分)、[LADR-007](261214-backlog-iteration13-lightadr.md#ladr-007-チャネル-ping--pong-キープアライブの既定動作と起動オプション) ([Q-002](261214-backlog-iteration13-discussion.md#q-002-プロトコル-v3-への移行方式と旧版-v2-互換性の扱い)・[Q-003](261214-backlog-iteration13-discussion.md#q-003-v3-生バイナリフレーミングのワイヤ形式と制御フレーム符号化)・[Q-007](261214-backlog-iteration13-discussion.md#q-007-bl-008-maxstreams-の種別別予約枠と転送上限の配分)・[Q-008](261214-backlog-iteration13-discussion.md#q-008-bl-012-ping--pong-キープアライブ-の既定動作と起動オプション)) |
| 実現性・例外 | 確認済み | [LADR-003](261214-backlog-iteration13-lightadr.md#ladr-003-プロトコル-v3-の破壊的移行とハイブリッド-ワイヤ形式)、[LADR-005](261214-backlog-iteration13-lightadr.md#ladr-005-推進体制と委譲優先度および-git-事前承認)、[LADR-006](261214-backlog-iteration13-lightadr.md#ladr-006-maxstreams-の種別別予約枠と転送上限の配分)、[LADR-007](261214-backlog-iteration13-lightadr.md#ladr-007-チャネル-ping--pong-キープアライブの既定動作と起動オプション) ([Q-003](261214-backlog-iteration13-discussion.md#q-003-v3-生バイナリフレーミングのワイヤ形式と制御フレーム符号化)・[Q-006](261214-backlog-iteration13-discussion.md#q-006-推進体制委譲方針git-運用)・[Q-007](261214-backlog-iteration13-discussion.md#q-007-bl-008-maxstreams-の種別別予約枠と転送上限の配分)・[Q-008](261214-backlog-iteration13-discussion.md#q-008-bl-012-ping--pong-キープアライブ-の既定動作と起動オプション)) |
| 受入条件・検証 | 確認済み | [Q-004](261214-backlog-iteration13-discussion.md#q-004-性能検証計測方法と目標基準)、[Q-005](261214-backlog-iteration13-discussion.md#q-005-リリース方針と検証範囲) ([LADR-004](261214-backlog-iteration13-lightadr.md#ladr-004-性能検証および検証範囲とリリース方針)) |

## 質問一覧

各 Q の本文は検討用 Markdown ([261214-backlog-iteration13-discussion.md](261214-backlog-iteration13-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261214-backlog-iteration13-discussion.md#q-001-本案件の対象範囲と優先課題の選定) | 本案件の対象範囲と優先課題の選定 | 解決済み | なし | [LADR-002](261214-backlog-iteration13-lightadr.md#ladr-002-本案件の対象範囲) |
| [Q-002](261214-backlog-iteration13-discussion.md#q-002-プロトコル-v3-への移行方式と旧版-v2-互換性の扱い) | プロトコル v3 への移行方式と旧版 v2 互換性の扱い | 解決済み | Q-001 | [LADR-003](261214-backlog-iteration13-lightadr.md#ladr-003-プロトコル-v3-の破壊的移行とハイブリッド-ワイヤ形式) |
| [Q-003](261214-backlog-iteration13-discussion.md#q-003-v3-生バイナリフレーミングのワイヤ形式と制御フレーム符号化) | v3 生バイナリフレーミングのワイヤ形式と制御フレーム符号化 | 解決済み | Q-001、Q-002 | [LADR-003](261214-backlog-iteration13-lightadr.md#ladr-003-プロトコル-v3-の破壊的移行とハイブリッド-ワイヤ形式) |
| [Q-004](261214-backlog-iteration13-discussion.md#q-004-性能検証計測方法と目標基準) | 性能検証・計測方法と目標基準 | 解決済み | Q-001 | [LADR-004](261214-backlog-iteration13-lightadr.md#ladr-004-性能検証および検証範囲とリリース方針) |
| [Q-005](261214-backlog-iteration13-discussion.md#q-005-リリース方針と検証範囲) | リリース方針と検証範囲 | 解決済み | Q-001 | [LADR-004](261214-backlog-iteration13-lightadr.md#ladr-004-性能検証および検証範囲とリリース方針) |
| [Q-006](261214-backlog-iteration13-discussion.md#q-006-推進体制委譲方針git-運用) | 推進体制・委譲方針・git 運用 | 解決済み | なし | [LADR-005](261214-backlog-iteration13-lightadr.md#ladr-005-推進体制と委譲優先度および-git-事前承認) |
| [Q-007](261214-backlog-iteration13-discussion.md#q-007-bl-008-maxstreams-の種別別予約枠と転送上限の配分) | BL-008 (MaxStreams) の種別別予約枠と転送上限の配分 | 解決済み | Q-001 | [LADR-006](261214-backlog-iteration13-lightadr.md#ladr-006-maxstreams-の種別別予約枠と転送上限の配分) |
| [Q-008](261214-backlog-iteration13-discussion.md#q-008-bl-012-ping--pong-キープアライブ-の既定動作と起動オプション) | BL-012 (ping / pong キープアライブ) の既定動作と起動オプション | 解決済み | Q-001、Q-003 | [LADR-007](261214-backlog-iteration13-lightadr.md#ladr-007-チャネル-ping--pong-キープアライブの既定動作と起動オプション) |

## 対象成果物と合意版

最終仕様の設計書: [261214-backlog-iteration13-design.md](261214-backlog-iteration13-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (2026-12-14 12:48 JST 自動通過)

最終仕様の合意版 (第 2 ゲート): 合意済み (2026-12-14 12:57 JST、Tetsuo Honda 承認)

更新予定の成果物: `internal/channel/`、`internal/bridge/`、`internal/clientproxy/`、`internal/forward/`、`internal/remotedns/`、`internal/session/`、`internal/server/`、`internal/cli/`、`cmd/backscratcher/`、`docs/ja/`、`docs/en/`

受入条件: [261214-backlog-iteration13-design.md](261214-backlog-iteration13-design.md#101-受入条件) 参照 (`make check` + `TestShareOnSlowLink` 定量計測 + CI 全 14 ジョブ通過 + 破壊的変更注記付き GitHub Release 発行)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-14 12:16 | 案件の開始・WBS 1.1〜1.2 完了・1.3 着手 | `agree-before-implement` スキルを再読込し、対策元 [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) と現行 `internal/channel/` 実装を調査。全体管理文書、簡易 ADR ([LADR-001](261214-backlog-iteration13-lightadr.md#ladr-001-案件の起点と対策元残課題一覧))、検討用 Markdown (版 1、Q-001〜Q-006) を作成し、対策元 `backlog.md` の下流文書と `BL-001` 状態 (`検討中`) を更新。版 1 のユーザー回答待ちへ移行 |
| 2026-12-14 12:40 | WBS 1.3〜1.5 完了・1.6 着手 (版 2 提示) | 版 1 (Q-001〜Q-006) のユーザー回答を受付・検証し全 6 問を解決済みへ確定。簡易 ADR ([LADR-002](261214-backlog-iteration13-lightadr.md#ladr-002-本案件の対象範囲)〜[LADR-005](261214-backlog-iteration13-lightadr.md#ladr-005-推進体制と委譲優先度および-git-事前承認)) と対策元 `backlog.md` (`BL-008`・`BL-012` を `検討中`) を更新。採用した `BL-008`・`BL-012` の詳細パラメータ確定のため版 2 ([Q-007](261214-backlog-iteration13-discussion.md#q-007-bl-008-maxstreams-の種別別予約枠と転送上限の配分)・[Q-008](261214-backlog-iteration13-discussion.md#q-008-bl-012-ping--pong-キープアライブ-の既定動作と起動オプション)) を追記し、版 2 のユーザー回答待ちへ移行 |
| 2026-12-14 12:48 | WBS 1.6〜3.2 完了・第 1 ゲート自動通過・3.3 着手 (第 2 ゲート提示) | 版 2 (Q-007・Q-008) の回答を確定し [LADR-006](261214-backlog-iteration13-lightadr.md#ladr-006-maxstreams-の種別別予約枠と転送上限の配分)・[LADR-007](261214-backlog-iteration13-lightadr.md#ladr-007-チャネル-ping--pong-キープアライブの既定動作と起動オプション) を追記。全 8 問解決・全 6 観点確認済みにより第 1 ゲートを自動通過。関連コード・ドキュメントを精査のうえ最終仕様書 ([261214-backlog-iteration13-design.md](261214-backlog-iteration13-design.md)) を作成し、第 2 ゲート承認待ちへ移行 |
| 2026-12-14 12:58 | WBS 3.3 完了 (第 2 ゲート承認)・4.1 着手 | 最終仕様書 ([261214-backlog-iteration13-design.md](261214-backlog-iteration13-design.md)) が第 2 ゲートで承認。対策元 [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) の `BL-001`・`BL-008`・`BL-012` を `対応中` へ更新し、計画文書 PR および実装フェーズへ着手 |
| 2026-12-14 17:43 | WBS 4.1 完了 | 計画文書 PR #285 の CI 全 14 ジョブ通過を確認し `main` (`4ebd192`) へマージ |
| 2026-12-14 20:19 | WBS 4.2〜5.1 完了・5.2 着手 (第 3 ゲート提示) | `claude --model sonnet` によるプロトコル v3・`BL-008`・`BL-012` 実装、レビュー強化 (`recvCount` 単調カウンタ、飽和時クローズ直後の同期スロット解放修正 + 回帰テスト)、`TestShareOnSlowLink` 20 秒定量実測、日英 7 ペア文書同期、ローカル `make check` (`-race` 全 28 パッケージ + Node 24 テスト) および PR #286 CI 全 14 ジョブ通過・`main` (`3627397`) マージを完了。対策元 `backlog.md` を `対応済` へ更新し、第 3 ゲート承認待ちへ移行 |
| 2026-12-14 20:21 | WBS 5.2 完了 (第 3 ゲート承認・案件完了) | 第 3 ゲート承認を受領。全残課題解消済みのため本案件文書一式を `docs/prompts/past/` へ移動し、クローズ PR マージ後に破壊的変更注記付きで GitHub Release `v20261214.1.0` を発行 |

## 反映と検証の記録

### 反映済み PR

1. **PR #285** (`4ebd192`, `docs/261214-backlog-iteration13-plan`): 案件計画文書 (`overview.md`・`discussion.md`・`lightadr.md`・`design.md`) 追加および `261213-broad-review-backlog.md` 状態更新。CI 全 14 ジョブ通過。
2. **PR #286** (`3627397`, `feat/channel-v3-binary-framing`, 54 ファイル変更 +2882 / -572):
   - **`BL-001` (プロトコル v3 生バイナリフレーミング)**: `internal/channel/wire.go` 新設 (8B マジック `\x00BSCH\x03\x00\x00`、16B 固定 Big-Endian ヘッダー、17 フレーム種別検証)、`transport.go` (`StreamTransport`・`openStream`・`NewPipeTransports`)、`negotiation.go` (先頭バイト `0x00` 自動判別・v1/v2 拒否・プレーン MCP 互換)、`channel.go`/`flight.go` (正確なワイヤ長インフライト制御、`bufio.Reader`/`bufio.Writer`)、`internal/bridge/bridge.go` (`*process.OpenStream`)、`cmd/backscratcher/main.go` (`TrackRequests` 上層配置)。
   - **`BL-008` (`MaxStreams` 種別別予約枠・転送上限)**: `MaxStreams = 64`・`ReservedDNSStreams = 8` (`MaxNonDNSStreams = 56`)・`MaxTransferStreams = 16` を両端強制 (`stream.go`)、`NewLimiterMax` 導入 (`connection.go`・`clientproxy`・`forward`)、飽和時クローズ→即時再オープン競合の根本修正 (`releaseSlot` の同期解放および `emit("close")` 先行化)。
   - **`BL-012` (`PING` / `PONG` キープアライブ)**: `internal/channel/keepalive.go` 新設 (`recvCount` 単調増加フレームカウンタによる時計粒度非依存の応答判定、`inFlightLimit` バイパス)、`bridge` / `session start` へ `--keepalive` (既定 `30s`、`0` で無効)・`--keepalive-timeout` (既定 `30s`) 追加。
   - **テスト・ドキュメント**: 全パッケージのチャネルテストを `NewPipeTransports()` へ移植、新規テスト追加 (`framing_test.go`・`limits_test.go`・`keepalive_test.go`・`internal/bridge/keepalive_test.go`)、`docs/ja/`・`docs/en/` 7 ペア (`client.md`・`development.md`・`port-forward.md`・`client-proxy.md`・`remote-dns.md`・`code-server.md`・`operations.md`) を同期更新。
3. **PR #288** (`da1ed70`, `fix/channel-close-open-ordering`): `parallel=16` 飽和時の `close` 先行送出 (`writer()` での `nextImmediate`/`nextControl` 再確認) および `handleClose` の `s.buffered == 0` 同期スロット解放修正 (`TestTransferTreeInParallel` 20 連続 `-race` および CI 全 14 ジョブ通過)。

### 検証・実測結果

- **インプロセス帯域・公平性実測** (`BACKSCRATCHER_TEST_BANDWIDTH=1 go test ./internal/channel -run TestShareOnSlowLink -v -count=1`, 1 MiB/s・20 秒, Linux WSL2 amd64 / Go 1.27.5):
  - `transfer_vs_forward` (4 並列 `KindTransfer` vs 1 `KindForward`): `link = 20,293,296 B`, `forward = 20.0%` (`4,063,232 B`), `transfer = 79.9%` (`16,220,160 B`), **実効ペイロード効率 = `100.0%` (フレーミング負荷約 `0.05%`、Base64 +33.3% 完全撤廃)**。
  - `mcp_vs_forward` (4 並列 1 MiB MCP vs 1 `KindForward`): `link = 20,261,162 B`, `forward = 50.0%` (`10,125,312 B`), `mcp = 51.8%` (`10,485,760 B`, ワイヤ上で約 50:50 のバイト公平性維持)。
- **ローカルフル検証**: `make check-modes check-encoding check-gofmt vet test test-race check-node` — 全 28 Go パッケージ (`-race` 含む、Windows/macOS/Linux クロス `vet`、`docsync_test.go`、`internal/doclinks` 含む) および全 24 Node テスト通過。
- **GitHub Actions CI (PR #286)**: **全 14 ジョブ通過** (`CI/build`, `CI/dns-lib` amd64/arm64, `CI/skills` ubuntu-latest & ubuntu-24.04-arm, `CI/skills-windows`, `CI/ssh-windows`, `CI/sudo` ubuntu-latest & ubuntu-24.04, `CI/test` ubuntu-latest / ubuntu-24.04-arm / windows-latest / macos-latest / macos-26-intel)。
- **新規残課題**: なし (今回スコープ `BL-001`・`BL-008`・`BL-012` の全受入条件を満たしており、`261214-backlog-iteration13-backlog.md` は作成不要)。
