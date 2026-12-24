import { AppearanceSection } from "./settings/AppearanceSection";
import { AutoCleanupSection } from "./settings/AutoCleanupSection";
import { AutostartSection } from "./settings/AutostartSection";
import { DangerZoneSection } from "./settings/DangerZoneSection";
import { SettingGroup } from "./settings/SettingLayout";
import { ShortcutSection } from "./settings/ShortcutSection";
import { StorageSection } from "./settings/StorageSection";
import type { MonthActivity } from "../types";

type SettingsViewProps = {
  months: MonthActivity[];
  onClearHistory: () => void;
  onClearMonth: (month: string, count: number) => void;
};

export function SettingsView({ months, onClearHistory, onClearMonth }: SettingsViewProps) {
  return (
    <div className="max-w-2xl space-y-5">
      <h1 className="text-xl font-semibold tracking-tight">设置</h1>
      <SettingGroup title="通用">
        <AutostartSection />
        <AppearanceSection />
        <ShortcutSection />
      </SettingGroup>
      <SettingGroup title="存储与清理">
        <StorageSection />
        <AutoCleanupSection />
      </SettingGroup>
      <SettingGroup title="危险操作">
        <DangerZoneSection months={months} onClearHistory={onClearHistory} onClearMonth={onClearMonth} />
      </SettingGroup>
    </div>
  );
}
