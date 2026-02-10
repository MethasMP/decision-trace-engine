package main

import (
	"bufio"
	"bytes"
	"decision-trace-engine/core"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: decision [record|verify|replay]")
		return
	}

	switch os.Args[1] {
	case "record":
		recordDecision()

	case "verify":
		verifyChain()

	case "replay":
		if len(os.Args) < 3 {
			fmt.Println("usage: decision replay <decision_id>")
			return
		}
		replayDecision(os.Args[2])
	}
}

//
// RECORD
//

func recordDecision() {
	// dummy input / output (example only)
	input := map[string]int{
		"income": 50000,
		"debt":   10000,
	}
	output := map[string]string{
		"result": "APPROVED",
	}

	// get previous hash
	prevHash := ""
	last, _ := getLastRecord()
	if last != nil {
		prevHash = last.CurrentHash
	}

	now := time.Now()
	record := core.DecisionRecord{
		DecisionID:   fmt.Sprintf("%d", now.UnixNano()),
		Timestamp:    now.Format(time.RFC3339),
		DecisionType: "credit_approval",
		Input:        input,
		Output:       output,
		RuleVersion:  "v1",
		PreviousHash: prevHash,
	}

	// IMPORTANT:
	// hash must be calculated ONLY from values already in the record
	payload := getPayload(record)
	record.CurrentHash = core.CalculateHash(record.PreviousHash + payload)

	if err := core.AppendRecord(record); err != nil {
		fmt.Println("failed to append record:", err)
		return
	}

	fmt.Println("decision recorded:", record.DecisionID)
}

//
// VERIFY
//

func verifyChain() {
	file, err := os.Open(core.TraceFile)
	if err != nil {
		fmt.Println("cannot open trace file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// รองรับ record ยาวขึ้นในอนาคต (safety)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	prevHash := ""

	for scanner.Scan() {
		line := scanner.Bytes()

		// ✅ ข้ามบรรทัดว่าง / whitespace
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}

		var r core.DecisionRecord
		if err := json.Unmarshal(line, &r); err != nil {
			fmt.Println("❌ invalid record format (cannot parse JSON)")
			return
		}

		// 1️⃣ ตรวจ previous hash linkage
		if r.PreviousHash != prevHash {
			fmt.Println("❌ chain broken (previous hash mismatch) at", r.DecisionID)
			return
		}

		// 2️⃣ ตรวจ hash integrity
		payload := getPayload(r)
		expected := core.CalculateHash(prevHash + payload)

		if expected != r.CurrentHash {
			fmt.Println("❌ chain broken (hash mismatch) at", r.DecisionID)
			return
		}

		prevHash = r.CurrentHash
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("❌ error reading trace file:", err)
		return
	}

	fmt.Println("✅ trace verified")
}

//
// REPLAY
//

func replayDecision(id string) {
	file, err := os.Open(core.TraceFile)
	if err != nil {
		fmt.Println("cannot open trace file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var r core.DecisionRecord
		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			continue
		}

		if r.DecisionID == id {
			bytes, _ := json.MarshalIndent(r, "", "  ")
			fmt.Println(string(bytes))
			return
		}
	}

	fmt.Println("decision not found")
}

//
// HELPERS
//

func getLastRecord() (*core.DecisionRecord, error) {
	file, err := os.Open(core.TraceFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var last *core.DecisionRecord
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var r core.DecisionRecord
		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			continue
		}
		tmp := r
		last = &tmp
	}
	return last, nil
}

// getPayload creates a deterministic payload for hashing.
// IMPORTANT: only fields that are persisted in the record may be used.
func getPayload(r core.DecisionRecord) string {
	inputBytes, _ := json.Marshal(r.Input)
	outputBytes, _ := json.Marshal(r.Output)

	return string(inputBytes) +
		string(outputBytes) +
		r.Timestamp +
		r.DecisionType +
		r.RuleVersion
}
