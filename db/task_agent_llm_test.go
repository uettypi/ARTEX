package db

import (
	"fmt"
	"testing"
	"time"
)

func TestTaskAgentLLMProfilesPersistAndReplace(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		t.Skipf("postgres unavailable (%v)", err)
	}
	defer d.Close()
	suffix := time.Now().UnixNano()
	first, err := d.SaveProfile(&LLMProfile{Name: fmt.Sprintf("task-agent-first-%d", suffix), Format: "openai", Model: "first", APIKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := d.SaveProfile(&LLMProfile{Name: fmt.Sprintf("task-agent-second-%d", suffix), Format: "openai", Model: "second", APIKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = d.DeleteProfile(first)
		_ = d.DeleteProfile(second)
	})
	task, err := d.CreateTaskWithOptions("agent model choices", "goal", TaskCreateOptions{
		AgentLLMProfileIDs: map[string]int64{"mainagent": first, "planner": second},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.DeleteTask(task.ID) })
	if task.AgentLLMProfileIDs["mainagent"] != first || task.AgentLLMProfileIDs["planner"] != second {
		t.Fatalf("created task has wrong agent models: %v", task.AgentLLMProfileIDs)
	}
	loaded, err := d.GetTask(task.ID)
	if err != nil || loaded == nil {
		t.Fatalf("get task: %v", err)
	}
	if loaded.AgentLLMProfileIDs["mainagent"] != first || loaded.AgentLLMProfileIDs["planner"] != second {
		t.Fatalf("get task lost agent models: %v", loaded.AgentLLMProfileIDs)
	}
	list, err := d.ListTasks()
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range list {
		if entry.ID == task.ID && entry.AgentLLMProfileIDs["planner"] != second {
			t.Fatalf("task list lost agent models: %v", entry.AgentLLMProfileIDs)
		}
	}
	if err := d.ReplaceTaskAgentLLMProfiles(task.ID, map[string]int64{"worker": first}); err != nil {
		t.Fatal(err)
	}
	loaded, err = d.GetTask(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.AgentLLMProfileIDs) != 1 || loaded.AgentLLMProfileIDs["worker"] != first {
		t.Fatalf("replace did not clear omitted roles: %v", loaded.AgentLLMProfileIDs)
	}
	if err := d.ReplaceTaskAgentLLMProfiles(task.ID, map[string]int64{"unknown": second}); err == nil {
		t.Fatal("unknown task role accepted")
	}
	loaded, err = d.GetTask(task.ID)
	if err != nil || loaded.AgentLLMProfileIDs["worker"] != first {
		t.Fatalf("invalid replacement changed state: %+v, %v", loaded, err)
	}
	if err := d.DeleteProfile(first); err != nil {
		t.Fatal(err)
	}
	loaded, err = d.GetTask(task.ID)
	if err != nil || len(loaded.AgentLLMProfileIDs) != 0 {
		t.Fatalf("profile deletion did not clear override: %+v, %v", loaded, err)
	}
}
