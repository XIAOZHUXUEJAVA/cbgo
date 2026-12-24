import { cn } from "@/lib/utils";
import type { ClipboardRecord } from "../types";

type FileTypeInfo = { label: string; color: string; tint: string };

const fileTypes: Record<string, FileTypeInfo> = {
  pdf: { label: "PDF", color: "#dc2626", tint: "#fee2e2" },
  doc: { label: "DOC", color: "#2563eb", tint: "#dbeafe" },
  docx: { label: "DOC", color: "#2563eb", tint: "#dbeafe" },
  rtf: { label: "RTF", color: "#2563eb", tint: "#dbeafe" },
  odt: { label: "ODT", color: "#2563eb", tint: "#dbeafe" },
  xls: { label: "XLS", color: "#16a34a", tint: "#dcfce7" },
  xlsx: { label: "XLS", color: "#16a34a", tint: "#dcfce7" },
  xlsm: { label: "XLS", color: "#16a34a", tint: "#dcfce7" },
  csv: { label: "CSV", color: "#16a34a", tint: "#dcfce7" },
  ods: { label: "ODS", color: "#16a34a", tint: "#dcfce7" },
  et: { label: "XLS", color: "#16a34a", tint: "#dcfce7" },
  ppt: { label: "PPT", color: "#ea580c", tint: "#ffedd5" },
  pptx: { label: "PPT", color: "#ea580c", tint: "#ffedd5" },
  pps: { label: "PPT", color: "#ea580c", tint: "#ffedd5" },
  ppsx: { label: "PPT", color: "#ea580c", tint: "#ffedd5" },
  odp: { label: "ODP", color: "#ea580c", tint: "#ffedd5" },
  dps: { label: "PPT", color: "#ea580c", tint: "#ffedd5" },
  jpg: { label: "IMG", color: "#059669", tint: "#d1fae5" },
  jpeg: { label: "IMG", color: "#059669", tint: "#d1fae5" },
  png: { label: "IMG", color: "#059669", tint: "#d1fae5" },
  gif: { label: "GIF", color: "#059669", tint: "#d1fae5" },
  bmp: { label: "IMG", color: "#059669", tint: "#d1fae5" },
  webp: { label: "IMG", color: "#059669", tint: "#d1fae5" },
  svg: { label: "SVG", color: "#059669", tint: "#d1fae5" },
  ico: { label: "ICO", color: "#059669", tint: "#d1fae5" },
  tif: { label: "IMG", color: "#059669", tint: "#d1fae5" },
  tiff: { label: "IMG", color: "#059669", tint: "#d1fae5" },
  heic: { label: "IMG", color: "#059669", tint: "#d1fae5" },
  avif: { label: "IMG", color: "#059669", tint: "#d1fae5" },
  zip: { label: "ZIP", color: "#d97706", tint: "#fef3c7" },
  rar: { label: "RAR", color: "#d97706", tint: "#fef3c7" },
  "7z": { label: "7Z", color: "#d97706", tint: "#fef3c7" },
  tar: { label: "TAR", color: "#d97706", tint: "#fef3c7" },
  gz: { label: "GZ", color: "#d97706", tint: "#fef3c7" },
  bz2: { label: "BZ2", color: "#d97706", tint: "#fef3c7" },
  xz: { label: "XZ", color: "#d97706", tint: "#fef3c7" },
  tgz: { label: "TGZ", color: "#d97706", tint: "#fef3c7" },
  mp3: { label: "MP3", color: "#c026d3", tint: "#fae8ff" },
  wav: { label: "WAV", color: "#c026d3", tint: "#fae8ff" },
  flac: { label: "FLAC", color: "#c026d3", tint: "#fae8ff" },
  aac: { label: "AAC", color: "#c026d3", tint: "#fae8ff" },
  ogg: { label: "OGG", color: "#c026d3", tint: "#fae8ff" },
  m4a: { label: "M4A", color: "#c026d3", tint: "#fae8ff" },
  wma: { label: "WMA", color: "#c026d3", tint: "#fae8ff" },
  mp4: { label: "MP4", color: "#e11d48", tint: "#ffe4e6" },
  avi: { label: "AVI", color: "#e11d48", tint: "#ffe4e6" },
  mkv: { label: "MKV", color: "#e11d48", tint: "#ffe4e6" },
  mov: { label: "MOV", color: "#e11d48", tint: "#ffe4e6" },
  wmv: { label: "WMV", color: "#e11d48", tint: "#ffe4e6" },
  flv: { label: "FLV", color: "#e11d48", tint: "#ffe4e6" },
  webm: { label: "WEBM", color: "#e11d48", tint: "#ffe4e6" },
  m4v: { label: "M4V", color: "#e11d48", tint: "#ffe4e6" },
  js: { label: "CODE", color: "#7c3aed", tint: "#ede9fe" },
  ts: { label: "CODE", color: "#7c3aed", tint: "#ede9fe" },
  tsx: { label: "CODE", color: "#7c3aed", tint: "#ede9fe" },
  jsx: { label: "CODE", color: "#7c3aed", tint: "#ede9fe" },
  json: { label: "JSON", color: "#7c3aed", tint: "#ede9fe" },
  html: { label: "HTML", color: "#7c3aed", tint: "#ede9fe" },
  htm: { label: "HTML", color: "#7c3aed", tint: "#ede9fe" },
  css: { label: "CSS", color: "#7c3aed", tint: "#ede9fe" },
  scss: { label: "CODE", color: "#7c3aed", tint: "#ede9fe" },
  less: { label: "CODE", color: "#7c3aed", tint: "#ede9fe" },
  go: { label: "GO", color: "#7c3aed", tint: "#ede9fe" },
  py: { label: "PY", color: "#7c3aed", tint: "#ede9fe" },
  java: { label: "JAVA", color: "#7c3aed", tint: "#ede9fe" },
  c: { label: "C", color: "#7c3aed", tint: "#ede9fe" },
  cpp: { label: "CPP", color: "#7c3aed", tint: "#ede9fe" },
  h: { label: "H", color: "#7c3aed", tint: "#ede9fe" },
  cs: { label: "C#", color: "#7c3aed", tint: "#ede9fe" },
  php: { label: "PHP", color: "#7c3aed", tint: "#ede9fe" },
  rb: { label: "RB", color: "#7c3aed", tint: "#ede9fe" },
  rs: { label: "RS", color: "#7c3aed", tint: "#ede9fe" },
  sh: { label: "SH", color: "#7c3aed", tint: "#ede9fe" },
  yaml: { label: "YAML", color: "#7c3aed", tint: "#ede9fe" },
  yml: { label: "YAML", color: "#7c3aed", tint: "#ede9fe" },
  xml: { label: "XML", color: "#7c3aed", tint: "#ede9fe" },
  sql: { label: "SQL", color: "#7c3aed", tint: "#ede9fe" },
  txt: { label: "TXT", color: "#475569", tint: "#e2e8f0" },
  md: { label: "MD", color: "#475569", tint: "#e2e8f0" },
  markdown: { label: "MD", color: "#475569", tint: "#e2e8f0" },
  log: { label: "LOG", color: "#475569", tint: "#e2e8f0" },
  exe: { label: "EXE", color: "#475569", tint: "#e2e8f0" },
  msi: { label: "MSI", color: "#475569", tint: "#e2e8f0" },
  bat: { label: "BAT", color: "#475569", tint: "#e2e8f0" },
  cmd: { label: "CMD", color: "#475569", tint: "#e2e8f0" },
  com: { label: "COM", color: "#475569", tint: "#e2e8f0" },
};

