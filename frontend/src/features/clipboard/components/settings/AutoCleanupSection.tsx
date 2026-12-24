import { useEffect, useState } from "react";
import { Clock, Eraser, Image, List } from "lucide-react";
import { CleanupService } from "../../../../../bindings/cbgo/app";
import type { AutoCleanupSettings } from "../../../../../bindings/cbgo/app/models";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { errorMessage } from "../../utils";
import { SettingRow, SettingSection, settingControlClass } from "./SettingLayout";

type Draft = {
  maxRecords: string;
  maxDays: string;
  maxImageMB: string;
};

const EMPTY_SETTINGS: AutoCleanupSettings = { maxRecords: 0, maxDays: 0, maxImageMB: 0 };

function toDraft(settings: AutoCleanupSettings): Draft {
  return {
    maxRecords: settings.maxRecords > 0 ? String(settings.maxRecords) : "",
    maxDays: settings.maxDays > 0 ? String(settings.maxDays) : "",
    maxImageMB: settings.maxImageMB > 0 ? String(settings.maxImageMB) : "",
  };
}

function parseLimit(value: string): number | null {
  const trimmed = value.trim();
  if (!trimmed) return 0;
  if (!/^\d+$/.test(trimmed)) return null;
  const parsed = Number(trimmed);
  if (!Number.isSafeInteger(parsed)) return null;
  return parsed;
}

type LimitInputProps = {
  ariaLabel: string;
  value: string;
  unit: string;
  disabled?: boolean;
  onChange: (value: string) => void;
};

function LimitInput({ ariaLabel, value, unit, disabled, onChange }: LimitInputProps) {
  return (
    <div className="flex shrink-0 items-center gap-2">
      <input
        type="number"
        min={0}
        step={1}
        inputMode="numeric"
        aria-label={ariaLabel}
        placeholder="不限制"
        className={cn(settingControlClass, "w-24 border-border text-right")}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        disabled={disabled}
      />
      <span className="w-7 text-xs text-muted-foreground">{unit}</span>
    </div>
  );
}

export function AutoCleanupSection() {
  const [saved, setSaved] = useState<AutoCleanupSettings | null>(null);
  const [draft, setDraft] = useState<Draft>(toDraft(EMPTY_SETTINGS));
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    void CleanupService.GetAutoCleanupSettings().then((settings) => {
      if (!active) return;
      const loaded = settings ?? EMPTY_SETTINGS;
      setSaved(loaded);
      setDraft(toDraft(loaded));
    }).catch((loadError) => {
      if (active) setError(`读取自动清理设置失败：${errorMessage(loadError)}`);
    });
    return () => { active = false; };
  }, []);

  const savedDraft = saved ? toDraft(saved) : null;
  const dirty = savedDraft !== null && (
    draft.maxRecords !== savedDraft.maxRecords
    || draft.maxDays !== savedDraft.maxDays
    || draft.maxImageMB !== savedDraft.maxImageMB
  );

  const saveSettings = async () => {
    const maxRecords = parseLimit(draft.maxRecords);
    const maxDays = parseLimit(draft.maxDays);
    const maxImageMB = parseLimit(draft.maxImageMB);
    if (maxRecords === null || maxDays === null || maxImageMB === null) {
      setNotice("");
      setError("请输入非负整数，留空或 0 表示不限制。");
      return;
    }
    setBusy(true);
    setError("");
    setNotice("");
    try {
      const next: AutoCleanupSettings = { maxRecords, maxDays, maxImageMB };
      const removed = await CleanupService.SetAutoCleanupSettings(next);
      setSaved(next);
      setDraft(toDraft(next));
      setNotice(removed > 0 ? `自动清理已保存，已清理 ${removed} 条未收藏记录。` : "自动清理设置已保存。");
    } catch (saveError) {
      setError(`保存自动清理设置失败：${errorMessage(saveError)}`);
    } finally {
      setBusy(false);
    }
  };

  const hint = error
    ? <span className="text-destructive">{error}</span>
    : notice || "设为 0 或留空表示不限制；收藏项不会被自动清理，保存后立即生效。";

  const disabled = saved === null || busy;

  return (
    <SettingSection title="自动清理" subtitle="按条数、保留天数或图片占用空间自动清理旧记录" icon={Eraser} hint={hint}>
      <SettingRow label="按条数保留" description="超过上限时删除最早的未收藏记录" icon={List}>
        <LimitInput
          ariaLabel="保留条数上限"
          value={draft.maxRecords}
          unit="条"
          disabled={disabled}
          onChange={(value) => setDraft((current) => ({ ...current, maxRecords: value }))}
        />
      </SettingRow>
      <SettingRow label="按天数保留" description="删除超过指定天数的未收藏记录" icon={Clock}>
        <LimitInput
          ariaLabel="保留天数上限"
          value={draft.maxDays}
          unit="天"
          disabled={disabled}
          onChange={(value) => setDraft((current) => ({ ...current, maxDays: value }))}
        />
      </SettingRow>
      <SettingRow label="图片占用空间上限" description="超过上限时删除最早的未收藏图片记录" icon={Image}>
        <LimitInput
          ariaLabel="图片占用空间上限"
          value={draft.maxImageMB}
          unit="MB"
          disabled={disabled}
          onChange={(value) => setDraft((current) => ({ ...current, maxImageMB: value }))}
        />
      </SettingRow>
      <div className="flex justify-end px-4 py-3">
        <Button
          variant="outline"
          size="sm"
          className="min-w-28"
          onClick={() => { void saveSettings(); }}
          disabled={disabled || !dirty}
        >
          {busy ? "保存中…" : "保存并应用"}
        </Button>
      </div>
    </SettingSection>
  );
}
