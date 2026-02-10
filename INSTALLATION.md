# Installation

Decision Trace Engine is a lightweight, audit-grade decision logging and verification tool designed for regulated systems such as banking, fintech, and compliance-critical platforms.

This document explains how to install and run the Decision Trace Engine.

---

## Requirements

- Go 1.20 or newer
- Git
- Unix-like environment (Linux, macOS, WSL)

---

## Install as a CLI Tool (Recommended)

The fastest way to install Decision Trace Engine is via Go's native installer.

```bash
go install github.com/MethasMP/decision-trace-engine/cmd/decision@latest
```

After installation, ensure that `$GOPATH/bin` or `$HOME/go/bin` is in your `PATH`.

Verify installation:

```bash
decision --help
```

---

## Run Without Installing (Development / Demo)

You can also run the tool directly from source:

```bash
git clone https://github.com/MethasMP/decision-trace-engine.git
cd decision-trace-engine
go run cmd/decision/main.go record
```

---

## Available Commands

```text
decision record        # Record a decision
decision verify        # Verify decision trace integrity
decision replay <id>   # Replay a recorded decision
```

---

## Output Files

The engine writes decision records to a local file:

```text
trace.log
```

This file uses **JSON Lines (JSONL)** format:
- One decision per line
- Append-only
- Tamper-evident

⚠️ Do not edit or reformat this file manually.

---

## Integration Model

Decision Trace Engine does not replace your business logic.

Typical usage:

1. Your system makes a decision
2. Input, output, and rule version already exist
3. Decision Trace Engine records a snapshot

Example (conceptual):

```go
DecisionTrace.Record(input, output, ruleVersion)
```

---

## Next Steps

- Read `ARCHITECTURE.md` for system design
- Read `TESTING.md` to understand verification behavior
- See `examples/` for demonstration scenarios

---

## SEO Keywords

audit logging, decision trace, compliance logging, fintech audit, banking system audit, immutable logs, decision verification
