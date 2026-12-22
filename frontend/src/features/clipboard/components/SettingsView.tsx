import { useEffect, useState } from "react";
import { Keyboard, RotateCcw, Trash2 } from "lucide-react";
import { ShortcutService } from "../../../../bindings/clipboard-manager/app";
import type { ReactNode } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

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
  const [candidate, setCandidate] = useState("");
  const [recording, setRecording] = useState(false);
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    void Promise.all([ShortcutService.GetShortcut(), ShortcutService.GetShortcutError()]).then(([saved, startupError]) => {
      if (!active) return;
      setShortcut(saved || DEFAULT_SHORTCUT);
      if (startupError) setError(`快捷键注册失败：${startupError}`);
    }).catch((loadError) => {
      if (active) setError(`读取快捷键配置失败：${errorMessage(loadError)}`);
    });
    return () => { active = false; };
  }, []);

  useEffect(() => {
    if (!recording) return;

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        setRecording(false);
        setCandidate("");
        setError("");
        return;
      }

      const nextShortcut = shortcutFromEvent(event);
      if (!nextShortcut) {
        if (!modifierKeys.has(event.key)) {
          setError("请使用 Ctrl、Alt、Shift 或 Meta 加一个按键。单独按修饰键不会被记录。");
        }
        return;
      }

      event.preventDefault();
      event.stopPropagation();
      setCandidate(nextShortcut);
      setError("");
      setNotice("");
    };

    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [recording]);

  const beginRecording = () => {
    setRecording(true);
    setCandidate("");
    setError("");
    setNotice("");
  };

  const cancelRecording = () => {
    setRecording(false);
    setCandidate("");
    setError("");
  };

  const saveShortcut = async () => {
    if (!candidate) {
      setError("请先按下想要设置的组合键。");
      return;
    }

    setBusy(true);
    setError("");
    try {
      await ShortcutService.SetShortcut(candidate);
      setShortcut(candidate);
      setRecording(false);
      setCandidate("");
      setNotice("快捷键已保存并立即生效。");
    } catch (saveError) {
      setError(`快捷键保存失败：${errorMessage(saveError)}`);
    } finally {
      setBusy(false);
    }
  };

  const resetShortcut = async () => {
    setBusy(true);
    setError("");
    try {
      await ShortcutService.ResetShortcut();
      setShortcut(DEFAULT_SHORTCUT);
      setRecording(false);
      setCandidate("");
      setNotice("已恢复默认快捷键。");
    } catch (resetError) {
      setError(`恢复默认快捷键失败：${errorMessage(resetError)}`);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="space-y-4">
      <Card className="shadow-none">
        <CardHeader>
          <CardTitle className="text-base">快捷键</CardTitle>
          <p className="mt-1 text-xs text-muted-foreground">配置唤起快速剪切板窗口的全局快捷键。</p>
        </CardHeader>
        <CardContent className="space-y-4 text-sm">
          <div className="flex flex-col gap-4 rounded-lg border border-border p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex items-start gap-3">
              <div className="mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
                <Keyboard className="size-4" />
              </div>
              <div>
                <div className="font-medium">唤起快速剪切板</div>
                <div className="mt-1 text-xs text-muted-foreground">通过全局快捷键快速打开剪切板窗口。</div>
                <div className="mt-3 flex flex-wrap items-center gap-2">
                  <span className="text-xs text-muted-foreground">当前快捷键</span>
                  <kbd className="rounded border border-border bg-muted px-2 py-1 text-xs font-medium">{displayShortcut(shortcut)}</kbd>
                </div>
              </div>
            </div>
            <div className="flex shrink-0 flex-wrap gap-2 sm:justify-end">
              <Button variant="outline" size="sm" onClick={beginRecording} disabled={busy || recording}>修改</Button>
              <Button variant="ghost" size="sm" onClick={() => { void resetShortcut(); }} disabled={busy || shortcut === DEFAULT_SHORTCUT}>
                <RotateCcw className="size-3.5" />恢复默认
              </Button>
            </div>
          </div>

          {recording && (
            <div className="rounded-lg border border-dashed border-ring bg-muted/40 p-4">
              <div className="font-medium">正在录制快捷键</div>
              <p className="mt-1 text-xs text-muted-foreground">请按下包含 Ctrl、Alt、Shift 或 Meta 的组合键，按 Esc 取消。</p>
              <div className="mt-3 flex min-h-10 items-center justify-between gap-3 rounded-md border border-border bg-background px-3">
                <kbd className="text-sm font-medium">{candidate ? displayShortcut(candidate) : "等待按键…"}</kbd>
                <div className="flex gap-2">
                  <Button variant="outline" size="sm" onClick={cancelRecording} disabled={busy}>取消</Button>
                  <Button size="sm" onClick={() => { void saveShortcut(); }} disabled={busy || !candidate}>确认保存</Button>
                </div>
              </div>
            </div>
          )}

          {(notice || error) && (
            <div className={error ? "rounded-md border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive" : "rounded-md border border-emerald-200 bg-emerald-50 px-3 py-2 text-xs text-emerald-700"}>
              {error || notice}
            </div>
          )}

          <div className="rounded-md bg-muted/50 px-3 py-2 text-xs text-muted-foreground">
            快捷键由桌面端原生全局快捷键机制注册。若系统或其他应用已占用该组合键，保存会失败，并保留之前的有效快捷键。
          </div>
        </CardContent>
      </Card>

      <Card className="shadow-none">
        <CardHeader>
          <CardTitle className="text-base">本地设置</CardTitle>
          <p className="mt-1 text-xs text-muted-foreground">当前版本的存储设置</p>
        </CardHeader>
        <CardContent className="space-y-4 text-sm">
          <SettingRow label="历史数据库" description="SQLite · 本地 AppData"><Badge variant="success">已启用</Badge></SettingRow>
          <SettingRow label="图片格式" description="捕获后保存为 PNG"><Badge variant="secondary">PNG</Badge></SettingRow>
          <Button variant="outline" onClick={onClearHistory}><Trash2 className="size-4" />清空全部历史</Button>
        </CardContent>
      </Card>
    </div>
  );
}

function SettingRow({ label, description, children }: { label: string; description: string; children: ReactNode }) {
  return (
    <div className="flex items-center justify-between rounded-lg border border-border p-3">
      <div><div className="font-medium">{label}</div><div className="mt-1 text-xs text-muted-foreground">{description}</div></div>
      {children}
    </div>
  );
}
