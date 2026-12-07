<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-07 08:53:10 JST
最終更新エージェント: claude code (back-wsl)
稼働 OS: Linux (WSL)
上流文書: 261207-multi-agent-remediation-overview.md (全体管理文書)、261207-multi-agent-remediation-design.md (最終仕様)、261207-multi-agent-remediation-discussion.md (検討用 Markdown)、261207-multi-agent-remediation-lightadr.md (簡易 ADR)、261206-backscratcher-rename-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: なし。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。整理状態が「随時追記中」の間は、案件の作業中に気付いた事項を追記します。第 3 ゲートの前に再構築して整理します。
-->

# 261207 複数エージェント対策 残課題一覧

ファイル名: `261207-multi-agent-remediation-backlog.md`

## 案件の識別

案件名: `261207-multi-agent-remediation`
作成日: `2026-12-07`
整理状態: 随時追記中

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-129 | TestWriteStallWatch が WSL の race の下で失敗する | 作業中摘出 / テスト | 低 | 未着手 |
| BL-130 | Windows の所有者のテストが非昇格では省かれる | 作業中摘出 / テスト | 低 | 未着手 |

## BL-129 TestWriteStallWatch が WSL の race の下で失敗する

### 概要と問題点

- **現状の事象**: BL-062 の作業中、WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2) で `go test -race ./internal/channel` を実行すると、`TestWriteStallWatch` が `fair_test.go:151: io: read/write on closed pipe` で失敗しました。`-race -count=3` でも再現しました (委譲先の報告)。BL-108、BL-118 と同じく `internal/channel` の時間に依存するテストです。
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。

### 経緯と見送り理由

- **摘出契機**: 261207-multi-agent-remediation の BL-062 の作業中の `go test -race`。
- **追記**: PR #130 (BL-071、シェルのスクリプトだけの変更) の CI の macos-latest で、`internal/channel` の `TestNegotiationRules` が `channel_test.go:95: bridge: client channel negotiation: target closed or did not answer ... (io: read/write on closed pipe)` で失敗しました (再実行で確認)。BL-129 と同じく `io: read/write on closed pipe` を伴う、`internal/channel` の間欠的な失敗です。

## BL-130 Windows の所有者のテストが非昇格では省かれる

### 概要と問題点

- **現状の事象**: `internal/ownerdir` の `TestEnsureRefusesADirectoryOfAnotherOwner`、`TestEnsureAcceptsAdministratorsAsOwner`、`TestOpenRefusesAFileOfAnotherOwner` は、所有者を別の SID に変える必要があり、非昇格のプロセスでは `This security ID may not be assigned as the owner of this object.` で SKIP になります。Windows 11 (10.0.26300、go1.27.4、非昇格) で確認しました。CI の windows-latest での実行状況は未確認です。
- **本来あるべき姿**: 未定 (昇格した実行での確認、または CI での実行の確認)。

### 経緯と見送り理由

- **摘出契機**: 261207-multi-agent-remediation の BL-062 項目 8 の Windows での確認。昇格した実行は利用者の承認が要るため、この案件では行っていません。
