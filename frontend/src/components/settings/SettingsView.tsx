import { Keyboard, Monitor, Moon, Power } from "lucide-react";
import type { AppState } from "../../api/anchor";
import { ToggleSwitch } from "../common/ToggleSwitch";

interface SettingsViewProps {
  state: AppState;
  busy: boolean;
  onToggleStartWithWindows: (enabled: boolean) => void;
}

export function SettingsView({
  state,
  busy,
  onToggleStartWithWindows,
}: SettingsViewProps) {
  return (
    <div className="max-w-3xl space-y-5">
      {/* Startup & launch behavior */}
      <section className="rounded-lg border border-[#282d34] bg-[#181b1f] p-6">
        <div className="flex items-center gap-2 text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase">
          <Power className="h-3.5 w-3.5" />
          <span>Startup &amp; Launch</span>
        </div>

        <div className="mt-4 divide-y divide-[#262b32]">
          <div className="flex items-start justify-between gap-6 pb-5">
            <div>
              <div className="flex items-center gap-2">
                <h3 className="text-sm font-medium text-[#f1f3f5]">
                  Start with Windows
                </h3>
                <span
                  className={`rounded px-2 py-0.5 text-[11px] font-medium ${
                    state.startWithWindows
                      ? "border border-[#496951] bg-[#1e2c22] text-[#a9cab1]"
                      : "border border-[#313740] bg-[#20242a] text-[#929ba6]"
                  }`}
                >
                  {state.startWithWindows ? "Enabled" : "Disabled"}
                </span>
              </div>
              <p className="mt-1 text-sm text-[#8a939e]">
                {state.startupDetail}
              </p>
            </div>
            <div className="pt-0.5">
              <ToggleSwitch
                checked={state.startWithWindows}
                disabled={busy || !state.startupSupported}
                label="Start with Windows"
                onToggle={() =>
                  onToggleStartWithWindows(!state.startWithWindows)
                }
              />
            </div>
          </div>

          <div className="flex items-start justify-between gap-6 pt-5">
            <div>
              <div className="flex items-center gap-2">
                <Monitor className="h-4 w-4 text-[#7c8590]" />
                <h3 className="text-sm font-medium text-[#f1f3f5]">
                  Launch behavior
                </h3>
              </div>
              <p className="mt-1 text-sm text-[#8a939e]">
                Anchor opens its standard desktop window on launch. Starting
                minimized or in the system tray is coming soon.
              </p>
            </div>
            <span className="shrink-0 rounded-md border border-[#313740] bg-[#20242a] px-3 py-1.5 text-xs font-medium text-[#b5bdc6]">
              Normal window
            </span>
          </div>
        </div>
      </section>

      {/* Global capture shortcut */}
      <section className="rounded-lg border border-[#282d34] bg-[#181b1f] p-6">
        <div className="flex items-center gap-2 text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase">
          <Keyboard className="h-3.5 w-3.5" />
          <span>Keyboard Shortcut</span>
        </div>

        <div className="mt-4 flex flex-col justify-between gap-4 sm:flex-row sm:items-start">
          <div>
            <div className="flex items-center gap-2">
              <h3 className="text-sm font-medium text-[#f1f3f5]">
                Global capture shortcut
              </h3>
              <span className="rounded border border-[#313740] bg-[#20242a] px-2 py-0.5 text-[10px] font-medium tracking-wide text-[#929ba6] uppercase">
                Customizing coming soon
              </span>
            </div>
            <p className="mt-1 text-sm text-[#8a939e]">
              {state.shortcutRegistered
                ? "Registered globally through Windows. Toggles capture mode even when Anchor is not focused."
                : state.shortcutError ||
                  "Global shortcut could not be registered on this system."}
            </p>
          </div>
          <kbd className="shrink-0 self-start rounded-md border border-[#363d46] bg-[#20242a] px-3 py-1.5 text-xs font-semibold text-[#e1e5ea]">
            {state.shortcut}
          </kbd>
        </div>
      </section>

      {/* Appearance */}
      <section className="rounded-lg border border-[#282d34] bg-[#181b1f] p-6">
        <div className="flex items-center gap-2 text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase">
          <Moon className="h-3.5 w-3.5" />
          <span>Appearance</span>
        </div>

        <div className="mt-4 flex items-start justify-between gap-6">
          <div>
            <h3 className="text-sm font-medium text-[#f1f3f5]">Theme</h3>
            <p className="mt-1 text-sm text-[#8a939e]">
              Anchor currently supports a dark interface only. Additional theme
              options are coming soon.
            </p>
          </div>
          <span className="shrink-0 rounded-md border border-[#313740] bg-[#20242a] px-3 py-1.5 text-xs font-medium text-[#b5bdc6]">
            Dark only
          </span>
        </div>
      </section>
    </div>
  );
}
