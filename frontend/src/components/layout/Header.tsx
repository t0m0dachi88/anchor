import type { NavPage } from "../../types/navigation";

interface HeaderProps {
  activePage: NavPage;
  numLockOn: boolean;
  captureEnabled: boolean;
  captureReady: boolean;
}

const PAGE_LABELS: Record<NavPage, string> = {
  dashboard: "Dashboard",
  profiles: "Profiles",
  settings: "Settings",
};

export function Header({
  activePage,
  numLockOn,
  captureEnabled,
  captureReady,
}: HeaderProps) {
  return (
    <header className="flex h-16 shrink-0 items-center justify-between gap-4 border-b border-[#24282e] bg-[#131619] px-8">
      <div className="flex items-center gap-2 text-sm">
        <span className="font-semibold text-[#e6e8eb]">Anchor</span>
        <span className="text-[#4a515a]">/</span>
        <span className="text-[#9aa2ac]">{PAGE_LABELS[activePage]}</span>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <div
          className={`flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium ${
            numLockOn
              ? "border-[#383e47] bg-[#1b1f24] text-[#b8c0ca]"
              : "border-[#3c4d41] bg-[#19221c] text-[#a7c6ae]"
          }`}
        >
          <span className="text-[#7c8590]">Num Lock:</span>
          <span>{numLockOn ? "ON" : "OFF"}</span>
        </div>

        <div
          className={`flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium ${
            captureEnabled
              ? "border-[#4b6b53] bg-[#1c2820] text-[#b8d4be]"
              : "border-[#2c3138] bg-[#1a1e23] text-[#98a0aa]"
          }`}
        >
          <span className="text-[#7c8590]">Capture Mode:</span>
          <span>{captureEnabled ? "ACTIVE" : "INACTIVE"}</span>
        </div>

        <div
          className={`flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold ${
            captureReady
              ? "border-[#547a5e] bg-[#1f3024] text-[#c3e0c9]"
              : "border-[#2c3138] bg-[#1a1e23] text-[#8d96a0]"
          }`}
        >
          <span
            className={`h-2 w-2 rounded-full ${
              captureReady ? "bg-[#82b08d]" : "bg-[#656e78]"
            }`}
          />
          <span>Capture Ready: {captureReady ? "YES" : "NO"}</span>
        </div>
      </div>
    </header>
  );
}
