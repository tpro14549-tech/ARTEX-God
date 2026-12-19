"use client";

import * as React from "react";

import { Badge } from "@/components/ui/badge";
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Textarea } from "@/components/ui/textarea";
import type { ParsedCompanyScopeText } from "@/lib/company-scope";
import { useTranslation } from "@/lib/locale-provider";
import type { CompanyScopeKind } from "@/lib/types";

const SCOPE_KIND_KEYS: { kind: CompanyScopeKind; key: string }[] = [
  { kind: "domain", key: "scope_text_editor.kind_domain" },
  { kind: "ip", key: "scope_text_editor.kind_ip" },
  { kind: "cidr", key: "scope_text_editor.kind_cidr" },
  { kind: "icp", key: "scope_text_editor.kind_icp" },
  { kind: "keyword", key: "scope_text_editor.kind_keyword" },
];

export function ScopeTextEditor({
  id,
  value,
  onValueChange,
  parsed,
  label,
  description,
}: {
  id: string;
  value: string;
  onValueChange: (value: string) => void;
  parsed: ParsedCompanyScopeText;
  label?: string;
  description?: string;
}) {
  const { t } = useTranslation();
  const resolvedLabel = label ?? t("scope_text_editor.default_label");
  const resolvedDescription = description ?? t("scope_text_editor.default_description");
  const counts = React.useMemo(() => {
    const result = new Map<CompanyScopeKind, number>();
    for (const rule of parsed.rules) result.set(rule.kind, (result.get(rule.kind) ?? 0) + 1);
    return result;
  }, [parsed.rules]);

  return (
    <Field data-invalid={parsed.errors.length > 0}>
      <FieldLabel htmlFor={id}>{resolvedLabel}</FieldLabel>
      <FieldDescription>{resolvedDescription}</FieldDescription>
      <Textarea
        id={id}
        rows={8}
        value={value}
        aria-invalid={parsed.errors.length > 0}
        placeholder={t("scope_text_editor.placeholder")}
        className="min-h-36 resize-y font-mono text-sm"
        onChange={(event) => onValueChange(event.target.value)}
      />
      {parsed.rules.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5 text-muted-foreground text-xs">
          <span>{t("scope_text_editor.recognized_count", { count: parsed.rules.length })}</span>
          {SCOPE_KIND_KEYS.map(({ kind, key }) => {
            const count = counts.get(kind) ?? 0;
            return count > 0 ? (
              <Badge key={kind} variant="secondary" className="font-mono tabular-nums">
                {t(key)} {count}
              </Badge>
            ) : null;
          })}
        </div>
      )}
      {parsed.errors.length > 0 && (
        <FieldError>
          {parsed.errors.slice(0, 5).map((item) => (
            <span key={`${item.line}-${item.error}`} className="block">
              {t("scope_text_editor.line_error", { line: item.line, error: item.error })}
            </span>
          ))}
          {parsed.errors.length > 5 && (
            <span className="block">{t("scope_text_editor.more_errors", { count: parsed.errors.length - 5 })}</span>
          )}
        </FieldError>
      )}
    </Field>
  );
}
