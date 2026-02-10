package core

type DecisionRecord struct {
	DecisionID   string      `json:"decision_id"`
	Timestamp    string      `json:"timestamp"`
	DecisionType string      `json:"decision_type"`
	Input        interface{} `json:"input"`
	Output       interface{} `json:"output"`
	RuleVersion  string      `json:"rule_version"`
	PreviousHash string      `json:"previous_hash"`
	CurrentHash  string      `json:"current_hash"`
}
