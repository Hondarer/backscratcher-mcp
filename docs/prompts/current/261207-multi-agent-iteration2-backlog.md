<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-07 21:12:18 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL)
稼働 OS: Linux (WSL)
上流文書: 261207-multi-agent-iteration2-overview.md (全体管理文書)、261207-multi-agent-iteration2-discussion.md (検討用 Markdown)、261207-multi-agent-iteration2-lightadr.md (簡易 ADR)、261207-multi-agent-iteration2-design.md (最終仕様)、261207-multi-agent-remediation-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: なし。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。整理状態が「随時追記中」の間は、案件の作業中に気付いた事項を追記します。第 3 ゲートの前に再構築して整理します。
-->

# 261207 複数エージェント対策 2 残課題一覧

ファイル名: `261207-multi-agent-iteration2-backlog.md`

## 案件の識別

案件名: `261207-multi-agent-iteration2`
作成日: `2026-12-07`
整理状態: 随時追記中

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-136 | 非推奨になった charmbracelet/x/vt の置き換え | 作業中摘出 / 依存関係 | 低 | 未着手 |

## BL-136 非推奨になった charmbracelet/x/vt の置き換え

### 概要と問題点

- **現状の事象**: `go get github.com/charmbracelet/x/vt@v0.1.1` が `module github.com/charmbracelet/x/vt is deprecated: use charm.land/cvt instead.` を表示します。`go.mod` は v0.1.1 を直接依存として使っています (PR #156)。
- **本来あるべき姿**: 保守が続くモジュールに依存しています。

### 経緯と見送り理由

- **摘出契機**: 前の案件 (261207-multi-agent-remediation) の第 3 ゲートの後、dependabot の更新 (#144〜#148) を PR #156 にまとめた際の `go get` の表示。
- **今回の見送り理由**: 置き換え先の API の差を調べていないため、版の更新だけにしました。この案件の対象に加えるかは Q-001 で確認します。

### 影響範囲とリスク

- **影響対象**: `go.mod`、`charmbracelet/x/vt` を使うパッケージ (`git grep -l charmbracelet/x/vt` で特定)
- **放置した場合のリスク**: 低。当面は動作しますが、不具合や脆弱性の修正が届かなくなる可能性があります。

### 推奨される対応策

- **恒久対応案**: `charm.land/cvt` の API と、現在の利用箇所の差を調べ、置き換えます。端末の描画のテストで動作を確かめます。
- **参考情報**: PR #156
