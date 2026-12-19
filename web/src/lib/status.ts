// Centralised status → color/label semantics, reused across the whole app.
// Spec §8.3: 意图 / 覆盖 / 任务 / 严重度 each have a consistent color set.

import { getCurrentLocale, translate } from "@/lib/locale-provider";

export type Tone = "neutral" | "blue" | "green" | "amber" | "red" | "rose" | "violet" | "slate";

export const toneClasses: Record<Tone, string> = {
  neutral: "bg-muted text-muted-foreground border-transparent",
  blue: "bg-blue-500/15 text-blue-600 dark:text-blue-400 border-blue-500/20",
  green: "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/20",
  amber: "bg-amber-500/15 text-amber-600 dark:text-amber-400 border-amber-500/20",
  red: "bg-red-500/15 text-red-600 dark:text-red-400 border-red-500/20",
  // rose 用作「严重」——实心高强调,视觉上明显高于「高危」的软红描边。
  rose: "bg-rose-600 text-white border-rose-600 dark:bg-rose-600 dark:text-white",
  violet: "bg-violet-500/15 text-violet-600 dark:text-violet-400 border-violet-500/20",
  slate: "bg-slate-500/15 text-slate-600 dark:text-slate-400 border-slate-500/20",
};

export const toneDot: Record<Tone, string> = {
  neutral: "bg-muted-foreground",
  blue: "bg-blue-500",
  green: "bg-emerald-500",
  amber: "bg-amber-500",
  red: "bg-red-500",
  rose: "bg-white",
  violet: "bg-violet-500",
  slate: "bg-slate-500",
};

interface StatusMeta {
  label: string;
  tone: Tone;
}

interface StatusEntry {
  key: string;
  tone: Tone;
}

const intent: Record<string, StatusEntry> = {
  open: { key: "status.intent_open", tone: "slate" },
  running: { key: "status.intent_running", tone: "blue" },
  paused: { key: "status.intent_paused", tone: "amber" },
  done: { key: "status.intent_done", tone: "green" },
  // blocked = 模型/API/网络故障重试用尽，这条意图基本没真正探成（非目标拦截）。
  blocked: { key: "status.intent_blocked", tone: "red" },
  // exhausted = 达到步数/时间预算被中途掐断、只写回部分结果（非方向已探尽）。
  exhausted: { key: "status.intent_exhausted", tone: "violet" },
  // stopped = 历史软删除状态（保留,历史数据）。
  stopped: { key: "status.intent_stopped", tone: "slate" },
  // deleted = 用户假删除了该意图（保留节点与血缘，删除原因见 delete_reason 字段）。
  deleted: { key: "status.intent_deleted", tone: "slate" },
};

const task: Record<string, StatusEntry> = {
  created: { key: "status.task_created", tone: "slate" },
  queued: { key: "status.task_queued", tone: "amber" },
  running: { key: "status.task_running", tone: "blue" },
  paused: { key: "status.task_paused", tone: "amber" },
  done: { key: "status.task_done", tone: "green" },
  failed: { key: "status.task_failed", tone: "red" },
  timeout: { key: "status.task_timeout", tone: "amber" },
};

const severity: Record<string, StatusEntry> = {
  critical: { key: "status.severity_critical", tone: "rose" },
  high: { key: "status.severity_high", tone: "red" },
  medium: { key: "status.severity_medium", tone: "amber" },
  low: { key: "status.severity_low", tone: "slate" },
};

const finding: Record<string, StatusEntry> = {
  pending: { key: "status.finding_pending", tone: "amber" },
  in_progress: { key: "status.finding_in_progress", tone: "blue" },
  confirmed: { key: "status.finding_confirmed", tone: "red" },
  resolved: { key: "status.finding_resolved", tone: "green" },
  fixed: { key: "status.finding_fixed", tone: "green" },
  false_positive: { key: "status.finding_false_positive", tone: "slate" },
  ignored: { key: "status.finding_ignored", tone: "neutral" },
  duplicate: { key: "status.finding_duplicate", tone: "neutral" },
  risk_accepted: { key: "status.finding_risk_accepted", tone: "violet" },
};

const engine: Record<string, StatusEntry> = {
  exploring: { key: "status.engine_exploring", tone: "blue" },
  paused: { key: "status.engine_paused", tone: "amber" },
  stalled: { key: "status.engine_stalled", tone: "red" },
  idle: { key: "status.engine_idle", tone: "neutral" },
};

const goal: Record<string, StatusEntry> = {
  open: { key: "status.goal_open", tone: "blue" },
  met: { key: "status.goal_met", tone: "green" },
  abandoned: { key: "status.goal_abandoned", tone: "slate" },
};

const audit: Record<string, StatusEntry> = {
  allow: { key: "status.audit_allow", tone: "green" },
  block: { key: "status.audit_block", tone: "red" },
};

const node: Record<string, StatusEntry> = {
  observed: { key: "status.node_observed", tone: "slate" },
  confirmed: { key: "status.node_confirmed", tone: "green" },
  tombstoned: { key: "status.node_tombstoned", tone: "neutral" },
};

// 推送投递状态。sending 用 blue 而不是 amber：它不是「有问题」，
// 而是「已被领取、正在发」，与 pending 的等待语义要能区分开。
const delivery: Record<string, StatusEntry> = {
  pending: { key: "status.delivery_pending", tone: "amber" },
  sending: { key: "status.delivery_sending", tone: "blue" },
  sent: { key: "status.delivery_sent", tone: "green" },
  failed: { key: "status.delivery_failed", tone: "red" },
  skipped: { key: "status.delivery_skipped", tone: "neutral" },
};

const maps = {
  intent,
  task,
  severity,
  finding,
  engine,
  goal,
  audit,
  node,
  delivery,
} as const;

export type StatusDomain = keyof typeof maps;

export function statusMeta(domain: StatusDomain, key: string): StatusMeta {
  const entry = maps[domain][key];
  if (!entry) return { label: key, tone: "neutral" };
  return { label: translate(getCurrentLocale(), entry.key), tone: entry.tone };
}
