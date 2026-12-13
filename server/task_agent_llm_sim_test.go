package server

import (
	"context"
	"testing"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/norma/llm"
)

// Simulate one task with four different role profiles entirely in memory. The
// same selection path is used by current() and activeCfg() after their DB read.
func TestTaskRoleModelSelectionSimulation(t *testing.T) {
	const chainID int64 = 50
	profiles := map[string]int64{
		"mainagent": 11,
		"planner":   12,
		"worker":    13,
		"goals":     14,
	}
	providers := make(map[int64]*scriptedLLMProvider)
	cache := make(map[int64]*provEntry)
	for role, id := range profiles {
		provider := &scriptedLLMProvider{}
		providers[id] = provider
		cache[id] = &provEntry{prov: provider, cfg: agent.Config{Model: role + "-model"}}
	}
	chainProvider := &scriptedLLMProvider{}
	providers[chainID] = chainProvider
	cache[chainID] = &provEntry{prov: chainProvider, cfg: agent.Config{Model: "chain-model"}}
	globalProvider := &scriptedLLMProvider{}
	s := &Server{
		m:             &Manager{},
		provByProfile: cache,
		llmOn:         true,
		llmProv:       globalProvider,
		llmCfg:        agent.Config{Model: "global-model"},
	}
	chainCursor := chainID
	pt := &db.Task{
		LLMProfileIDs:      []int64{chainID},
		ActiveLLMProfileID: &chainCursor,
		AgentLLMProfileIDs: profiles,
	}
	task := &Task{ID: "7"}
	selectRole := func(role, wantModel string, wantProvider llm.Provider, wantChainID int64) {
		t.Helper()
		runtime := &taskLLMRuntime{s: s, taskID: task.ID, agentKey: role}
		selection, cfg, err := runtime.selectForTask(pt, task)
		if err != nil {
			t.Fatalf("%s selection failed: %v", role, err)
		}
		if cfg.Model != wantModel || selection.provider != wantProvider || selection.profileID != wantChainID {
			t.Fatalf("%s selected model=%q provider=%p chain=%d; want model=%q provider=%p chain=%d",
				role, cfg.Model, selection.provider, selection.profileID, wantModel, wantProvider, wantChainID)
		}
		activeCfg, ok := runtime.activeCfgForTask(pt)
		if !ok || activeCfg.Model != wantModel {
			t.Fatalf("%s active config=%q available=%v; want %q", role, activeCfg.Model, ok, wantModel)
		}
		if _, _, _, err := selection.provider.Complete(context.Background(), llm.CompletionRequest{}); err != nil {
			t.Fatalf("%s simulated model call failed: %v", role, err)
		}
	}
	for role, id := range profiles {
		selectRole(role, role+"-model", providers[id], 0)
		if providers[id].calls != 1 {
			t.Fatalf("%s provider was called %d times; want 1", role, providers[id].calls)
		}
	}
	delete(pt.AgentLLMProfileIDs, "planner")
	selectRole("planner", "chain-model", chainProvider, chainID)
	pt.LLMProfileIDs = nil
	pt.ActiveLLMProfileID = nil
	selectRole("planner", "global-model", globalProvider, 0)

	// A broken explicit worker selection must fail rather than borrow the valid
	// global profile or another role's model.
	pt.AgentLLMProfileIDs["worker"] = 0
	worker := &taskLLMRuntime{s: s, taskID: task.ID, agentKey: "worker"}
	if _, _, err := worker.selectForTask(pt, task); err == nil {
		t.Fatal("invalid explicit worker profile unexpectedly fell back")
	}
	if cfg, ok := worker.activeCfgForTask(pt); ok {
		t.Fatalf("invalid worker profile returned active config %q", cfg.Model)
	}
	selectRole("mainagent", "mainagent-model", providers[profiles["mainagent"]], 0)
}
