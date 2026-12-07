<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-08 08:24:06 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL。フェーズ 1 の調査と質問の作成は副エージェント Fable 5.2)
稼働 OS: Linux (WSL)
上流文書: 261208-backlog-iteration3-overview.md (全体管理文書)、261208-backlog-iteration3-discussion.md (検討用 Markdown)、261208-backlog-iteration3-lightadr.md (簡易 ADR)、261208-backlog-iteration3-design.md (最終仕様)、261207-multi-agent-iteration2-backlog.md (対策元の残課題一覧)。未作成の場合や、削除されている場合があります。
下流文書: なし。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。整理状態が「随時追記中」の間は、案件の作業中に気付いた事項を追記します。第 3 ゲートの前に再構築して整理します。対策元の残課題一覧のうち、この案件で対策しない項目は、整理の段階でこの文書へ転記します (対象は Q-001 の回答で決まります)。
-->

# 261208 残課題対策 3 残課題一覧

ファイル名: `261208-backlog-iteration3-backlog.md`

## 案件の識別

案件名: `261208-backlog-iteration3`  
作成日: `2026-12-08`  
整理状態: 随時追記中

この文書は、案件の作業中に気付いた事項を随時追記しています。追記の時点では、題名、現状の事象、摘出の契機だけを記載しています。第 3 ゲートの前に再構築し、この案件で解決した項目を除き、対策元 `261207-multi-agent-iteration2-backlog.md` のうちこの案件で対策しなかった項目を転記します。課題 ID は、対策元の続き (BL-138 以降) を使います。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-138 | help_get の network のトピックの項目名が実際の出力と違う | 作業中摘出 / 文書 | 中 | 未着手 (最終仕様の 3.2、PR-02 で対処) |
| BL-139 | 出力の上限の表の proc_list の行が実装と違い、svc_list がない | 作業中摘出 / 文書 | 低 | 未着手 (最終仕様の 3.2、PR-02 で対処) |
| BL-140 | 開発ガイドの sudo の検証の表の見出しが規約と違う | 作業中摘出 / 文書 | 低 | 未着手 (最終仕様の 4.4、PR-07 で対処) |
| BL-141 | macOS の amd64 のバイナリに自動テストがない | 作業中摘出 / 検証 | 低 | 未着手 |

## BL-138 help_get の network のトピックの項目名が実際の出力と違う

### 概要と問題点

- **現状の事象**: `internal/tools/help/network.md:16` は、`net_request_http` の出力の項目を `body_truncated` と `body_bytes` と書いています。実際の項目は `response_body_truncated` と `response_body_bytes` です (`internal/tools/net_http.go:109-110`)。`docs/ja/tools.md` と `docs/en/tools.md` は、実際の名前で書かれています。
- **本来あるべき姿**: `help_get` が返す項目名が、スキーマの項目名と一致しています。

### 経緯と見送り理由

- **摘出契機**: この案件のフェーズ 1 の調査 (BL-114 の現状の確認)。確認方法は読解です。
- **今回の見送り理由**: 未定。検討用 Markdown の Q-010 で、BL-114 と同じ PR で直す案を提示しています。

## BL-139 出力の上限の表の proc_list の行が実装と違い、svc_list がない

### 概要と問題点

- **現状の事象**: `docs/ja/tools.md:57` と `docs/en/tools.md:57` の「出力の上限」の表は、`proc_list` の上限を超えたときの動作を「先頭と末尾を残して省略マーカーを挿入する」としています。実装は、`max_processes` (既定 500) 件で打ち切り、`truncated: true` と、絞り込み後の総数 `total` を返します (`internal/tools/system.go:303-304`)。同じ表に、2000 件で打ち切る `svc_list` (`internal/tools/admin.go:181-183`) の行がありません。
- **本来あるべき姿**: 表の各行が、実装の動作と一致しています。

### 経緯と見送り理由

- **摘出契機**: この案件のフェーズ 1 の調査 (BL-114 の現状の確認)。確認方法は読解です。
- **今回の見送り理由**: 未定。検討用 Markdown の Q-010 で、BL-114 と同じ PR で直す案を提示しています。

## BL-140 開発ガイドの sudo の検証の表の見出しが規約と違う

### 概要と問題点

- **現状の事象**: `docs/ja/development.md:463` の「sudo のコマンドの終了の検証状況」の表は、2 列目の見出しが「検証状況」です。`AGENTS.md` と `docs/ja/development.md:154` の規約は「対象」「状態」「方法と環境」の 3 列としています。英語版 (`docs/en/development.md:463`) は `Status` で、規約のとおりです。
- **本来あるべき姿**: 日本語版の見出しが「状態」になっています。

### 経緯と見送り理由

- **摘出契機**: この案件のフェーズ 1 の調査 (BL-124 の現状の確認)。確認方法は読解です。
- **今回の見送り理由**: 未定。群 M (BL-124) または群 N で同じ表を更新する場合は、その PR で直せます。

## BL-141 macOS の amd64 のバイナリに自動テストがない

### 概要と問題点

- **現状の事象**: リリースは `darwin-amd64` のバイナリを配布しています (`Makefile:6` の `TARGETS`)。CI の macos-latest は arm64 (`macos-26-arm64`) で、macOS の amd64 での `go test` は実行されていません。ubuntu-latest の `make vet-cross` は、macOS 向けの `go vet` を行います。
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。配布するバイナリの種類ごとに自動テストがあるか、検証済みの範囲に未検証として書かれています。

### 経緯と見送り理由

- **摘出契機**: この案件のフェーズ 1 の調査 (CI の実行環境の確認)。確認方法は CI のログ (`main` の実行 47928389895) と読解です。
- **今回の見送り理由**: 未定。検討用 Markdown の Q-016 は arm64 の Linux と Windows だけを扱います。
