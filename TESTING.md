# Testing Strategy

This document explains what is tested and how verification is performed.

---

## What Is Tested

- Decision immutability
- Tamper detection
- Deterministic replay
- Read-only verification

Not tested:
- Business correctness
- Domain logic

---

## Manual Verification Steps

1. Record a decision
   ```
   go run cmd/decision/main.go record
   ```

2. Verify integrity
   ```
   go run cmd/decision/main.go verify
   ```

3. Replay a decision
   ```
   go run cmd/decision/main.go replay <decision_id>
   ```

4. Tamper test
   - Modify trace.log
   - Run verify again

---

## Expected Behaviors

- Verification produces identical results on repeated runs
- Tampering is always detected
- Malformed records cause immediate failure

---

## Testing Philosophy

Clear failure is a success condition for audit-grade systems.
