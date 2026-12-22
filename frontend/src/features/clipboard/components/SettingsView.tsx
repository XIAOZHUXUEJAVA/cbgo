import { useCallback, useEffect, useState } from "react";
import { RotateCcw, Trash2 } from "lucide-react";
import { ShortcutService } from "../../../../bindings/clipboard-manager/app";
import type { ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

type SettingsViewProps = { onClearHistory: () => void };

const DEFAULT_SHORTCUT = "Ctrl+Shift+M";

const keyNames: Record<string, string> = {
  " ": "Space",
  Escape: "Escape",
  Enter: "Enter",
  Backspace: "Backspace",
  Tab: "Tab",
  Delete: "Delete",
  Home: "Home",
  End: "End",
  PageUp: "PageUp",
  PageDown: "PageDown",
  ArrowLeft: "Left",
  ArrowRight: "Right",
  ArrowUp: "Up",
  ArrowDown: "Down",
  "+": "Plus",
};

const modifierKeys = new Set(["Control", "Alt", "Shift", "Meta"]);

function keyLabel(event: KeyboardEvent): string | null {
  if (modifierKeys.has(event.key)) return null;
  if (event.key === "Dead" || event.key === "Unidentified") return null;
  if (keyNames[event.key]) return keyNames[event.key];
  if (/^F(?:[1-9]|1[0-2])$/i.test(event.key)) return event.key.toUpperCase();
  if (event.key.length === 1) return event.key.toUpperCase();
  return null;
}

function shortcutFromEvent(event: KeyboardEvent): string | null {
  const key = keyLabel(event);
  if (!key) return null;

  const modifiers: string[] = [];
  if (event.ctrlKey) modifiers.push("Ctrl");
  if (event.altKey) modifiers.push("Alt");
  if (event.shiftKey) modifiers.push("Shift");
  if (event.metaKey) modifiers.push("Super");
  if (modifiers.length === 0) return null;
  return [...modifiers, key].join("+");
}

function displayShortcut(shortcut: string): string {
  return shortcut.split("+").map((part) => part === "Super" ? "Meta" : part).join(" + ");
}

function errorMessage(error: unknown): string {
  const message = error instanceof Error ? error.message : String(error);
  return message.replace(/^Error:\s*/i, "");
}

export function SettingsView({ onClearHistory }: SettingsViewProps) {
  const [shortcut, setShortcut] = useState(DEFAULT_SHORTCUT);
  const [recording, setRecording] = useState(false);
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    void Promise.all([ShortcutService.GetShortcut(), ShortcutService.GetShortcutError()]).then(([saved, startupError]) => {
      if (!active) return;
      setShortcut(saved || DEFAULT_SHORTCUT);
      if (startupError) setError(startupError);
    }).catch((loadError) => {
      if (active) setError(`读取快捷键配置失败：${errorMessage(loadError)}`);
    });
    return () => { active = false; };
  }, []);

  const saveShortcut = useCallback(async (nextShortcut: string) => {
    setBusy(true);
    setError("");
    setNotice("");
    try {
      await ShortcutService.SetShortcut(nextShortcut);
      setShortcut(nextShortcut);
      setRecording(false);
      setNotice("快捷键已保存并立即生效。");
    } catch (saveError) {
      setRecording(false);
      setError(`快捷键保存失败：${errorMessage(saveError)}`);
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => {
    if (!recording) return;

    const onKeyDown = (event: KeyboardEvent) => {
      if (busy) return;

      if (event.key === "Escape") {
        event.preventDefault();
        setRecording(false);
        setError("");
        return;
      }

      const nextShortcut = shortcutFromEvent(event);
      if (!nextShortcut) {
        if (!modifierKeys.has(event.key)) {
          setError("请使用 Ctrl、Alt、Shift 或 Meta 加一个按键。");
        }
        return;
      }

      event.preventDefault();
      event.stopPropagation();
      void saveShortcut(nextShortcut);
    };

    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [recording, busy, saveShortcut]);

  const beginRecording = () => {
    setRecording(true);
    setError("");
    setNotice("");
  };

  const cancelRecording = () => {
    setRecording(false);
    setError("");
  };

  const resetShortcut = async () => {
    setBusy(true);
    setError("");
    setNotice("");
    try {
      await ShortcutService.ResetShortcut();
      setShortcut(DEFAULT_SHORTCUT);
      setRecording(false);
      setNotice("已恢复默认快捷键。");
    } catch (resetError) {
      setError(`恢复默认快捷键失败：${errorMessage(resetError)}`);
    } finally {
      setBusy(false);
    }
  };

  const shortcutHint = error
    ? <span className="text-destructive">{error}</span>
    : notice || "按 Esc 取消录制；若组合键被其他应用占用，保存会失败并保留原快捷键。";

  return (
    <div className="max-w-2xl space-y-7">
      <h1 className="text-xl font-semibold tracking-tight">设置</h1>

      <SettingSection title="快捷键" hint={shortcutHint}>
        <SettingRow label="唤起快速剪切板" description="在任意应用中打开剪切板窗口，点击右侧可修改">
          <button
            type="button"
            className={cn(
              "h-8 min-w-48 shrink-0 rounded-lg border bg-card px-3 text-left text-sm font-medium transition-colors",
              recording ? "border-ring text-muted-foreground ring-2 ring-ring/25" : "border-border hover:bg-muted",
              busy && "cursor-wait opacity-60",
            )}
            disabled={busy}
            onClick={recording ? cancelRecording : beginRecording}
          >
            {busy ? "保存中…" : recording ? "请按下组合键…" : displayShortcut(shortcut)}
          </button>
        </SettingRow>
        <div className="flex justify-end px-4 py-3">
          <Button
            variant="outline"
            size="sm"
            onClick={() => { void resetShortcut(); }}
            disabled={busy || shortcut === DEFAULT_SHORTCUT}
          >
            <RotateCcw className="size-3.5" />恢复默认
          </Button>
        </div>
      </SettingSection>

      <SettingSection title="本地存储">
        <SettingRow label="历史数据库" description="SQLite · 本地 AppData">
          <span className="flex shrink-0 items-center gap-1.5 text-sm text-muted-foreground">
            <span className="size-1.5 rounded-full bg-emerald-500" />已启用
          </span>
        </SettingRow>
        <SettingRow label="图片格式" description="捕获后保存为 PNG">
          <span className="shrink-0 text-sm text-muted-foreground">PNG</span>
        </SettingRow>
      </SettingSection>

      <SettingSection title="危险操作">
        <SettingRow label="清空全部历史" description="删除本机保存的所有剪切板记录，此操作不可撤销">
          <Button
            variant="ghost"
            size="sm"
            className="text-destructive hover:bg-destructive/10 hover:text-destructive"
            onClick={onClearHistory}
          >
            <Trash2 className="size-3.5" />清空历史
          </Button>
        </SettingRow>
      </SettingSection>
    </div>
  );
}

function SettingSection({ title, hint, children }: { title: string; hint?: ReactNode; children: ReactNode }) {
  return (
    <section>
      <h2 className="mb-2 px-1 text-sm font-semibold">{title}</h2>
      <div className="divide-y divide-border/70 overflow-hidden rounded-xl bg-card">{children}</div>
      {hint && <p className="mt-2 px-1 text-xs leading-relaxed text-muted-foreground">{hint}</p>}
    </section>
  );
}

function SettingRow({ label, description, children }: { label: string; description?: string; children?: ReactNode }) {
  return (
    <div className="flex min-h-14 items-center justify-between gap-6 px-4 py-3">
      <div className="min-w-0">
        <div className="text-sm">{label}</div>
        {description && <div className="mt-0.5 text-xs text-muted-foreground">{description}</div>}
      </div>
      {children}
    </div>
  );
}
