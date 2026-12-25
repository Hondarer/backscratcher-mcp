VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/hondarer/backscratcher-mcp/internal/version.Version=$(VERSION)
GOBUILD := CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)"

# Remote targets (backscratcher --mcp) run on Linux and Windows; local bridge mode (backscratcher bridge) also supports macOS.
TARGETS := linux-amd64 linux-arm64 windows-amd64 windows-arm64 darwin-amd64 darwin-arm64

# Bundled binaries for standalone operation of the backscratcher-connect skill
SKILL_DIR := .agents/skills/backscratcher-connect
SKILL_BIN := $(SKILL_DIR)/bin

# Output directory for release archives
RELEASE_DIR := dist/release

# Prebuilt remote DNS adapters for Linux targets without a C compiler.
# Each one is built natively on an old glibc (CI uses AlmaLinux 8) so it loads on older targets too.
DNS_SRC := internal/remotedns/assets/preload.c
DNS_ARCHS := amd64 arm64
DNS_LIBS := $(foreach a,$(DNS_ARCHS),dist/libbackscratcher_dns-linux-$(a).so)
DNS_HOST_ARCH = $(patsubst x86_64,amd64,$(patsubst aarch64,arm64,$(shell uname -m)))
# Highest glibc symbol version an adapter may require (the aarch64 baseline is 2.17)
DNS_GLIBC_MAX := 2.17

.PHONY: all build dist skill-bin dns-lib release test test-race cover size vet vet-cross clean $(TARGETS) \
	check check-modes check-encoding check-gofmt check-node check-shellcheck check-python \
	check-engine-range check-completion check-vulncheck

all: vet test build

# Build for the local host OS/architecture
build:
	$(GOBUILD) -o dist/backscratcher$(if $(filter windows,$(shell go env GOOS)),.exe) ./cmd/backscratcher

# Cross-compile all target binaries and populate the skill bin/ directory
dist: $(TARGETS)
	$(MAKE) skill-bin

skill-bin:
	mkdir -p $(SKILL_BIN)
	cp dist/backscratcher-*-* $(wildcard dist/libbackscratcher_dns-linux-*.so) $(SKILL_BIN)/
	echo $(VERSION) > $(SKILL_BIN)/VERSION

$(TARGETS):
	GOOS=$(word 1,$(subst -, ,$@)) GOARCH=$(word 2,$(subst -, ,$@)) \
		$(GOBUILD) -o dist/backscratcher-$@$(if $(findstring windows,$@),.exe) ./cmd/backscratcher

# Build the remote DNS adapter for the host architecture (Linux only)
dns-lib: dist/libbackscratcher_dns-linux-$(DNS_HOST_ARCH).so

# Only the host architecture can be built here; release builds receive the others from CI.
# The symbol check rejects adapters that would not load on targets with an older glibc.
dist/libbackscratcher_dns-linux-%.so: $(DNS_SRC)
	@test "$*" = "$(DNS_HOST_ARCH)" || { echo "$@: build it on Linux/$* with 'make dns-lib'" >&2; exit 1; }
	mkdir -p dist
	$(CC) -Wall -Wextra -Werror -O2 -fPIC -shared -o $@ $< -ldl -pthread
	@v=$$(objdump -T $@ | grep -o 'GLIBC_[0-9][0-9.]*' | sed 's/^GLIBC_//' | sort -uV | tail -n 1); \
	if [ -z "$$v" ] || [ "$$(printf '%s\n%s\n' "$$v" "$(DNS_GLIBC_MAX)" | sort -V | tail -n 1)" != "$(DNS_GLIBC_MAX)" ]; then \
		echo "$@ requires GLIBC_$$v (limit $(DNS_GLIBC_MAX)); build on an older glibc" >&2; rm -f $@; exit 1; \
	fi; \
	echo "$@: highest glibc symbol version $$v"

# Package release archives (zip and tar.gz) matching GitHub source archive layout
# (root directory backscratcher-mcp-<tag>, including a leading v) with prebuilt binaries and
# remote DNS adapters in dist/ and $(SKILL_BIN)/.
# Tag v20261031.1.0 produces backscratcher-mcp-v20261031.1.0-bin.zip and .tar.gz.
ARCHIVE := backscratcher-mcp-$(VERSION)
STAGE := $(RELEASE_DIR)/stage

release: $(DNS_LIBS) dist
	rm -rf $(RELEASE_DIR)
	mkdir -p $(STAGE)/$(ARCHIVE)/dist
	git archive HEAD | tar -x -C $(STAGE)/$(ARCHIVE)
	cp dist/backscratcher-*-* $(DNS_LIBS) $(STAGE)/$(ARCHIVE)/dist/
	cp -R $(SKILL_BIN) $(STAGE)/$(ARCHIVE)/$(SKILL_DIR)/
	tar -C $(STAGE) -czf $(RELEASE_DIR)/$(ARCHIVE)-bin.tar.gz $(ARCHIVE)
	cd $(STAGE) && zip -qr ../$(ARCHIVE)-bin.zip $(ARCHIVE)
	rm -rf $(STAGE)

