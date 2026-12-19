import { getCurrentLocale, translate } from "@/lib/locale-provider";
import type { NewAssetType } from "@/lib/types";

const ASSET_TYPE_KEYS: Record<NewAssetType, string> = {
  app: "task_assets.type_app",
  endpoint: "task_assets.type_endpoint",
  ip: "task_assets.type_ip",
  root_domain: "task_assets.type_root_domain",
  service: "task_assets.type_service",
  subdomain: "task_assets.type_subdomain",
};

const TASK_ASSET_SOURCE_KEYS: Record<string, string> = {
  agent: "task_assets.source_agent",
  anchor: "task_assets.source_anchor",
  api: "task_assets.source_api",
  company: "task_assets.source_company",
  legacy: "task_assets.source_legacy",
  manual: "task_assets.source_manual",
  system: "task_assets.source_system",
  task: "task_assets.source_task",
};

export function taskAssetTypeLabel(type: NewAssetType): string {
  const key = ASSET_TYPE_KEYS[type];
  return key ? translate(getCurrentLocale(), key) : type;
}

export function taskAssetSourceLabel(source: string): string {
  const key = TASK_ASSET_SOURCE_KEYS[source];
  return key ? translate(getCurrentLocale(), key) : source;
}
