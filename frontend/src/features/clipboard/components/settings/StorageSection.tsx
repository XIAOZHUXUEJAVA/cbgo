import { useEffect, useState } from "react";
import { FolderOpen, HardDrive, Image, RotateCcw } from "lucide-react";
import { StorageService } from "../../../../../bindings/cbgo/app";
import type { StorageInfo } from "../../../../../bindings/cbgo/app/models";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { errorMessage } from "../../utils";
import { cn } from "@/lib/utils";
import { SettingRow, SettingSection, settingControlClass } from "./SettingLayout";

type PendingStorageChange =
  | { kind: "change"; path: string; hasDatabase: boolean }
  | { kind: "reset" };

export function StorageSection() {
  const [storageInfo, setStorageInfo] = useState<StorageInfo | null>(null);
  const [storageBusy, setStorageBusy] = useState(false);
  const [storageNotice, setStorageNotice] = useState("");
  const [storageError, setStorageError] = useState("");
  const [imageFormat, setImageFormat] = useState("png");
  const [imageFormatBusy, setImageFormatBusy] = useState(false);
  const [pendingStorageChange, setPendingStorageChange] = useState<PendingStorageChange | null>(null);

  useEffect(() => {
    let active = true;
    void Promise.all([StorageService.GetStorageInfo(), StorageService.GetImageFormat()]).then(([info, format]) => {
      if (!active) return;
      setStorageInfo(info);
      setImageFormat(format || "png");
    }).catch((loadError) => {
      if (active) setStorageError(`读取本地存储设置失败：${errorMessage(loadError)}`);
    });
    return () => { active = false; };
  }, []);

  const changeImageFormat = async (nextFormat: string) => {
    if (imageFormatBusy || nextFormat === imageFormat) return;
    setImageFormatBusy(true);
    setStorageError("");
    setStorageNotice("");
    try {
      await StorageService.SetImageFormat(nextFormat);
      setImageFormat(nextFormat);
      setStorageNotice("图片格式已保存，仅对之后捕获的图片生效。");
    } catch (changeError) {
      setStorageError(`保存图片格式失败：${errorMessage(changeError)}`);
    } finally {
      setImageFormatBusy(false);
    }
  };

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
      <SettingSection title="本地存储" subtitle="数据目录与图片存储格式" icon={HardDrive} hint={storageHint}>
        <SettingRow label="数据目录" description={storageInfo?.dataDir || "读取中…"} icon={FolderOpen}>
          <Button
            variant="outline"
            size="sm"
            className="min-w-28 shrink-0"
            onClick={() => { void chooseDataDirectory(); }}
            disabled={storageBusy || !storageInfo}
          >
            <FolderOpen className="size-3.5" />更改目录
          </Button>
        </SettingRow>
        <SettingRow label="图片格式" description="PNG 无损支持透明，JPEG 体积更小；仅对之后捕获的图片生效" icon={Image}>
          <select
            aria-label="选择图片格式"
            className={cn(settingControlClass, "min-w-28 border-border")}
            value={imageFormat}
            onChange={(event) => { void changeImageFormat(event.target.value); }}
            disabled={imageFormatBusy || !storageInfo}
          >
            <option value="png">PNG</option>
            <option value="jpeg">JPEG</option>
            <option value="bmp">BMP</option>
          </select>
        </SettingRow>
        {storageInfo?.isCustom && (
          <div className="flex justify-end px-4 py-3">
            <Button
              variant="outline"
              size="sm"
              className="min-w-28"
              onClick={() => { setStorageError(""); setStorageNotice(""); setPendingStorageChange({ kind: "reset" }); }}
              disabled={storageBusy}
            >
              <RotateCcw className="size-3.5" />恢复默认
            </Button>
          </div>
        )}
      </SettingSection>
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
