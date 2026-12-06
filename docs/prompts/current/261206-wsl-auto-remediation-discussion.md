<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-06 22:59:00 JST
最終更新エージェント: kiro (Kiro CLI) / セッション ID: sess_e51a7950-eb03-4540-b3c3-e1c12ed9f624
稼働 OS: Linux (WSL)
上流文書: `261206-wsl-auto-remediation-overview.md` (全体管理文書)。削除されている場合があります。
下流文書: `261206-wsl-auto-remediation-lightadr.md` (簡易 ADR)、`261206-wsl-auto-remediation-design.md` (最終仕様)、`261206-wsl-auto-remediation-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。ユーザーが編集した最新版を読み直し、上流文書の全体管理文書が存在する場合は、その再開手順に従って作業 WBS の `← **CURRENT**` の項目から再開します。存在しない場合は、各 Q の **Status** から未回答と未解決の Q を特定し、扱いをユーザーに確認してください。この文書には Q&A の本文だけを置き、新しい Q は末尾へ追記します。作業 WBS、質問一覧、観点別の確認などの管理情報をこの文書へ追加しないでください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261206 WSL 自動対策 検討

ファイル名: `261206-wsl-auto-remediation-discussion.md`

## 明確化のための確認項目

### Q-001 今回対策する案件の選択

**Status**

解決済み

**Question**

[261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の残課題のうち、今回 1 案件として対策するものはどれですか。

**Context**

- **経緯と背景**: 「WSL 環境のみで完結し、ユーザーの手作業を必要としない」課題を、対策元の 44 件から洗い出しました。分類の根拠は、各課題の「現状の事象」「恒久対応案」「経緯と見送り理由」の記載と、実行環境の確認です。実行環境は WSL2 で、`go` は PATH にありませんが、モジュール キャッシュの Go 1.27.3 で `go test` を実行できます (非 race の `go test` の成功と、`-race` のテスト バイナリのビルドの成功は確認しました)。
- **対象外にした課題と理由**:

| 区分 | 課題 ID | 理由 |
| --- | --- | --- |
| 実機・実環境・Windows が必要 | BL-070、BL-099、BL-101、BL-111、BL-112、BL-119、BL-123、BL-124、BL-125 | 実際の端末、OpenSSH 8.4、遅い SSH 経路、Windows、実際のサービス、実際の VS Code 接続など、WSL の外が必要 |
| 失敗を再現できていない | BL-106、BL-108、BL-118 | 間欠的な失敗で、直ったかを確かめる手段がない (BL-106 は、失敗を観測した時点で直す方針が合意済み。BL-108 と BL-118 は、WSL で `-race` 付きの繰り返し実行を試みましたが、再現も結論も得られていません) |
| 仕様や挙動の判断が多い機能追加 | BL-039、BL-045〜BL-053、BL-097、BL-113、BL-114、BL-117 | 引数や出力の仕様をユーザーが決める必要があり、自動では進められない。BL-117 は名称変更で影響が大きい |
| 外部環境が必要 | BL-078、BL-079 | GitHub の設定、dependabot、リリース権限、`govulncheck` のネットワーク確認が必要。効果を WSL では確かめられない |
| 文書の全体的な見直し | BL-089〜BL-091、BL-093〜BL-096、BL-098 | 数が多く、判断を要する記述の書き換えが中心。機械的な検査で受入条件を定めにくい |
| 規模が大きい | BL-068、BL-069 | 更新と削除の経路の新設で、対象の接続先 (SSH ホスト、コンテナ) が必要 |

- **候補**: 残る課題のうち、WSL で実行でき、機械的な検査で受入条件を定められるものは次のとおりです。

| 候補 | 課題 ID | 内容 | WSL での検証 | WSL では検証できない部分 |
| --- | --- | --- | --- | --- |
| A | BL-072 | `manifest.json` と `version.env` の一致を確かめるテストの追加、`SKILL.md` の版の直接の記述の置き換え、共有する段落の整理、開発ガイドの更新手順への `manifest.json` の追記 | node と sh のテスト、`go test` (文書のリンクの検査) | なし |
| B | BL-126 | 正本の文書 (`docs/ja/`、`docs/en/`、`README.md`、`SKILL.md`) から `docs/prompts/` へのリンクを検出する検査を `internal/doclinks` に追加する (外部 URL の確認は、容認済み (旧 Q-002) のため含めない) | `go test ./internal/doclinks` | なし |
| C | BL-080 | `make check` (`gofmt -l`、`go vet`、`go test -race`、スキルのテスト) の追加、使われていない `.gitignore` の項目の整理、開発ガイドへの `sh` の要件の追記 | `make check` の実行 | Windows の cmd.exe での失敗の解消 (開発ガイドへの記載で扱う) |
| D | BL-076 | `remote.sh` と `deploy.sh` のスタブを使う sh のテスト、版の範囲の判定 (`satisfies`、`Test-EngineRange`) の表のテスト、`remote-dns.test.mjs` の win32 での除外 | sh と node と python のテスト | `.ps1` の `Test-EngineRange` の実行 (PowerShell が必要) |
| E | BL-071 | 3 つのスキルで重複した補助処理の正本の決定と、複製の一致を確かめる CI | 複製の一致の検査 | BusyBox と macOS での動作 |
| F | BL-062 | チャネル、bridge、ポリシー、フラグの回帰テストの追加 | `go test -race` | Windows の DACL の確認 |

- **候補 A の根拠** ([BL-072](../past/261206-remediation-phase7-backlog.md#bl-072-版ポート範囲説明の重複)): `manifest.json` の `4.144.0` が `version.env` の複製であることは、いま読んで確かめられます。code-server の版を上げたときに、remote-dns の専用コピー モードが止まる実害が明記されています。受入条件は「版とポートの範囲が 1 か所で定義され、ほかは導くか、一致を検査される」で、テストとして書けます。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) BL-072 版・ポート範囲・説明の重複
- [ ] B: BL-126 文書のリンクの検査の対象外の項目 (正本から `docs/prompts/` へのリンクの検出)
- [ ] C: BL-080 Makefile の前提と .gitignore
- [ ] D: BL-076 スキルのテスト不足
- [ ] E: BL-071 スキル間で重複したヘルパーのずれ
- [ ] F: BL-062 危険度の高い処理の回帰テスト不足
- [ ] G: その他 (課題 ID と理由を補足に記入)
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda (検討用 Markdown を直接編集)  
回答日時: 2026-12-06 22:57:00 JST

**Assessment**

A (BL-072) が選択され、補足はない。推奨案と一致する。ほかの選択肢にチェックはなく、単一選択として有効。BL-072 の現状の記載は、転記元の行番号がずれている (例: `SKILL.md:131` の `4.144.0` は現在も同じ行に存在する。`manifest.json` の版は 3〜4 行目) が、事象は現在も有効であることを確認した。範囲の確認事項は [Q-002](#q-002-bl-072-の今回の対策範囲) で確認する。

**Recommendation**

推奨: A  
優先した基準: 受入条件を機械的に定められること、WSL で全範囲を検証できること、放置した場合の実害が具体的であること、変更量を 1 案件に収められること。  
理由: A は実害 (code-server の更新で remote-dns が止まる) が明記されており、検査を足すことで再発を防げます。B は最も小さく確実ですが、現状の事象が「機械的に確かめていない」ことだけで、実害は記載されていません。C と D は WSL の外の確認が残ります。E と F は範囲が広く、1 案件には大きすぎます。なお、A は「`SKILL.md` の記述の置き換え」と「共有する段落の整理」の範囲を、続く Q で個別に確認します。

**Related**

[BL-072](../past/261206-remediation-phase7-backlog.md#bl-072-版ポート範囲説明の重複)、[BL-126](../past/261206-remediation-phase7-backlog.md#bl-126-文書のリンクの検査の対象外の項目)、[BL-080](../past/261206-remediation-phase7-backlog.md#bl-080-makefile-の前提と-gitignore)、[BL-076](../past/261206-remediation-phase7-backlog.md#bl-076-スキルのテスト不足)、[BL-071](../past/261206-remediation-phase7-backlog.md#bl-071-スキル間で重複したヘルパーのずれ)、[BL-062](../past/261206-remediation-phase7-backlog.md#bl-062-危険度の高い処理の回帰テスト不足)

### Q-002 BL-072 の今回の対策範囲

**Status**

解決済み

**Question**

BL-072 の「現状の事象」に挙がる 6 つの小項目のうち、今回の案件で対策するものはどれですか。

**Context**

- **経緯と背景**: [Q-001](#q-001-今回対策する案件の選択) で BL-072 が選ばれました。BL-072 は、性質の違う小項目を 1 つにまとめています。ユーザーが示していない範囲を AI が補えないため、範囲を確認します。
- **根拠資料**: [BL-072](../past/261206-remediation-phase7-backlog.md#bl-072-版ポート範囲説明の重複)。以下の「現状」は、`main` (`7acded5`) で確認しました。

| 小項目 | 現状 (確認結果) | 対策の内容 (BL-072 の恒久対応案) | 受入条件の確認 |
| --- | --- | --- | --- |
| 1. 版の複製の一致 | `manifest.json` の `codeServerVersion` (`4.144.0`) と `vscodeVersion` (`1.144.0`) が `version.env` の複製。`linux-amd64`、`linux-arm64` の `archiveSha256` も `version.env` の SHA-256 の複製の可能性がある (比較は設計時に確認する) | `manifest.json` が `version.env` と一致することを確かめるテストを追加する。開発ガイド (`docs/ja/development.md:319` の更新手順) に `manifest.json` を加える | テスト (node または sh)。WSL で実行可 |
| 2. SKILL.md の版の直接の記述 | code-server の `SKILL.md:131` に、`4.144.0` と `code-server-4.144.0-remote-dns-v1` が直接書かれている | `<version>` に置き換える | `grep` による検査。WSL で実行可 |
| 3. ポート範囲の glob | `80[0-7]?` が code-server の `SKILL.md:51-55`、`:121` と、connect の `SKILL.md` にある。範囲の正本は `version.env` の `CODE_SERVER_PORT_FIRST`、`CODE_SERVER_PORT_LAST` | 範囲と glob の一致を検査するテストを追加する (BL-072 の本文は、ポート範囲の具体的な対策を挙げていない) | テスト。WSL で実行可 |
| 4. 重複した説明の段落 | 「MCP なしでは `remote-hands call TOOL`」の段落が 4 つのスキルに、プロキシの区別の段落が 4 つのスキルにある | 共有する段落を 1 つのスキルに置き、ほかはそれを参照する | 機械的な検査は難しい。文面の書き換えを伴う |
| 5. `HSVR_*` と `OUT_DIR` の文書化 | VS Code Remote - SSH の `common.sh` の `HSVR_SSHD_PORT`、`HSVR_SSHD`、`HSVR_PLACE_MIB` と、`fetch.sh` の `OUT_DIR` が SKILL.md にない | SKILL.md に記載する | 記載の有無を `grep` で検査できる |
| 6. `extensions.txt` の注記 | `defaults/extensions.txt:1` が、版を「resolved during image build」としている (現在は、イメージのビルドを行わない) | 注記を実態に合わせる | `grep` による検査 |

- **各案の具体例**: 小項目 2 を実施すると、`SKILL.md` は次のようになります。

```text
現状: ... prepares/verifies the sibling `code-server-4.144.0-remote-dns-v1` copy ... supports pinned official Linux amd64/arm64 4.144.0 archives
置換後: ... prepares/verifies the sibling `code-server-<version>-remote-dns-v1` copy ... supports the pinned official Linux amd64/arm64 archives of `CODE_SERVER_VERSION` in `version.env`
```

**Answer**

選択方式: 複数選択

- [x] A: (推奨) 小項目 1: 版の複製の一致のテストと、開発ガイドの更新手順への追記
- [x] B: (推奨) 小項目 2: SKILL.md の版の直接の記述の置き換え
- [x] C: (推奨) 小項目 3: ポート範囲と glob の一致の検査
- [ ] D: 小項目 4: 重複した説明の段落の整理
- [x] E: (推奨) 小項目 5: `HSVR_*` と `OUT_DIR` の SKILL.md への記載
- [x] F: (推奨) 小項目 6: `extensions.txt` の注記の修正
- [ ] G: その他
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda (検討用 Markdown を直接編集)  
回答日時: 2026-12-06 22:58:00 JST

**Assessment**

A、B、C、E、F が選択され、D は未選択。補足はない。複数選択の質問であり、選択は推奨案と一致する。D (重複した説明の段落の整理) は、今回の対象外として、この案件の残課題一覧へ転記する。範囲内の 5 項目はいずれも機械的な検査で受入条件を定められるため、追加の質問は不要と判断した。実装の方法 (テスト ファイルの置き場所など) は、最終仕様で提示し、第 2 ゲートで承認を受ける。

**Recommendation**

推奨: A、B、C、E、F  
優先した基準: 受入条件を機械的な検査で確認できること、WSL で検証できること、変更の影響が文書とテストに限られること。  
理由: D は、どのスキルに正本の段落を置くか、他のスキルから何を参照させるかの設計判断を伴い、文面の書き換えも広い範囲に及びます。機械的な受入条件も定めにくいため、今回は外し、残課題 (`261206-wsl-auto-remediation-backlog.md`) へ転記することを推奨します。ただし、D を含める選択も可能です。含める場合は、正本を置くスキルを続く Q で確認します。

**Related**

[Q-001](#q-001-今回対策する案件の選択)、[BL-072](../past/261206-remediation-phase7-backlog.md#bl-072-版ポート範囲説明の重複)
