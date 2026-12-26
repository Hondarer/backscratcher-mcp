<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-26 11:23:18 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261224-comment-inventory-overview.md`、`261224-comment-inventory-design.md`、`261224-comment-inventory-discussion.md`、`261224-comment-inventory-lightadr.md`
下流文書: `../current/261226-comment-inventory-bl005-overview.md`、`../current/261226-comment-inventory-bl005-design.md` (継続案件)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。残課題を対策する場合は新規案件として開始し、このファイルは削除せず継続作業の進行に合わせて随時更新します。
-->

# 261224 文書とコメントの棚卸 残課題一覧

## 案件の識別

案件名: 文書とコメントの棚卸  
作成日: 2026-12-25  
整理状態: 整理済み

## 残課題一覧

Table: 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-005 | 実機で確かめていない項目 | 検討時見送り | 低 | 対応済み |

BL-001〜BL-004 と BL-006 は、この案件で対策したため除きました。対策の内容は [最終仕様の「残課題の対策」](261224-comment-inventory-design.md#残課題の対策) にあります。

## BL-005 実機で確かめていない項目

### 概要と問題点

- **現状の事象**: 次の 2 つは、テスト用のサービスと偽のシェルを使う自動テストだけで確かめています。
    - 停止に時間のかかる既存の Windows のサービスの、`svc_control` による再起動
    - VS Code から開いた zsh などの、bash 以外のターミナルを、`backscratcher-vscode-remote-ssh` の `cleanup.sh` と `status.sh` が検出すること
- **本来あるべき姿**: 実機で確かめ、「検証済みの範囲」を更新します。

### 経緯と見送り理由

- **摘出契機**: 1 つ目は、最終仕様の「受入条件」で実機では確かめないと決めました。2 つ目は、BL-002 の対策の中で挙げました。
- **今回の見送り理由**: 1 つ目は、試せるサービスがないためです。2 つ目は、VS Code の画面からの接続と、zsh を入れた接続先の用意が必要なためです。文書では `未検証` としました。
- **継続作業での経緯と対処**: 継続案件 [残課題 BL-005 の実機確認](../current/261226-comment-inventory-bl005-overview.md) で、Hyper-V の仮想マシンの IIS と、VS Code から接続した Podman のコンテナーを使って確かめ、「検証済みの範囲」を更新しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/tools.md` と `docs/ja/vscode-remote-ssh.md` の「検証済みの範囲」と英語版
- **放置した場合のリスク**: 自動テストで再現しない違いが残っている可能性があります。

### 推奨される対応策

- **恒久対応案**: 環境が用意できたときに確かめます。
- **参考情報**: `internal/tools/admin_svc_windows_test.go`、`.agents/skills/backscratcher-vscode-remote-ssh/tests/scripts.test.sh`
