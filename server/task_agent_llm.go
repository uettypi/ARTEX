package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/Autumn-27/artex/db"
)

var taskAgentKeys = map[string]bool{
	"mainagent": true,
	"planner":   true,
	"worker":    true,
	"goals":     true,
}

func (s *Server) validateTaskAgentLLMProfiles(ids map[string]int64) error {
	for key, id := range ids {
		if !taskAgentKeys[key] || id <= 0 {
			return fmt.Errorf("任务 Agent %q 的 LLM 配置无效", key)
		}
		if _, ok := s.loadProfileConfig(id); !ok {
			return fmt.Errorf("LLM 配置 #%d 不存在或未设置 API Key", id)
		}
	}
	return nil
}

// updateTaskAgentLLMProfiles replaces the task-local choices. An omitted role
// resumes its usual agent binding, task chain, and global fallback. Changes take
// effect on subsequent model calls; in-flight calls keep their provider.
func (s *Server) updateTaskAgentLLMProfiles(w http.ResponseWriter, r *http.Request) {
	t, ok := s.m.Task(r.PathValue("id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	var req struct {
		AgentLLMProfileIDs map[string]int64 `json:"agent_llm_profile_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json: "+err.Error())
		return
	}
	if err := s.validateTaskAgentLLMProfiles(req.AgentLLMProfileIDs); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profiles, err := s.m.ReplaceTaskAgentLLMProfiles(t.ID, req.AgentLLMProfileIDs)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var reopened int64
	var reopenError string
	if !isTerminalStatus(t.lifecycleSnapshot().Status) && s.taskRuntimeAvailable(t, "planner", "worker") {
		reopened, err = t.Store.ReopenIntentsByBlockedReason(db.IntentBlockedLLMQuota)
		if err != nil {
			reopenError = err.Error()
			log.Printf("[task-llm] task %s agent models saved, but quota-blocked intents could not reopen: %v", t.ID, err)
		}
	}
	t.Notify()
	go s.reconcileConcurrency()
	writeJSON(w, http.StatusOK, map[string]any{
		"agent_llm_profile_ids": profiles,
		"reopened_intents":      reopened,
		"reopen_error":          reopenError,
	})
}