const fallbackFileType: FileTypeInfo = { label: "FILE", color: "#64748b", tint: "#e2e8f0" };

function getFileType(record: ClipboardRecord) {
  const source = record.paths?.[0] ?? record.path ?? record.preview;
  const name = source.split(/[\\/]/).pop() ?? "";
  const dotIndex = name.lastIndexOf(".");
  const extension = dotIndex > 0 ? name.slice(dotIndex + 1).toLowerCase() : "";
  return fileTypes[extension] ?? fallbackFileType;
}

export function FileTypeIcon({ record, compact = false, className }: { record: ClipboardRecord; compact?: boolean; className?: string }) {
  const { label, color, tint } = getFileType(record);
  const fontSize = label.length > 3 ? 5.4 : 6.4;

  return (
    <svg
      viewBox="0 0 40 40"
      aria-hidden
      className={cn("shrink-0", compact ? "size-9" : "size-10", className)}
    >
      <rect x="1" y="1" width="38" height="38" rx="9" fill={tint} />
      <path
        d="M14 7h8.5L29 13.5V31a2 2 0 0 1-2 2H14a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2Z"
        fill="#ffffff"
        stroke={color}
        strokeWidth="1.4"
        strokeLinejoin="round"
      />
      <path d="M22.5 7v5a1.5 1.5 0 0 0 1.5 1.5h5" fill="none" stroke={color} strokeWidth="1.4" strokeLinejoin="round" />
      <text
        x="21"
        y="27.5"
        textAnchor="middle"
        fill={color}
        fontSize={fontSize}
        fontWeight="700"
        fontFamily="Segoe UI, sans-serif"
        letterSpacing={label.length > 3 ? "-0.2" : "0"}
      >
        {label}
      </text>
    </svg>
  );
}
