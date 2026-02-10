package core

import (
	"encoding/json"
	"os"
)

const TraceFile = "trace.log"

func AppendRecord(record DecisionRecord) error {
	f, err := os.OpenFile(TraceFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	bytes, _ := json.Marshal(record) // ห้าม Indent
	f.Write(bytes)
	f.Write([]byte("\n"))

	return err
}
