<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-06 23:05:00 JST
最終更新エージェント: kiro (Kiro CLI) / セッション ID: sess_e51a7950-eb03-4540-b3c3-e1c12ed9f624
稼働 OS: Linux (WSL)
上流文書: `261206-wsl-auto-remediation-overview.md` (全体管理文書)、`261206-wsl-auto-remediation-discussion.md` (検討用 Markdown)、`261206-wsl-auto-remediation-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: `261206-wsl-auto-remediation-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。存在しない場合は、この文書を単体の最終仕様として扱います。承認されていない最終仕様に従って、対象成果物を変更してはなりません。
-->

# 261206 WSL 自動対策 最終仕様

ファイル名: `261206-wsl-auto-remediation-design.md`

## 目的と範囲

[BL-072](../past/261206-remediation-phase7-backlog.md#bl-072-版ポート範囲説明の重複) のうち、小項目 1、2、3、5、6 を対策します。code-server の版やポート範囲を更新したときに、複製された記述が取り残されることを、テストで検出できるようにします。

対象外: 小項目 4 (重複した説明の段落の整理)。この案件の残課題一覧へ転記します。

## 変更内容

### 1. 版の複製の一致 (小項目 1)

新規ファイル `.agents/skills/remote-hands-code-server/tests/version-consistency.test.mjs` に、次のテストを置きます。`version.env` を正本とし、`KEY=VALUE` 形式の行を解析します (`#` で始まる行と空行は読み飛ばします)。

| 検査 | 比較する値 |
| --- | --- |
| remote-dns の版 | `scripts/linux/remote-dns/manifest.json` の `codeServerVersion` と `CODE_SERVER_VERSION`、`vscodeVersion` と `CODE_SERVER_VSCODE_VERSION` |
| remote-dns のアーカイブの SHA-256 | `manifest.json` の `platforms.linux-amd64.archiveSha256` と `CODE_SERVER_LINUX_AMD64_SHA256`、`platforms.linux-arm64.archiveSha256` と `CODE_SERVER_LINUX_ARM64_SHA256` |

失敗時のメッセージには、比較した 2 つのファイルと値を含めます。

開発ガイド `docs/ja/development.md` の「code-server のバージョンを更新する手順」の手順 1 に、`scripts/linux/remote-dns/manifest.json` の版と `archiveSha256`、および、版が変わると変わる、置換対象ファイルの `sha256` と置換規則 (remote-dns を使う場合) の更新を加えます。あわせて、スキルの自動テストの説明に、新しいテストを加えます。`docs/en/development.md` に同じ変更を同時に反映します。

> [!NOTE]
> 置換対象ファイルの `sha256` と置換規則は、アーカイブの展開が必要なため、このテストでは検査しません。版を上げたときは、`remote-dns.test.mjs` と実機での確認が必要です。

### 2. SKILL.md の版の直接の記述 (小項目 2)

`.agents/skills/remote-hands-code-server/SKILL.md` の、`4.144.0` の直接の記述を、版に依存しない表現にします。

```text
現行: prepares/verifies the sibling `code-server-4.144.0-remote-dns-v1` copy ... It supports pinned official Linux amd64/arm64 4.144.0 archives
変更後: prepares/verifies the sibling `code-server-<version>-remote-dns-v1` copy ... It supports the pinned official Linux amd64/arm64 archives of the version in `version.env`
```

テストは、`SKILL.md` に `CODE_SERVER_VERSION` の値と `CODE_SERVER_VSCODE_VERSION` の値が、文字列として含まれないことを確かめます。

### 3. ポート範囲と glob の一致 (小項目 3)

同じテスト ファイルに、次の検査を置きます。範囲の正本は、`version.env` の `CODE_SERVER_PORT_FIRST` から `CODE_SERVER_PORT_LAST` です。

- 検査の対象のファイルは、code-server の `SKILL.md` と、connect の `SKILL.md` (`.agents/skills/remote-hands-connect/SKILL.md`) です。
- ホストとポートの glob (`127.0.0.1:` に続く、`[` または `?` を含むポート) をすべて取り出し、glob をポート番号の正規表現に変換して、0〜65535 のうち、一致するポートの集合が `FIRST`〜`LAST` と一致することを確かめます。`[` の集合 (`[0-7]` など) と `?` だけを扱い、ほかのメタ文字が現れたら失敗します。
- `8000–8079` や `8000-8079` の形の範囲の表記を取り出し、`FIRST`〜`LAST` と一致することを確かめます。
- 取り出せた glob が 1 件もないときは、検査の抜けを防ぐために失敗します。

connect のスキルが存在しない配置では、connect の検査を省きます (配布物は単体で動く必要があるため)。

### 4. `HSVR_*` と `OUT_DIR` の文書化 (小項目 5)

`.agents/skills/remote-hands-vscode-remote-ssh/SKILL.md` に、次を記載します。

- 環境変数で上書きできる `HSVR_SSHD_PORT` (内側の sshd のポート。既定は 2222)、`HSVR_SSHD` (sshd のパス。既定は `/usr/sbin/sshd`)、`HSVR_PLACE_MIB` (配置に要する空き容量の MiB。既定は 768)。どの手順で設定するか (`start.sh` を実行する `job_start` の環境) と、`HSVR_SSHD_PORT` を変えたときに、`forward_open` の `port` と、`--forward-local-allow-host` の規則を同じポートにそろえる必要があることを書きます。
- `scripts/client/fetch.sh` と `fetch.ps1` の第 3 引数 `OUT_DIR` (既定はスキルの `packages/`)。

新規ファイル `.agents/skills/remote-hands-vscode-remote-ssh/tests/options-doc.test.mjs` に、次の検査を置きます。

- `scripts/linux/common.sh` の `HSVR_X=${HSVR_X:-...}` の形の行 (環境変数で上書きできる設定) の `HSVR_X` が、すべて `SKILL.md` に含まれる。
- `scripts/client/fetch.sh` の使用法の行に `OUT_DIR` があり、`SKILL.md` にも `OUT_DIR` が含まれる。

### 5. `extensions.txt` の注記 (小項目 6)

`.agents/skills/remote-hands-code-server/defaults/extensions.txt` の 1 行目を、実際の動作に合わせます。版は、クライアントの `download` が、`version.env` の `CODE_SERVER_VSCODE_VERSION` と互換な版に解決します (`scripts/lib/resolve_extensions.py` の `--vscode`)。

```text
変更後: # One extension per line. Version is optional; download resolves it to one compatible with CODE_SERVER_VSCODE_VERSION in version.env.
```

> [!NOTE]
> `defaults/` の内容は `code-server-container` の既定値と共通です。コメントの変更は、拡張機能の解析に影響しません (`#` 以降はコメント)。実装時に、`download.sh`、`download.ps1`、`extensions.test.sh` が、1 行目を意味のある内容として扱っていないことを確認します。

### 6. CI

`.github/workflows/ci.yml` の Node.js のテストの手順を、`.agents/skills/remote-hands-code-server/tests/*.test.mjs` から `.agents/skills/*/tests/*.test.mjs` に広げ、vscode-remote-ssh スキルの新しいテストも実行します。開発ガイドの該当の記述 (`docs/ja/development.md`、`docs/en/development.md`) も合わせます。

> [!IMPORTANT]
> CI の変更は、GitHub 上の実行でしか確認できません。WSL では、同じコマンド (`node --test '.agents/skills/*/tests/*.test.mjs'`) の実行で代替します。

## 正本ドキュメントへの反映

- `docs/ja/development.md`、`docs/en/development.md`: 上記 1 と 6 の変更。日本語版を先に編集し、同じコミットで英語版に反映します。
- `README.md`、`docs/README.md`、各 `SKILL.md`: 履歴を書きません (`AGENTS.md` の文書規約)。`SKILL.md` は、現行の仕様だけを書きます。

## 受入条件

1. `node --test '.agents/skills/*/tests/*.test.mjs'` を WSL (Linux) で実行し、新しいテストがすべて成功する。既存の `remote-dns.test.mjs` と `language-packs.test.mjs` の結果は、変更前後で同じである。
2. 次の変更を、一時的に加えた状態で、対応するテストが失敗し、メッセージから原因が分かる。確認後、変更は元に戻す。
   - `manifest.json` の `codeServerVersion` を変える。
   - `manifest.json` の `linux-arm64` の `archiveSha256` を変える。
   - `version.env` の `CODE_SERVER_PORT_LAST` を変える。
   - code-server の `SKILL.md` の glob を `80[0-6]?` に変える。
   - code-server の `SKILL.md` に `CODE_SERVER_VERSION` の値を書く。
   - vscode-remote-ssh の `SKILL.md` から `HSVR_SSHD_PORT` を消す。
3. `bash .agents/skills/remote-hands-code-server/tests/extensions.test.sh` が、変更前と同じ結果である (WSL で実行できない場合は、その旨を検証の記録に書く)。
4. `go test ./internal/doclinks` の失敗が、この案件の変更前から存在する 8 件 (`261202-remote-hands-rename-*` の記録) だけである。
5. 新規と変更したファイルは、UTF-8 (BOM なし)、LF で、`.mjs` と `extensions.txt` は ASCII だけである (CI の検査と同じ条件)。
6. `docs/ja/development.md` と `docs/en/development.md` の変更が対応している。

## 検証済みの範囲と未検証の範囲

| 項目 | 状態 | 方法と環境 |
| --- | --- | --- |
| 新しいテストの成功と、変更に対する失敗 | 未検証 (作業後に更新) | WSL2 (Linux 6.6.87.2-microsoft-standard-WSL2)、Node.js v24.21.0 |
| `ci.yml` の変更の GitHub Actions での実行 | 未検証 | プル リクエストの CI での確認が必要 |
| Windows と macOS でのテストの実行 | 未検証 | 新しいテストは、`process.getuid` などの OS 固有の機能を使わない設計だが、実行は WSL だけ |

## 制限事項

- 置換対象ファイルの `sha256` と置換規則は、検査しません。
- `SKILL.md` のポート範囲以外の記述 (`docs/` の文書、`README.md`) の glob と範囲は、検査しません。
- 小項目 4 (重複した説明の段落) は、対策しません。
