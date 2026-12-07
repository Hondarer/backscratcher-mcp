// Package doclinks holds only tests: they check the relative links and heading anchors of the
// repository's Markdown documents (README.md, AGENTS.md, docs/, and each skill's SKILL.md).
// Source-of-truth documents (docs/ja/, docs/en/, README.md, docs/README.md, and each skill's
// SKILL.md) fail when a relative link resolves to docs/prompts/.
// backscratcher does not use this package.
package doclinks
