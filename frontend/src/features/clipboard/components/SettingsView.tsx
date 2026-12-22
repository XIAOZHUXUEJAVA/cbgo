import { useCallback, useEffect, useState } from "react";
import { FolderOpen, RotateCcw, Trash2 } from "lucide-react";
import { ShortcutService, StorageService } from "../../../../bindings/clipboard-manager/app";
import type { StorageInfo } from "../../../../bindings/clipboard-manager/app/models";
import type { ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { cn } from "@/lib/utils";

type PendingStorageChange =
  | { kind: "change"; path: string; hasDatabase: boolean }
  | { kind: "reset" };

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
  const [storageInfo, setStorageInfo] = useState<StorageInfo | null>(null);
  const [storageBusy, setStorageBusy] = useState(false);
  const [storageNotice, setStorageNotice] = useState("");
  const [storageError, setStorageError] = useState("");
  const [pendingStorageChange, setPendingStorageChange] = useState<PendingStorageChange | null>(null);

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

  useEffect(() => {
    let active = true;
    void StorageService.GetStorageInfo().then((info) => {
      if (active) setStorageInfo(info);
    }).catch((loadError) => {
      if (active) setStorageError(`读取数据目录失败：${errorMessage(loadError)}`);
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

  const chooseDataDirectory = async () => {
    if (storageBusy) return;
    setStorageBusy(true);
    setStorageError("");
    setStorageNotice("");
    try {
      const selected = await StorageService.PickDataDirectory();
      if (!selected) return;
      const info = await StorageService.InspectDataDirectory(selected);
      if (info.isCurrent) {
        setStorageNotice("当前已使用该数据目录。");
        return;
      }
      setPendingStorageChange({ kind: "change", path: info.path, hasDatabase: info.hasDatabase });
    } catch (changeError) {
      setStorageError(`选择数据目录失败：${errorMessage(changeError)}`);
    } finally {
      setStorageBusy(false);
    }
  };

  const applyStorageChange = async () => {
    if (!pendingStorageChange) return;
    setStorageBusy(true);
    setStorageError("");
    setStorageNotice("");
    try {
      if (pendingStorageChange.kind === "change") {
        await StorageService.ChangeDataDirectory(pendingStorageChange.path);
      } else {
        await StorageService.ResetDataDirectory();
      }
      setPendingStorageChange(null);
      setStorageNotice("数据目录已更新，正在重启应用…");
      await StorageService.RestartApplication();
    } catch (changeError) {
      setStorageError(`更改数据目录失败：${errorMessage(changeError)}`);
      setPendingStorageChange(null);
    } finally {
      setStorageBusy(false);
    }
  };

  const storageHint = storageError
    ? <span className="text-destructive">{storageError}</span>
    : storageNotice
      ? storageNotice
      : storageInfo?.warning
        ? <span className="text-destructive">{storageInfo.warning}</span>
        : undefined;

  return (
    <>
    <div className="max-w-2xl space-y-7">
      <h1 className="text-xl font-semibold tracking-tight">设置</h1>

      <SettingSection title="快捷键" hint={shortcutHint}>
        <SettingRow label="唤起快速剪切板">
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

      <SettingSection title="本地存储" hint={storageHint}>
        <SettingRow label="数据目录" description={storageInfo?.dataDir || "读取中…"}>
          <Button
            variant="outline"
            size="sm"
            className="shrink-0"
            onClick={() => { void chooseDataDirectory(); }}
            disabled={storageBusy || !storageInfo}
          >
            <FolderOpen className="size-3.5" />更改目录
          </Button>
        </SettingRow>
        <SettingRow label="图片格式" description="捕获后保存为 PNG">
          <span className="shrink-0 text-sm text-muted-foreground">PNG</span>
        </SettingRow>
        {storageInfo?.isCustom && (
          <div className="flex justify-end px-4 py-3">
            <Button
              variant="outline"
              size="sm"
              onClick={() => { setStorageError(""); setStorageNotice(""); setPendingStorageChange({ kind: "reset" }); }}
              disabled={storageBusy}
            >
              <RotateCcw className="size-3.5" />恢复默认
            </Button>
          </div>
        )}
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
    {pendingStorageChange && (
      <ConfirmDialog
        title={pendingStorageChange.kind === "reset" ? "恢复默认数据目录？" : "切换数据目录？"}
        description={pendingStorageChange.kind === "reset"
          ? "将把当前数据库和图片迁移到默认目录并自动重启，默认目录中原有的数据库会保留为 .bak 备份。"
          : pendingStorageChange.hasDatabase
            ? `目标目录 ${pendingStorageChange.path} 已包含剪切板数据，切换后将直接使用该目录中的历史记录，应用会自动重启。`
            : `将把当前数据库和图片迁移到 ${pendingStorageChange.path}，旧目录中的数据会保留，迁移完成后应用会自动重启。`}
        confirmLabel={pendingStorageChange.kind === "reset" ? "恢复并重启" : "切换并重启"}
        onConfirm={applyStorageChange}
        onClose={() => setPendingStorageChange(null)}
      />
    )}
    </>
  );
}

function SettingSection({ title, hint, children }: { title: string; hint?: ReactNode; children: ReactNode }) {
  return (
    <section>
      <h2 className="mb-2 px-1 text-sm font-semibold">{title}</h2>
      <div className="divide-y divide-border/60 overflow-hidden rounded-xl border border-border/60 bg-card">{children}</div>
      {hint && <p className="mt-2 px-1 text-xs leading-relaxed text-muted-foreground">{hint}</p>}
    </section>
  );
}

function SettingRow({ label, description, children }: { label: string; description?: string; children?: ReactNode }) {
  return (
    <div className="flex min-h-14 items-center justify-between gap-6 px-4 py-3">
      <div className="min-w-0">
        <div className="text-sm">{label}</div>
        {description && <div className="mt-0.5 break-all text-xs text-muted-foreground">{description}</div>}
      </div>
      {children}
    </div>
  );
}
