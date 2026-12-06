<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-06 23:35:00 JST
最終更新エージェント: kiro (Kiro CLI) / セッション ID: sess_e51a7950-eb03-4540-b3c3-e1c12ed9f624
稼働 OS: Linux (WSL)
上流文書: `261202-remote-hands-rename-overview.md` (全体管理文書)、`261202-remote-hands-rename-design.md` (最終仕様)、`261202-remote-hands-rename-discussion.md` (検討用 Markdown)、`261202-remote-hands-rename-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: 261206-wsl-auto-remediation-overview.md (全体管理文書)、261206-wsl-auto-remediation-backlog.md (BL-001 の転記先。転記先の課題 ID は BL-127)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。上流文書が存在する場合は、各課題の背景と見送りの判断を上流文書で確認します。存在しない場合は、この文書を単体の残課題一覧として扱います。このファイルの残課題を参照して新たな成果物の作成または更新を始めるときは、元案件の再開とは別の作業として扱います。継続作業によってこのファイルの残課題を対策する場合は、このファイルや各項目の記載を削除せず、各項目の状態および経緯と対処を随時更新してください。
-->

# 261202 remote-hands 改名 残課題一覧

## 案件の識別

案件名: `remote-hands 改名`  
作成日: `2026-12-02`  
整理状態: 整理済み

この文書は、作業中に判明したものの、今回は対策しなかった事項を記録します。作業期間中に気付いた時点で追記し、全作業の完了後に整理しました。各項目は、GitHub Issues への起票にそのまま使える詳細度で記載しています。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-001 | GOPROXY=direct でのモジュール取得の失敗 | 作業中摘出 | 低 | 次フェーズへ転記 |

## BL-001 GOPROXY=direct でのモジュール取得の失敗

### 概要と問題点

- **現状の事象**: `GOPROXY=direct go list -m github.com/hondarer/remote-hands-mcp@main` (`@latest`、`@ca9822158b3a` も同じ) が、`git fetch --unshallow -f --end-of-options origin` の段階で `fatal: shallow file has changed since we read it` (終了コード 128) となり失敗します。モジュール キャッシュを空にしても、`GIT_CONFIG_GLOBAL=/dev/null` でも再現します。同じ環境で `github.com/modelcontextprotocol/go-sdk@main` は `GOPROXY=direct` で取得できます。同じ `git fetch --depth=1` と `git fetch --unshallow` を手動で実行すると成功します。`GOPROXY=https://proxy.golang.org` では `v0.0.0-20261201225550-ca9822158b3a` に解決します。
- **本来あるべき姿**: `GOPROXY=direct` でも、ほかのモジュールと同じように取得できること。

### 経緯と見送り理由

- **摘出契機**: GitHub リネーム後の Go モジュール パスの確認中に発見しました。
- **今回の見送り理由**: 新しい名前での解決は proxy.golang.org 経由で確認でき、改名の受入条件は満たせるためです。原因 (改名と無関係のタグ形式か、Go 1.27.4 と Git 2.56.0 の組み合わせか) の切り分けは本案件の範囲外です。改名前の名前で同じ現象が起きたかは未確認です。
- **継続作業での経緯と対処**: 2026-12-06 (261206-wsl-auto-remediation): 対策していません。原因の切り分けに Go と Git の組み合わせの確認が必要で、WSL のみで受入条件を定められないためです。[261206-wsl-auto-remediation-backlog.md](../current/261206-wsl-auto-remediation-backlog.md) の BL-127 へ転記しました (課題 ID を振り直しました)。

### 影響範囲とリスク

- **影響対象**: `GOPROXY=direct` や `GOPRIVATE` を設定して、このモジュールを `go install` や `go get` で取得する利用者。
- **放置した場合のリスク**: 既定の `GOPROXY` を使う利用者には影響しません。direct 取得を使う環境では、ソースからの `go install` ができません。

### 推奨される対応策

- **恒久対応案**: `GIT_TRACE=1 GOPROXY=direct go list -m ...@main` で Go が実行する git コマンドを記録し、手動の手順との違いを特定します。タグ `v2026xxxx.0.0` はメジャー バージョンが 2 以上で `/vN` の付かないモジュール パスと組み合わさっており、Go がタグの扱いのために追加の取得を行っている可能性があります。原因が Go または Git の不具合であれば上流へ報告します。
- **参考情報**: 全体管理文書の「反映と検証の記録」の Go モジュール パスの行。
