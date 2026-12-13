import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import test from "node:test";

registerHooks({
  resolve(specifier, context, nextResolve) {
    if (/^\.{1,2}\//.test(specifier) && !/\.[cm]?[jt]sx?$/.test(specifier)) {
      return nextResolve(`${specifier}.ts`, context);
    }
    return nextResolve(specifier, context);
  },
});

const { mockHandle } = await import("./handler.ts");
const { llmProfiles } = await import("./data.ts");
const request = (method, path, body) => mockHandle(method, path, body === undefined ? undefined : JSON.stringify(body));

test("task Agent models create, resolve, update and clear independently", async () => {
  const created = await request("POST", "/tasks", {
    description: "Agent 模型模拟测试",
    goal: "验证同一任务中各 Agent 独立选模",
    llm_profile_ids: [1, 2],
    agent_llm_profile_ids: { mainagent: 2, planner: 1, worker: 2, goals: 1 },
  });
  assert.deepEqual(created.agent_llm_profile_ids, { mainagent: 2, planner: 1, worker: 2, goals: 1 });

  let resolution = await request("GET", `/tasks/${created.id}/llm/resolution`);
  for (const [role, id] of Object.entries(created.agent_llm_profile_ids)) {
    assert.equal(resolution[role].source, "task_agent", `${role} should use its task override`);
    assert.equal(resolution[role].profile_id, id, `${role} should use profile #${id}`);
  }

  const changed = await request("PUT", `/tasks/${created.id}/agent-llm`, {
    agent_llm_profile_ids: { planner: 2, worker: 1 },
  });
  assert.deepEqual(changed.agent_llm_profile_ids, { planner: 2, worker: 1 });
  assert.equal(changed.reopened_intents, 0);
  resolution = await request("GET", `/tasks/${created.id}/llm/resolution`);
  assert.equal(resolution.planner.source, "task_agent");
  assert.equal(resolution.planner.profile_id, 2);
  assert.equal(resolution.worker.source, "task_agent");
  assert.equal(resolution.worker.profile_id, 1);
  assert.equal(resolution.mainagent.source, "task_chain");
  assert.equal(resolution.goals.source, "task_chain");

  const list = await request("GET", "/tasks");
  assert.deepEqual(list.tasks.find((task) => task.id === created.id).agent_llm_profile_ids, { planner: 2, worker: 1 });

  for (const invalid of [{ planner: 9999 }, { unknown: 1 }, { worker: 0 }]) {
    await assert.rejects(request("PUT", `/tasks/${created.id}/agent-llm`, { agent_llm_profile_ids: invalid }));
    const task = (await request("GET", "/tasks")).tasks.find((item) => item.id === created.id);
    assert.deepEqual(task.agent_llm_profile_ids, { planner: 2, worker: 1 });
  }

  const unavailable = llmProfiles.find((profile) => profile.id === "2");
  assert.ok(unavailable);
  const hint = unavailable.api_key_hint;
  unavailable.api_key_hint = "";
  try {
    await assert.rejects(request("PUT", `/tasks/${created.id}/agent-llm`, { agent_llm_profile_ids: { planner: 2 } }));
  } finally {
    unavailable.api_key_hint = hint;
  }
  const afterUnavailable = (await request("GET", "/tasks")).tasks.find((item) => item.id === created.id);
  assert.deepEqual(afterUnavailable.agent_llm_profile_ids, { planner: 2, worker: 1 });

  await request("PUT", `/tasks/${created.id}/agent-llm`, { agent_llm_profile_ids: {} });
  resolution = await request("GET", `/tasks/${created.id}/llm/resolution`);
  for (const role of ["mainagent", "planner", "worker", "goals"]) {
    assert.equal(resolution[role].source, "task_chain", `${role} should return to task chain`);
    assert.equal(resolution[role].profile_id, 1);
  }
});