test:
	go test ./...

test-race:
	go test -race ./...

# Coverage profile and Markdown table (per package and total) in dist/, which is git-ignored.
# Package rates are weighted by statements, like the "coverage:" line of go test.
COVER_PROFILE := dist/coverage.out
COVER_TABLE := dist/coverage.md

cover:
	mkdir -p dist
	go test -coverprofile=$(COVER_PROFILE) ./...
	@{ \
		echo '| Package | Coverage |'; \
		echo '| --- | ---: |'; \
		awk -F'[ :]' 'NR > 1 { f = $$1; sub(/\/[^\/]*$$/, "", f); n[f] += $$3; if ($$4 > 0) c[f] += $$3 } \
			END { for (p in n) printf "| %s | %.1f%% |\n", p, n[p] ? 100 * c[p] / n[p] : 0 }' $(COVER_PROFILE) | sort; \
		go tool cover -func=$(COVER_PROFILE) | awk '$$1 == "total:" { print "| **total** | **" $$3 "** |" }'; \
		echo; echo 'Table: Statement coverage of go test ./...'; \
	} > $(COVER_TABLE)
	@cat $(COVER_TABLE)

# Size of the release binary (linux/amd64, release flags) and the symbol size per module. The
# symbols are stripped from the release binary, so a second binary without -s -w is built for
# "go tool nm -size" (kept in dist/size/, which the dist and release globs do not match). Packages map to modules with go list; the standard library is one line.
# "(other)" collects symbols that belong to no package (runtime tables, type data). Zero-initialized
# data (nm types B and b, the .bss section) takes no space in the file and is not counted.
SIZE_BIN := dist/backscratcher-linux-amd64
SIZE_SYM := dist/size/backscratcher-linux-amd64-symbols
SIZE_MAP := dist/size/packages.txt

size:
	mkdir -p dist/size
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(SIZE_BIN) ./cmd/backscratcher
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o $(SIZE_SYM) ./cmd/backscratcher
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go list -deps -f '{{.ImportPath}} {{if .Standard}}std{{else if .Module}}{{.Module.Path}}@{{.Module.Version}}{{end}}' ./cmd/backscratcher > $(SIZE_MAP)
	@echo "$(SIZE_BIN): $$(wc -c < $(SIZE_BIN)) bytes"
	@go tool nm -size $(SIZE_SYM) | awk -v mapfile=$(SIZE_MAP) ' \
		BEGIN { while ((getline line < mapfile) > 0) { split(line, a, " "); sub(/@$$/, "", a[2]); mod[a[1]] = (a[2] == "" ? "(main module)" : a[2]) } } \
		$$3 ~ /^[Bb]$$/ { next } \
		{ name = $$4; for (i = 5; i <= NF; i++) name = name " " $$i; \
		  gsub(/\[[^]]*\]/, "", name); sub(/^\(\*?/, "", name); \
		  n = split(name, parts, "/"); last = parts[n]; sub(/\..*/, "", last); \
		  pkg = last; for (i = n - 1; i >= 1; i--) pkg = parts[i] "/" pkg; \
		  m = (pkg in mod) ? mod[pkg] : "(other)"; \
		  if (m == "std") m = "(standard library)"; sum[m] += $$2; total += $$2 } \
		END { for (m in sum) printf "%d %s\n", sum[m], m; printf "%d (total of symbols)\n", total }' | sort -k1,1nr | \
		awk 'BEGIN { print "| Module | Symbol size (bytes) |"; print "| --- | ---: |" } \
			/\(total of symbols\)$$/ { t = $$1; next } { printf "| %s | %d |\n", substr($$0, index($$0, " ") + 1), $$1 } \
			END { printf "| **total of symbols** | **%d** |\n", t }'
	@echo; echo 'Table: Symbol size per module (unstripped linux/amd64 build)'

vet: vet-cross
	go vet ./...

vet-cross:
	GOOS=windows go vet ./...
	GOOS=darwin go vet ./...

# The checks shared with the Linux jobs of CI (.github/workflows/ci.yml), which calls these targets
# except for vet and test: it runs vet-cross, and go vet and go test directly.
# Checks that need an optional tool (bash, node, shellcheck, python3, ruff) are skipped with a message when
# the tool is missing, except in CI (the CI environment variable is set), where a missing tool is an error.
# Not part of check: cover, and tests that need containers or sudo (see docs/en/development.md).
check: check-modes check-encoding check-gofmt vet test test-race check-node check-shellcheck check-python check-engine-range check-completion check-vulncheck

# Skills tell agents to run their scripts directly, so every script must be executable.
check-modes:
	@bad=$$(git ls-files -s -- '.agents/skills/*.sh' | awk '$$1 != "100755" {print $$4}'); \
	if [ -n "$$bad" ]; then \
		echo "these scripts are not executable (fix with: git update-index --chmod=+x FILE):"; \
		echo "$$bad"; exit 1; \
	fi

