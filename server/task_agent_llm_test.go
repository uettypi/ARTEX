package server

import "testing"

func TestTaskAgentLLMProfileSnapshotRejectsStaleState(t *testing.T) {
	task := &Task{}
	input := map[string]int64{"planner": 11, "worker": 12}
	if !task.setAgentLLMProfiles(input, 2) {
		t.Fatal("new role model selection was rejected")
	}
	input["planner"] = 99
	state := task.llmStateSnapshot()
	if state.AgentProfileIDs["planner"] != 11 || state.AgentRevision != 2 {
		t.Fatalf("role model state changed through caller map: %+v", state)
	}
	state.AgentProfileIDs["worker"] = 99
	if task.setAgentLLMProfiles(map[string]int64{"planner": 7}, 1) {
		t.Fatal("stale role model selection was accepted")
	}
	state = task.llmStateSnapshot()
	if state.AgentProfileIDs["planner"] != 11 || state.AgentProfileIDs["worker"] != 12 {
		t.Fatalf("role model state changed through stale update or snapshot: %+v", state)
	}
}
