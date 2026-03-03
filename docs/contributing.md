# Contributing to commitment-engine

Thank you for your interest in contributing. This document covers how to get started, the contribution process, and what we're looking for.

---

## Getting Started

### Prerequisites

- Go 1.23 or later
- An Anthropic API key (for integration tests only — unit tests use the mock provider)

### Setup

```bash
git clone https://github.com/cosassistant/commitment-engine
cd commitment-engine
go mod download
go test ./...   # All tests should pass (uses mock LLM provider)
```

### Running with a real LLM

```bash
export ANTHROPIC_API_KEY=sk-ant-...
go test ./... -tags=integration
```

---

## What We're Looking For

### High-value contributions

- **Additional test patterns** — the testdata/ directory needs more real-world examples. The classifier accuracy depends on pattern coverage. If you have (anonymized) real-world Slack messages or meeting transcripts that contain commitments or look like commitments but aren't, add them.

- **Prompt improvements** — the classification prompt in `classifier/prompts.go` is the most important piece of code in the engine. Better prompts that improve F1 on the test suite are highly valued.

- **Improved sarcasm/hedging detection** — edge cases in the rule-based classifier (`classifier/rules.go`). If you find a false positive (non-commitment classified as commitment) or false negative (commitment missed), adding a test case + fix is welcome.

- **Non-English language test patterns** — commitments are made in every language. Test patterns for Spanish, French, German, Japanese, Chinese, and others are valuable. Language-specific prompt variants even more so.

- **Additional examples** — the `examples/` directory should cover every common integration pattern. Missing: GitHub Actions integration, Linear webhook, Google Meet transcript processing.

- **Documentation improvements** — if any architecture decision isn't clearly explained, or a concept is confusing, PRs to `/docs` are welcome.

- **Bug reports** — if the engine produces a wrong classification, opens a panic, or behaves unexpectedly, open an issue with the signal input and expected output.

### Lower priority (don't open a PR without discussion first)

- New dependencies — the library should stay minimal. Additional dependencies require strong justification.
- Storage layer — the engine intentionally has no storage opinion. We won't merge storage adapters into the core.
- Web framework / HTTP server — the engine is a library. HTTP servers belong in examples/.
- Alternative LLM provider implementations — welcome, but coordinate in an issue first.

---

## Development Workflow

### Branch naming

```
feature/classifier-hedging-detection
fix/scorer-nil-deadline-panic
docs/architecture-update
test/add-spanish-patterns
```

### Testing requirements

All PRs must:
- Pass `go test ./...` with zero failures
- Maintain or improve accuracy benchmarks (run `go test ./... -bench=.`)
- Not add dependencies without discussion

For classifier changes:
- Add test cases for the pattern you're addressing in `testdata/`
- Run the full test suite and report precision/recall change

### Commit style

```
classifier: add detection for conditional commitments

Adds pattern matching for "if X happens, then Y" constructs that
were previously being classified as soft commitments at 60%+ confidence.
Updated 8 test patterns in testdata/sarcasm_hedging.json.

Fixes #42
```

---

## Code Style

- Standard Go formatting: `gofmt` before committing
- Error wrapping: `fmt.Errorf("component: %w", err)` for stack-traceable errors
- No panics in library code except on programmer error (nil required config, etc.)
- All exported types and functions must have godoc comments
- Prefer explicit over implicit — the engine's logic should be readable without a PhD in the codebase

---

## Opening Issues

**For bugs:** Include the input signal(s), expected output, actual output, and Go version. If possible, reduce to the minimal example that reproduces the issue.

**For feature requests:** Describe the use case, not just the feature. "I want embedding-based entity resolution" is less useful than "I'm building a Slack bot where the same person goes by three different names and the fuzzy matcher misses the connections — here's an example."

**For discussion:** Architecture decisions, classification theory, behavioral nudging approaches — open a Discussion (not an Issue) for these.

---

## Testing Philosophy

This library uses the golden file pattern throughout. Test data lives in `testdata/` as JSON files. Tests load these files and assert against expected outputs. This makes it easy to:

- Add new test cases without writing new test code
- Review what the test suite covers (just read the JSON)
- Track accuracy changes between commits (run benchmarks before and after)

The mock LLM provider (`llm/mock.go`) returns deterministic responses based on input patterns. This allows all unit tests to run without an API key and without network access. The mock is not a simulation of LLM behavior — it's a test fixture that returns the "correct" response for each test pattern.

---

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

## Code of Conduct

Be direct and technical. Be kind. Assume good faith. Focus criticism on code and ideas, not people. If a contribution isn't merged, it's because it doesn't fit the library's scope or quality bar — not a judgment of the contributor.