# Text files are UTF-8 without a BOM and with LF line endings (.cmd and .bat use CRLF); skill
# scripts are ASCII only, as Windows PowerShell 5.1 reads a .ps1 without a BOM as ANSI.
check-encoding:
	@fail=0; cr=$$(printf '\r'); \
	text=$$(git grep -I -l -e '' -- . || true); \
	crs=$$(printf '%s\n' "$$text" | grep -v -E '\.(cmd|bat)$$' | while IFS= read -r f; do \
		[ -n "$$f" ] && grep -q "$$cr" "$$f" && echo "$$f"; \
	done || true); \
	if [ -n "$$crs" ]; then echo "these files contain CR (use LF line endings):"; echo "$$crs"; fail=1; fi; \
	boms=$$(printf '%s\n' "$$text" | while IFS= read -r f; do \
		[ -n "$$f" ] && [ "$$(head -c 3 "$$f" | od -An -tx1 | tr -d ' \n')" = efbbbf ] && echo "$$f"; \
	done || true); \
	if [ -n "$$boms" ]; then echo "these files start with a UTF-8 BOM (save them without a BOM):"; echo "$$boms"; fail=1; fi; \
	nonascii=$$(git ls-files -z -- '.agents/skills/*.sh' '.agents/skills/*.ps1' '.agents/skills/*.mjs' '.agents/skills/*.py' '.agents/skills/*.env' | \
		LC_ALL=C xargs -0 -r grep -l -P '[^\x00-\x7F]' || true); \
	if [ -n "$$nonascii" ]; then echo "these skill scripts contain non-ASCII characters:"; echo "$$nonascii"; fail=1; fi; \
	exit $$fail

check-gofmt:
	@bad=$$(git ls-files -z -- '*.go' | xargs -0 gofmt -l); \
	if [ -n "$$bad" ]; then \
		echo "these files are not gofmt-formatted (fix with: gofmt -w FILE):"; \
		echo "$$bad"; exit 1; \
	fi

check-node:
	@if command -v node >/dev/null 2>&1; then \
		node --test .agents/skills/*/tests/*.test.mjs; \
	elif [ -n "$$CI" ]; then echo "node is required in CI" >&2; exit 1; \
	else echo "check-node: node not found, skipped"; fi

# The version range table of the code-server skill, for resolve_extensions.py.
check-engine-range:
	@if command -v python3 >/dev/null 2>&1; then \
		python3 .agents/skills/backscratcher-code-server/tests/engine-range.test.py; \
	elif [ -n "$$CI" ]; then echo "python3 is required in CI" >&2; exit 1; \
	else echo "check-engine-range: python3 not found, skipped"; fi

# Loads the shell completions into bash, and into zsh and fish when they are installed;
# BACKSCRATCHER_COMPLETION_REQUIRE lists the shells that must be present.
check-completion:
	@if command -v bash >/dev/null 2>&1; then \
		dir=$$(mktemp -d) && trap 'rm -rf "$$dir"' EXIT && \
		go build -o "$$dir/backscratcher$$(go env GOEXE)" ./cmd/backscratcher && \
		bash scripts/check-completion.sh "$$dir/backscratcher$$(go env GOEXE)"; \
	elif [ -n "$$CI" ]; then echo "bash is required in CI" >&2; exit 1; \
	else echo "check-completion: bash not found, skipped"; fi

# -x with SCRIPTDIR follows the "# shellcheck source=" hints of sourced libraries.
check-shellcheck:
	@if command -v shellcheck >/dev/null 2>&1; then \
		shellcheck --version; \
		git ls-files -z -- '.agents/skills/*.sh' | xargs -0 shellcheck -x -P SCRIPTDIR; \
	elif [ -n "$$CI" ]; then echo "shellcheck is required in CI" >&2; exit 1; \
	else echo "check-shellcheck: shellcheck not found, skipped"; fi

# py_compile writes its byte code under dist/. ruff runs with its default rules only (--isolated
# ignores any user configuration) and without a cache in the repository.
check-python:
	@if command -v python3 >/dev/null 2>&1; then \
		git ls-files -z -- '*.py' | PYTHONPYCACHEPREFIX="$(CURDIR)/dist/pycache" xargs -0 -r python3 -m py_compile; \
	elif [ -n "$$CI" ]; then echo "python3 is required in CI" >&2; exit 1; \
	else echo "check-python: python3 not found, skipped"; fi
	@if command -v ruff >/dev/null 2>&1; then \
		ruff --version; \
		git ls-files -z -- '*.py' | xargs -0 -r ruff check --isolated --no-cache; \
	elif [ -n "$$CI" ]; then echo "ruff is required in CI" >&2; exit 1; \
	else echo "check-python: ruff not found, skipped"; fi

# govulncheck reports known vulnerabilities in functions the program actually calls. Its version is
# pinned by the tool directive in go.mod; it is not linked into the released binary.
check-vulncheck:
	go tool govulncheck ./...

clean:
	rm -rf dist $(SKILL_BIN)
