"use client";

import { Card, CardContent } from "@/components/ui/card";
import { getCurrentLocale, translate, type TranslateFn } from "@/lib/locale-provider";

export function StatTile({ label, value, hint, tone }: { label: string; value: string; hint?: string; tone?: string }) {
  return (
    <Card size="sm" className="gap-1">
      <CardContent>
        <p className="text-muted-foreground text-xs">{label}</p>
        <p className={`text-lg font-semibold ${tone === "red" ? "text-rose-600" : ""}`}>{value}</p>
        {hint && <p className={`text-xs ${tone === "red" ? "text-rose-600" : "text-muted-foreground"}`}>{hint}</p>}
      </CardContent>
    </Card>
  );
}

// formatBacklog 把积压毫秒数渲染成人看得懂的量级。
export function formatBacklog(ms: number, tFn?: TranslateFn): string {
  if (!ms) return "—";
  const fmt = tFn ?? ((key, vars) => translate(getCurrentLocale(), key, vars));
  if (ms < 60_000) return fmt("notify_stat.backlog_seconds", { count: Math.round(ms / 1000) });
  if (ms < 3_600_000) return fmt("notify_stat.backlog_minutes", { count: Math.round(ms / 60_000) });
  return fmt("notify_stat.backlog_hours", { count: (ms / 3_600_000).toFixed(1) });
}
