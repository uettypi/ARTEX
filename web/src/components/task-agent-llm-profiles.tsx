"use client";

import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { LLMProfile, TaskAgentKey, TaskAgentLLMProfileIDs } from "@/lib/types";

const ROLES: { key: TaskAgentKey; label: string }[] = [
  { key: "mainagent", label: "主 Agent" },
  { key: "planner", label: "规划 Planner" },
  { key: "worker", label: "Workers" },
  { key: "goals", label: "目标拆解器" },
];

interface TaskAgentLLMProfilesProps {
  profiles: LLMProfile[];
  value: TaskAgentLLMProfileIDs;
  onValueChange: (value: TaskAgentLLMProfileIDs) => void;
  disabled?: boolean;
  idPrefix: string;
}

export function TaskAgentLLMProfiles({
  profiles,
  value,
  onValueChange,
  disabled = false,
  idPrefix,
}: TaskAgentLLMProfilesProps) {
  const setRole = (key: TaskAgentKey, selected: string) => {
    const next = { ...value };
    if (selected === "__follow__") delete next[key];
    else next[key] = Number(selected);
    onValueChange(next);
  };

  return (
    <div className="grid gap-3">
      {ROLES.map(({ key, label }) => {
        const selected = value[key];
        const selectedMissing = selected !== undefined && !profiles.some((profile) => profile.id === String(selected));
        return (
          <div key={key} className="grid gap-1.5 sm:grid-cols-[9rem_minmax(0,1fr)] sm:items-center sm:gap-3">
            <Label htmlFor={`${idPrefix}-${key}`} className="text-xs">
              {label}
            </Label>
            <Select
              value={selected === undefined ? "__follow__" : String(selected)}
              onValueChange={(v) => setRole(key, v)}
              disabled={disabled}
            >
              <SelectTrigger id={`${idPrefix}-${key}`} className="w-full min-w-0">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__follow__">跟随 Agent / 任务配置链 / 全局配置</SelectItem>
                {selectedMissing && (
                  <SelectItem value={String(selected)} disabled>
                    配置 #{selected}（已不可用）
                  </SelectItem>
                )}
                {profiles.map((profile) => (
                  <SelectItem key={profile.id} value={String(profile.id)}>
                    {profile.name}（{profile.model}）
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        );
      })}
    </div>
  );
}
