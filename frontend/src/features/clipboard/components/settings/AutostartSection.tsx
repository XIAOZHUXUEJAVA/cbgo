import { useEffect, useState } from "react";
import { Power } from "lucide-react";
import { AutostartService } from "../../../../../bindings/cbgo/app";
import { cn } from "@/lib/utils";
import { errorMessage } from "../../utils";
import { SettingRow } from "./SettingLayout";

export function AutostartSection() {
  const [enabled, setEnabled] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    void AutostartService.IsAutostartEnabled().then((value) => {
      if (!active) return;
      setEnabled(Boolean(value));
      setLoaded(true);
    }).catch((loadError) => {
      if (!active) return;
      setError(`读取开机自启动设置失败：${errorMessage(loadError)}`);
      setLoaded(true);
    });
    return () => { active = false; };
  }, []);

  const toggle = async () => {
    if (!loaded || busy) return;
    const next = !enabled;
    setBusy(true);
    setError("");
    try {
      await AutostartService.SetAutostartEnabled(next);
      setEnabled(next);
    } catch (toggleError) {
      setError(`保存开机自启动设置失败：${errorMessage(toggleError)}`);
    } finally {
      setBusy(false);
    }
  };

  return (
    <SettingRow
      label="开机自启动"
      description={error ? <span className="text-destructive">{error}</span> : "登录后在后台启动，常驻托盘"}
      icon={Power}
    >
      <button
        type="button"
        role="switch"
        aria-checked={enabled}
        aria-label="开机自启动"
        disabled={!loaded || busy}
        onClick={() => { void toggle(); }}
        className={cn(
          "relative h-6 w-11 shrink-0 rounded-full border transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring/50 disabled:cursor-wait disabled:opacity-60",
          enabled ? "border-primary bg-primary" : "border-border bg-muted",
        )}
      >
        <span
          className={cn(
            "absolute top-[2px] left-[2px] size-[18px] rounded-full bg-card shadow-sm transition-transform",
            enabled ? "translate-x-[20px]" : "translate-x-0",
          )}
        />
      </button>
    </SettingRow>
  );
}
