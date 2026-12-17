<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-17 19:14:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261217-backlog-iteration26-overview.md`、`261217-backlog-iteration26-discussion.md`
下流文書: `261217-backlog-iteration26-design.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の決定事項の記録として扱います。
-->

# 261217 残課題対策 26 簡易 ADR

ファイル名: `261217-backlog-iteration26-lightadr.md`

## 決定事項一覧

| ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の起点と対象) | 案件の起点と対象 | 2026-12-17 | ユーザー指示 (対話) |

## LADR-001 案件の起点と対象

決定者: Tetsuo Honda  
最終更新日: 2026-12-17

### 背景と課題

対策元残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md)) の `BL-063` (VS Code 版の更新要求におけるクライアント画面通知の確認) は、画面の確認と操作に利用者が要るため、先行案件 `261216-backlog-iteration25` の対象外として残っていました。

### 得られた事実

- 版の更新の要求は、スクリプトのクライアントで確かめ、文書の検証済みの範囲に記載済みです。VS Code の画面の通知と、通知の操作から更新の要求が送られるまでの流れは「未検証」です ([docs/ja/vscode-remote-ssh.md](../../ja/vscode-remote-ssh.md#検証済みの範囲))。
- 公開ソースを読んだ範囲では、接続先の agent host を 1.134.0 に固定すると、1.150.0 のクライアントの示すプロトコルの版と合わず、`initialize` が `AHP_UNSUPPORTED_PROTOCOL_VERSION` で失敗し、更新の方法 (`vscodeUpgradeMethod`) が返る見込みです (BL-063 の「継続作業での経緯と対処」)。実機では確かめていません。
- 手元の WSL では、WSLg の画面 (`DISPLAY=:0`、`WAYLAND_DISPLAY=wayland-0`) と Podman が使えます。

### 決定

- 新しい案件 `261217-backlog-iteration26` として、`BL-063` を対処します。画面の操作は利用者が行い、環境の準備、記録、文書の反映は本セッションが行います。
- 環境、確認の構成、結果の反映の範囲は、検討用 Markdown の確認項目への回答で決めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-17 19:06 | ユーザー指示 (対話) | `BL-063` の着手 | 「ユーザーが対応可能になったので、BL-063 を進めたい。」 | 新規に決定 |
