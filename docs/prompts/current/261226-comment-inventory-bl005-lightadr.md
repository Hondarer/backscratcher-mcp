<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-26 10:09:57 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261226-comment-inventory-bl005-overview.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の決定事項の記録として扱います。
-->

# 261226 残課題 BL-005 の実機確認 簡易 ADR

この文書は、検討で得られた事実、ユーザーの選択とコメント、および現時点で有効な決定事項をまとめた簡易 ADR (Architectural Decision Record) です。

## 決定事項一覧

Table: 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-対象と使う道具) | 対象と使う道具 | 2026-12-26 | 対話での指示 |

## LADR-001 対象と使う道具

決定者: Tetsuo Honda  
最終更新日: 2026-12-26

### 背景と課題

BL-005 の 2 項目は、試せるサービスと、VS Code の画面から接続できる環境がなく、見送っていました。Hyper-V の仮想マシンで進められるかを決める必要がありました。

### 得られた事実

- Hyper-V の仮想マシン `test-bed` (Windows 11 Enterprise) があります (`Get-VM`、`vm_exec` の結果)。
- `hyperv-tweezers-mcp` の `tweezers` は、仮想マシンの画面、キー、マウスを操作し、Windows のゲストで PowerShell を実行します (同リポジトリの `README.md`)。

### 決定

BL-005 の 2 項目を、仮想マシン `test-bed` と `tweezers` を使って確かめます。仮想マシンの操作は、利用者が開始した `tweezers` のセッションの許可の範囲で行います。

### 経緯

Table: LADR-001 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-26 10:04 | 対話での指示 | `test-bed` と `Ubuntu 22.04 LTS` を許可した `tweezers` のセッションを開始 | 「bl-005はhyper-vがあれば進められるか」「tweezers という道具がrepoにあるので確認して」 | 新規に決定 |
