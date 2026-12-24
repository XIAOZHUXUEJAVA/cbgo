import { useState } from "react";
import { Monitor, Moon, Palette, Sun } from "lucide-react";
import { SegmentedTabs } from "../SegmentedTabs";
import type { SegmentedTabOption } from "../SegmentedTabs";
import { useTheme, type ThemeMode } from "@/lib/theme";
import { errorMessage } from "../../utils";
import { SettingRow, SettingSection } from "./SettingLayout";

const themeOptions: SegmentedTabOption<ThemeMode>[] = [
  { value: "light", label: "浅色", icon: Sun },
  { value: "dark", label: "深色", icon: Moon },
  { value: "system", label: "跟随系统", icon: Monitor },
];

export function AppearanceSection() {
  const { mode, setTheme } = useTheme();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const changeTheme = async (next: ThemeMode) => {
    if (busy || next === mode) return;
    setBusy(true);
    setError("");
    try {
      await setTheme(next);
    } catch (changeError) {
      setError(`保存外观设置失败：${errorMessage(changeError)}`);
    } finally {
      setBusy(false);
    }
  };

  return (
    <SettingSection
      title="外观"
      subtitle="切换应用主题，主窗口与快速剪切板同步生效"
      icon={Palette}
      hint={error ? <span className="text-destructive">{error}</span> : undefined}
    >
      <SettingRow label="主题模式" description="跟随系统时会随 Windows 深浅色设置自动切换" icon={Sun}>
        <SegmentedTabs
          options={themeOptions}
          value={mode}
          onChange={(next) => { void changeTheme(next); }}
          ariaLabel="主题模式"
          className={busy ? "pointer-events-none opacity-60" : undefined}
        />
      </SettingRow>
    </SettingSection>
  );
}
