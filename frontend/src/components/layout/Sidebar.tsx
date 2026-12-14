import {
  Anchor as AnchorIcon,
  ChevronRight,
  Layers,
  LayoutGrid,
  Settings,
} from "lucide-react";
import type { NavPage } from "../../types/navigation";

interface SidebarProps {
  activePage: NavPage;
  onSelectPage: (page: NavPage) => void;
}

const NAV_ITEMS: { id: NavPage; label: string; icon: typeof LayoutGrid }[] = [
  { id: "dashboard", label: "Dashboard", icon: LayoutGrid },
  { id: "profiles", label: "Profiles", icon: Layers },
  { id: "settings", label: "Settings", icon: Settings },
];

export function Sidebar({ activePage, onSelectPage }: SidebarProps) {
  return (
    <aside className="flex w-60 shrink-0 flex-col border-r border-[#24282e] bg-[#15181b] px-4 py-6">
      <div className="mb-9 flex items-center gap-3 px-2">
        <div className="flex h-9 w-9 items-center justify-center rounded-lg border border-[#343a42] bg-[#202429] text-[#e6e8eb]">
          <AnchorIcon className="h-5 w-5" />
        </div>
        <div className="min-w-0">
          <div className="text-base font-semibold tracking-tight text-[#f1f3f5]">
            Anchor
          </div>
          <div className="truncate text-[11px] text-[#838b95]">
            Your keyboard. Your control.
          </div>
        </div>
      </div>

      <div className="mb-2 px-2 text-[10px] font-semibold tracking-widest text-[#6c747e] uppercase">
        Workspace
      </div>

      <nav className="flex flex-col gap-1" aria-label="Primary navigation">
        {NAV_ITEMS.map(({ id, label, icon: Icon }) => {
          const isActive = activePage === id;
          return (
            <button
              key={id}
              type="button"
              onClick={() => onSelectPage(id)}
              aria-current={isActive ? "page" : undefined}
              className={`flex w-full cursor-pointer items-center gap-3 rounded-md px-3 py-2.5 text-left text-sm font-medium transition-colors ${
                isActive
                  ? "bg-[#22272d] text-[#f3f5f7]"
                  : "text-[#8e96a0] hover:bg-[#1c2025] hover:text-[#d5d9df]"
              }`}
            >
              <Icon className="h-4 w-4 shrink-0" />
              <span className="flex-1">{label}</span>
              {isActive && (
                <ChevronRight className="h-3.5 w-3.5 text-[#7a8490]" />
              )}
            </button>
          );
        })}
      </nav>

      <div className="mt-auto border-t border-[#24282e] px-2 pt-4">
        <div className="flex items-center gap-2 text-[11px] text-[#8e96a0]">
          <span className="h-2 w-2 rounded-full bg-[#6e9478]" />
          <span>Local Windows App</span>
        </div>
        <div className="mt-1.5 text-[10px] tracking-wider text-[#626a73] uppercase">
          Anchor · Phase 2
        </div>
      </div>
    </aside>
  );
}
