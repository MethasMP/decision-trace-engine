# Java SDK Integration Guide

This directory provides a **minimal Java integration example** for the Decision Trace Engine.

The goal is not to introduce a new runtime dependency,  
but to demonstrate how Java-based systems (e.g. banks, enterprise backends)  
can adopt the **decision trace standard** defined by this project.

---

## Important Design Principle

> **This project does NOT require running Go inside your Java system.**

The core value of Decision Trace Engine is:
- the decision trace model
- the schema
- the auditability guarantees

Java systems are free to:
- use the provided example
- adapt the schema internally
- integrate via CLI or sidecar
- reimplement the standard if required

---

## What This Java SDK Is

- A **thin helper** for Java developers
- A **reference implementation**, not a full library
- A demonstration of how decisions should be recorded

It is intentionally:
- small
- dependency-free
- easy to inspect

---

## Typical Integration Patterns

### Option 1: Generate Decision Records in Java

Java applications can record decisions by:
- serializing decision data to JSON
- following `spec/decision.schema.json`
- appending to a trace store or forwarding to the CLI

Example (conceptual):

```java
DecisionTrace.record(
    "credit_approval",
    inputObject,
    outputObject,
    "rule-v1.2"
);
