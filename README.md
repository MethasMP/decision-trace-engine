# Decision Trace Engine

Decision Trace Engine is a lightweight, audit-grade component for recording and
verifying system decisions. It is designed for regulated environments such as
financial services, banking, and compliance-critical systems.

The engine does **not** make decisions. It records decisions so they can be
proven later.

---

## Why This Exists

In many systems, decisions are logged but cannot be proven:

- Logs can be modified
- Context is missing
- Rules change over time
- Auditors cannot reliably reconstruct past decisions

Decision Trace Engine solves this by creating an immutable, verifiable decision
ledger.

---

## What This Project Is (and Is Not)

### This project **is**

- A decision audit primitive
- Tamper-evident (hash-chained) decision storage
- Deterministic and replayable
- Infrastructure-level, domain-agnostic

### This project **is not**

- A rules engine
- A credit scoring system
- An AI decision maker
- A business logic framework

---

## About Input and Output (Important)

Decision Trace Engine does **not** define or configure decision input or output.

### Where input/output come from

- **Input** is the data your system already uses to make a decision
- **Output** is the result your system already produces
- **Rule version** is the policy or logic identifier already used in your
  deployment

The engine simply records a snapshot of these values at decision time.

There are:

- ❌ No input configuration files
- ❌ No output configuration files
- ❌ No schemas users must fill in

Integration typically requires adding a single call:

```go
DecisionTrace.Record(input, output, ruleVersion)
```

---

## About the Examples Directory

The `examples/` directory exists for **demonstration purposes only**.

- It shows what a decision record looks like
- It helps reviewers and auditors understand the model
- It is **not** used in production

End users do **not** edit example input/output files.

---

## Testing and Verification Philosophy

This project focuses on **audit integrity**, not business correctness.

Testing verifies that:

- Decision records are immutable
- Tampering is detected
- Verification is deterministic and read-only
- Past decisions can be replayed

Testing does **not** validate:

- Business rules
- Domain logic
- Approval correctness

See `TESTING.md` for detailed verification steps.

---

## Trace File Format

The decision trace file uses **JSON Lines (JSONL)** format:

- One decision per line
- Append-only
- No pretty-printing
- No manual editing

This format ensures reliable parsing and audit verification.

---

## Intended Audience

- Backend and platform engineers
- System architects
- Security and compliance teams
- Auditors reviewing technical controls

---

## License

See `LICENSE` for details.
