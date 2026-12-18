<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-17 19:12:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261217-channel-compression-overview.md`、`261217-channel-compression-discussion.md`、`261217-channel-compression-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261217 チャネルの圧縮 最終仕様

ファイル名: `261217-channel-compression-design.md`

## 概要

`bridge` と接続先の `backscratcher` のあいだのチャネル (プロトコル v3) に、SSH の圧縮によらない、フレームごとの zstd の圧縮を加えます。`bridge` が要求し、接続先は対応していれば従います。両端が対応していれば既定で有効です。

Table: 仕様の要点

| 項目 | 仕様 | 根拠 |
| --- | --- | --- |
| 単位 | フレームのペイロードごとに独立して圧縮 (文脈を共有しない) | [LADR-004](261217-channel-compression-lightadr.md#ladr-004-圧縮の形式と対象) |
| 方式 | zstd のみ (`github.com/klauspost/compress/zstd`、既存の依存) | [LADR-004](261217-channel-compression-lightadr.md#ladr-004-圧縮の形式と対象) |
| 対象 | `MCP`・`MCP_PART`・すべての種類の `DATA`。縮まないフレームとしきい値より小さいフレームは圧縮しない | [LADR-004](261217-channel-compression-lightadr.md#ladr-004-圧縮の形式と対象) |
| 制御 | `bridge` の `--compress off\|fastest\|default\|better` (既定 `default`)。接続先は `--no-compress` で断れる | [LADR-005](261217-channel-compression-lightadr.md#ladr-005-圧縮の制御と既定値とレベル) |
| 互換 | `HELLO` の JSON に新しい項目 `compression`。旧版の相手とは圧縮なしで接続。版は v3 のまま | [LADR-006](261217-channel-compression-lightadr.md#ladr-006-旧版との互換と量の数え方) |
| 数え方 | 送信中の量・公平な分配・停滞の監視は回線のバイト数、流量制御の窓は展開後のバイト数 | [LADR-006](261217-channel-compression-lightadr.md#ladr-006-旧版との互換と量の数え方) |
| 表示 | `bridge` の開始時のログ、`backscratcher session status` の `compression` | [LADR-007](261217-channel-compression-lightadr.md#ladr-007-圧縮の状態の表示) |

圧縮を使わない接続 (片方が旧版、`--compress off`、接続先の `--no-compress`) の回線のバイト列は、今と同じです。

## 利用者の操作

### bridge のオプション

Table: bridge の新しいオプション

| オプション | 値 (既定) | 説明 |
| --- | --- | --- |
| `--compress` | `off`・`fastest`・`default`・`better` (既定 `default`) | チャネルのフレームの圧縮のレベルを要求します。`off` は圧縮を要求しません。接続先が対応していない場合と断った場合は、圧縮せずに接続します |

- レベルは `klauspost/compress/zstd` の `SpeedFastest`、`SpeedDefault`、`SpeedBetterCompression` に対応します。
- 接続先は、自分が送る向きにも `bridge` が要求したレベルを使います。
- プロファイルの `bridge` の引数にも書けます (`"--compress", "off"`)。値を 1 つ取るオプションのため、コマンド ラインの指定が優先します。
- `session start` も同じオプションを受け付けます (`bridge` の引数として渡します)。
- 知らない値はエラーで起動を中止します (`--compress must be off, fastest, default or better`)。

### 接続先のオプション

Table: 接続先の新しいオプション

| オプション | 値 | 説明 |
| --- | --- | --- |
| `--no-compress` | なし | `bridge` が圧縮を要求しても断り、圧縮せずに接続します (CPU の乏しい接続先など) |

`--no-compress` は、`bridge` が起動するコマンド (接続先のプロファイル、`register` で生成する登録コマンド、`authorized_keys` の `command=`) に書きます。

### 状態の確認

- `bridge` は、チャネルの交渉が終わるたびに (`--reconnect` での接続し直しを含む)、標準エラー出力に 1 行を出します。
    - 使う場合: `backscratcher: channel compression: zstd (level default)`
    - 使わない場合: `backscratcher: channel compression: off (<理由>)`。理由は `--compress off`、`the target does not support compression (older backscratcher)`、`the target refuses compression (--no-compress)`、`no common method` のいずれかです。
- `backscratcher session status` の JSON に `compression` を加えます。`ready` になるまでは省略します。

Table: session status の compression

| 項目 | 型 | 内容 |
| --- | --- | --- |
| `method` | string | `zstd`、または使わない場合は `none` |
| `level` | string | 使う場合のレベル (`fastest`・`default`・`better`) |
| `reason` | string | 使わない場合の理由 (ログと同じ文) |
| `sent_bytes`・`sent_wire_bytes` | number | 送った対象のフレーム (`MCP`・`MCP_PART`・`DATA`) のペイロードの、圧縮前と回線上のバイト数の合計 |
| `received_bytes`・`received_wire_bytes` | number | 受け取った対象のフレームのペイロードの、展開後と回線上のバイト数の合計 |

- バイト数はセッションの開始からの合計で、`--reconnect` で接続し直しても続けて数えます。`method`・`level`・`reason` は、今の接続の交渉の結果です。
- 圧縮を使わない接続でも、バイト数は数えます (圧縮前と回線上が同じ値になります)。

## プロトコル

### HELLO の項目

`HELLO` の JSON (`Frame`) に、省略可能な項目 `compression` を加えます。`features` には名前を加えません (旧版の受信側が知らない機能として拒むため)。

- `bridge` の `HELLO`: `--compress` が `off` 以外のとき `"compression": {"methods": ["zstd"], "level": "default"}`。`off` のときは省略します。
- 接続先の `HELLO`:
    - 受け入れる場合: `"compression": {"method": "zstd"}`
    - 断る場合: `"compression": {"refused": "<理由>"}` (`--no-compress`、または共通の方式がない場合)
    - `bridge` が要求しなかった場合は省略します。
- 旧版の相手は項目を無視し、返しもしません。`bridge` は、接続先の `HELLO` に `compression` がない場合を「旧版」とみなして、圧縮せずに続けます。
- 接続先は、`bridge` の `HELLO` の `level` が知らない値の場合、`default` を使います (将来のレベルの追加に備えます)。`methods` に `zstd` がない場合は `no common method` で断ります。
- 圧縮は、両端の `HELLO` を交換した後のフレーム (`READY` を除く対象のフレーム) から使えます。

### フレームの印

- ヘッダーの `Flags` に新しいビット `flagCompressed` (`0x02`) を加えます。`MCP`・`MCP_PART`・`DATA` で使え、`MCP_PART` では `flagMore` と組み合わせられます (`0x03`)。
- 交渉で圧縮が決まっていない接続で `flagCompressed` のフレームを受け取った場合と、ほかの種類のフレームに付いていた場合は、今と同じくプロトコル違反として切断します。
- 受信側は、`flagCompressed` のペイロードを展開してから、今と同じ処理に渡します。

### 送る側の判断

- 対象のフレームのペイロードが しきい値 (初期値 256 バイト。計測で決め、文書に記載します) 未満なら、圧縮しません。
- 圧縮した結果が元のペイロード以上の大きさなら、元のペイロードを圧縮せずに送ります。
- 圧縮は、フレームを送信の待ち行列に入れる前に行います。送信中の量と公平な分配は、待ち行列に入る時点の回線のバイト数 (圧縮後のペイロードとヘッダー) で数えます。
- `MCP` のメッセージの分割 (64 KiB を超えると 32 KiB ずつの `MCP_PART`) は、今と同じく圧縮の前に行います。

### 展開の上限

- 展開後の大きさは、フレームの種類ごとの上限で打ち切ります: `DATA`・`MCP_PART` は 32 KiB (`frameSize`)、`MCP` は 64 MiB (`maxMessage`)。上限を超えるペイロードと、展開できないペイロードはプロトコル違反として切断します。
- 回線上のペイロードの長さの上限 (`rules`) は、今と同じく回線上の長さに当てはめます。
- zstd の展開器は、展開の窓とメモリの上限を設定して使います (展開の爆弾への対策)。

### 量の数え方

Table: 量の数え方

| 仕組み | 数えるバイト数 |
| --- | --- |
| 送信中の量の上限 (`inFlightLimit` 1 MiB)、`ACK` | 回線のバイト数 (今と同じ) |
| MCP とデータの公平な分配 (`Meter`) | 回線のバイト数 (今と同じ) |
| 書き込みの停滞の監視 (`writeStall`) | 回線のバイト数 (今と同じ) |
| ストリームごとの流量制御の窓 (512 KiB)、`WINDOW` | 展開後のバイト数 |

## 実装

Table: 実装の変更対象

| 変更対象 | 内容 |
| --- | --- |
| `internal/channel/` | `Options` に圧縮のレベル (ゼロ値は無効) と拒否の指定、`HELLO` の `compression` の交換、`flagCompressed` の送受信と展開の上限、圧縮前後のバイト数の計数と取得の関数 |
| `internal/bridge/` | `--compress` の解析と `channel.Options` への設定、交渉の結果のログ、状態の取得 |
| `cmd/backscratcher/`、接続先の起動 | `--no-compress` の解析と `channel.Options` への設定 |
| `internal/session/` | `State` に `compression` を加え、`bridge` の接続から値を取る |
| 埋め込みヘルプ、補完 | `--compress` と `--no-compress` |

- 圧縮器と展開器は接続ごとに 1 つずつ作り、並行に呼べる関数 (`EncodeAll`、`DecodeAll`) で使います。
- チャネルの層の既定は無効です。`bridge` のオプションの既定だけを `default` にします。チャネルの既存のテストは、回線のバイト数の数え方を含めて変わりません。

## 計測

既存の計測の仕組みで、圧縮なし (`off`) と各レベルを比べ、文書に記載します。

- プロセス内の計測 (`TestShareOnSlowLink` と同じ仕組み): 遅い回線と速い回線を模し、MCP の JSON (`fs_read` のテキスト)、`transfer_push` のテキストのファイル、縮まないデータ (乱数) の 3 つについて、回線のバイト数と時間を測ります。
- コンテナーの sshd を通す計測 (`scripts/measure-forward-share.sh`): ポート転送の `DATA` で、`off` と `default` を比べます。
- 結果から、しきい値と、速い回線や SSH の圧縮を有効にした環境で `--compress off` にする目安を決めて、文書に記載します。

## テスト

Table: テスト

| 対象 | テスト |
| --- | --- |
| 交渉 | 両端が新版で各レベル、`--compress off`、接続先の `--no-compress`、旧版の接続先 (`compression` を返さない `HELLO`) と旧版の `bridge` (`compression` を送らない `HELLO`)、知らないレベルと共通の方式がない場合 |
| 往復 | `MCP` (分割なし)、`MCP_PART` (分割あり、`flagMore` との組み合わせ)、各種類の `DATA` (転送、ポート転送) で、中身が一致すること |
| 送る側の判断 | しきい値未満と縮まないフレームが圧縮されないこと |
| 受け取りの検査 | 交渉していない接続や対象外の種類の `flagCompressed`、展開後の上限の超過、壊れたペイロードがプロトコル違反になること |
| 量の数え方 | 送信中の量と公平な分配が回線のバイト数で、流量制御の窓が展開後のバイト数で数えられること |
| 表示 | `bridge` のログの文、`session status` の `compression` (使う場合、使わない場合、`--reconnect` の後の合計) |
| オプション | `--compress` の知らない値のエラー、プロファイルとコマンド ラインの優先 |

## ドキュメントの更新

日本語版を先に書き、同じコミットで英語版 (`docs/en/`) に反映します。

Table: ドキュメントの更新

| 文書 | 内容 |
| --- | --- |
| `docs/ja/client.md` | `bridge` の `--compress`、`session status` の `compression`、計測の結果と使い分けの目安、検証済みの範囲、制限 |
| `docs/ja/reference.md` | 接続先の `--no-compress` |
| `docs/ja/development.md` | チャネルのプロトコルの `flagCompressed`、`HELLO` の `compression`、量の数え方 |
| 埋め込みヘルプ | `bridge` と接続先のオプションの説明 |

制限には次を記載します。

- 圧縮後の大きさから中身を推し量る余地 (同じフレームに秘密と攻撃者の選んだデータが入る場合)。回線は SSH で暗号化されます。
- 速い回線では、圧縮の CPU の時間の分だけ応答が遅くなる場合があること。SSH の圧縮を有効にした環境では二重の圧縮になること。
- 片方が旧版の組み合わせでは圧縮を使わないこと。

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること (旧版の相手との接続を含む)
2. ローカルの `make check` が通過すること
3. PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 計測の結果 (回線のバイト数と時間) が、環境とともに文書に記載されていること
5. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプが最終仕様と一致し、`AGENTS.md` の文書規約に適合していること
6. 問題がなければ完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。
- 実装は 1 つのブランチ (worktree) で行い、1 つの PR にします。作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います ([LADR-002](261217-channel-compression-lightadr.md#ladr-002-推進体制と委譲方針))。
- 同時に進める案件 `261217-default-read-only` と `client.md`・`reference.md` が重なるため、後にマージする PR は、マージの前に `main` を取り込み直します。
- PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

Table: 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 圧縮をフレームごとに独立させる理由 (文脈を共有しないことによる推測の余地の限定、公平な分配との整合) | `docs/ja/development.md` (英語版も)、コード コメント |
| 量の数え方を回線と展開後で分ける理由 | `docs/ja/development.md` (英語版も)、コード コメント |
| 圧縮を使い分ける目安 | `docs/ja/client.md` (英語版も) |
