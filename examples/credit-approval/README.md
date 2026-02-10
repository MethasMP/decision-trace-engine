# Credit Approval Example

This directory contains a **demonstration-only example** of how the Decision
Trace Engine can be used in a credit approval scenario.

⚠️ **Important** This example is **not** a configuration file and is **not**
intended for production use. End users do **not** edit or manage input/output
files manually in real systems.

---

## Purpose of This Example

This example exists to:

- Illustrate what a _decision_ looks like
- Show the relationship between input, output, and rule version
- Help architects, auditors, and reviewers understand the audit model

It does **not** represent:

- Business rules
- Credit policy logic
- AI or scoring models

---

## Example Scenario

A system evaluates a personal loan request and decides whether to approve or
reject it.

### Example Input

The data the system _actually saw_ at decision time.

### Example Output

The result produced by the system.

### Rule Version

Each decision explicitly records the rule or policy version used.

```
credit_policy_v1.2
```

---

## How This Maps to Real Systems

In a real system:

- Input comes from live requests, databases, or events
- Output comes from existing business logic or models
- Decision Trace Engine simply records a snapshot

No additional configuration files are required.

---

## Key Takeaway

> Decision Trace Engine does not decide. It records decisions so they can be
> proven later.
