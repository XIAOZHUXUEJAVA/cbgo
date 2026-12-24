import { useCallback, useEffect, useState } from "react";
import { Keyboard, RotateCcw, Zap } from "lucide-react";
import { ShortcutService } from "../../../../../bindings/cbgo/app";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { DEFAULT_SHORTCUT, formatShortcut } from "../../constants";
import { errorMessage } from "../../utils";
import { SettingRow, SettingSection, settingControlClass } from "./SettingLayout";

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

export function ShortcutSection() {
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
    <SettingSection title="快捷键" subtitle="设置唤起快速剪切板的全局组合键" icon={Keyboard} hint={shortcutHint}>
      <SettingRow label="唤起快速剪切板" icon={Zap}>
        <button
          type="button"
          className={cn(
            settingControlClass,
            "min-w-48 text-left font-medium",
            recording ? "border-ring text-muted-foreground ring-2 ring-ring/25" : "border-border hover:bg-muted",
            busy && "cursor-wait opacity-60",
          )}
          disabled={busy}
          onClick={recording ? cancelRecording : beginRecording}
        >
          {busy ? "保存中…" : recording ? "请按下组合键…" : formatShortcut(shortcut)}
        </button>
      </SettingRow>
      <div className="flex justify-end px-4 py-3">
        <Button
          variant="outline"
          size="sm"
          className="min-w-28"
          onClick={() => { void resetShortcut(); }}
          disabled={busy || shortcut === DEFAULT_SHORTCUT}
        >
          <RotateCcw className="size-3.5" />恢复默认
        </Button>
      </div>
    </SettingSection>
  );
}
