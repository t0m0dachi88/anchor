import { AlertTriangle, CheckCircle2 } from "lucide-react";
import type { AppState, Profile } from "../../api/anchor";
import { ToggleSwitch } from "../common/ToggleSwitch";
import { NumpadGrid } from "./NumpadGrid";

interface DashboardViewProps {
  state: AppState;
  activeProfile: Profile | undefined;
  pressedKeys: ReadonlySet<string>;
  busy: boolean;
  onSelectProfile: (profileId: string) => void;
  onToggleCapture: () => void;
}

export function DashboardView({
  state,
  activeProfile,
  pressedKeys,
  busy,
  onSelectProfile,
  onToggleCapture,
}: DashboardViewProps) {
  const shortcutParts = state.shortcut
    .split("+")
    .map((part) => part.trim())
    .filter(Boolean);

  return (
    <div className="space-y-5">
      {/* Top overview & profile selector */}
      <section className="flex flex-col justify-between gap-4 rounded-lg border border-[#282d34] bg-[#181b1f] p-5 sm:flex-row sm:items-center">
        <div>
          <div className="text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase">
            Active Configuration
          </div>
          <h2 className="mt-1 text-base font-semibold text-[#f1f3f5]">
            Keyboard overview
          </h2>
          <p className="mt-0.5 text-sm text-[#8a939e]">
            Monitor numpad capture status and test physical numpad key
            detection.
          </p>
        </div>

        <div className="flex min-w-[220px] flex-col gap-1.5">
          <label
            htmlFor="dashboard-profile-select"
            className="text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase"
          >
            Profile
          </label>
          <select
            id="dashboard-profile-select"
            disabled={busy}
            value={state.activeProfile}
            onChange={(e) => onSelectProfile(e.target.value)}
            className="rounded-md border border-[#353b44] bg-[#20242a] px-3 py-2 text-sm text-[#e6e8eb] outline-none focus:border-[#6a8872] disabled:opacity-50"
          >
            {(state.profiles ?? []).map((p) => (
              <option key={p.id} value={p.id}>
                {p.name}
              </option>
            ))}
          </select>
        </div>
      </section>

      {/* Main two-column grid */}
      <div className="grid grid-cols-1 gap-5 lg:grid-cols-[minmax(380px,1.4fr)_minmax(280px,1fr)]">
        <NumpadGrid
          pressedKeys={pressedKeys}
          lastKeyId={state.lastKeyId}
          numLockOn={state.numLockOn}
          captureReady={state.captureReady}
        />

        <div className="flex flex-col gap-5">
          {/* Capture mode control */}
          <section className="rounded-lg border border-[#282d34] bg-[#181b1f] p-6">
            <div className="text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase">
              System Control
            </div>
            <h2 className="mt-1 text-base font-semibold text-[#f1f3f5]">
              Capture mode
            </h2>
            <p className="mt-1 text-sm text-[#8a939e]">
              Numpad interception activates only when Num Lock is OFF, Capture
              Mode is ACTIVE, and the keyboard hook is running.
            </p>

            <div className="mt-5 flex items-center justify-between border-y border-[#262b32] py-4">
              <div>
                <div className="text-sm font-medium text-[#f1f3f5]">
                  {state.captureEnabled ? "ACTIVE" : "INACTIVE"}
                </div>
                <div className="mt-0.5 text-xs text-[#848d98]">
                  {state.captureReady
                    ? "Intercepting physical numpad keys"
                    : state.captureEnabled && state.numLockOn
                      ? "Waiting for Num Lock OFF (normal typing active)"
                      : !state.hookRunning
                        ? "Keyboard hook is not running"
                        : "Normal keyboard behavior"}
                </div>
              </div>
              <ToggleSwitch
                checked={state.captureEnabled}
                disabled={busy}
                label="Toggle capture mode"
                onToggle={onToggleCapture}
              />
            </div>

            {!state.hookRunning && (
              <div
                role="alert"
                className="mt-4 flex items-start gap-2 rounded-md border border-[#5c4328] bg-[#261f16] px-3 py-2.5 text-xs text-[#d6b78d]"
              >
                <AlertTriangle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-[#c99b5b]" />
                <span>
                  {state.hookError ||
                    "Global keyboard hook is unavailable. Capture Ready remains NO."}
                </span>
              </div>
            )}

            <div className="mt-4 flex flex-wrap items-center justify-between gap-2">
              <span className="text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase">
                Global shortcut
              </span>
              <div className="flex items-center gap-1">
                {shortcutParts.map((part, idx) => (
                  <span key={part} className="flex items-center gap-1">
                    {idx > 0 && (
                      <span className="text-xs text-[#67707b]">+</span>
                    )}
                    <kbd className="rounded border border-[#363d46] bg-[#20242a] px-2 py-1 text-[11px] font-medium text-[#d5dae0]">
                      {part}
                    </kbd>
                  </span>
                ))}
              </div>
            </div>

            <div className="mt-3.5 flex items-start gap-2 text-xs">
              {state.shortcutRegistered ? (
                <>
                  <CheckCircle2 className="mt-0.5 h-3.5 w-3.5 shrink-0 text-[#7ba486]" />
                  <span className="text-[#8d97a2]">
                    Registered globally with Windows. Works while Anchor is
                    unfocused regardless of Num Lock state.
                  </span>
                </>
              ) : (
                <>
                  <AlertTriangle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-[#c99b5b]" />
                  <span className="text-[#c9b08a]">
                    {state.shortcutError ||
                      "Global shortcut is unavailable on this system."}
                  </span>
                </>
              )}
            </div>
          </section>

          {/* Status & last detected key summary */}
          <section className="rounded-lg border border-[#282d34] bg-[#181b1f] p-6">
            <div className="text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase">
              Capture Status
            </div>
            <h2 className="mt-1 text-base font-semibold text-[#f1f3f5]">
              Engine &amp; key monitor
            </h2>

            <dl className="mt-4 divide-y divide-[#252a31] text-sm">
              <div className="flex items-center justify-between py-2.5">
                <dt className="text-[#8a939e]">Num Lock</dt>
                <dd
                  className={`font-medium ${
                    state.numLockOn ? "text-[#c8cfd7]" : "text-[#9fc3a8]"
                  }`}
                >
                  {state.numLockOn ? "ON" : "OFF"}
                </dd>
              </div>
              <div className="flex items-center justify-between py-2.5">
                <dt className="text-[#8a939e]">Capture Mode</dt>
                <dd
                  className={`font-medium ${
                    state.captureEnabled ? "text-[#9fc3a8]" : "text-[#c8cfd7]"
                  }`}
                >
                  {state.captureEnabled ? "ACTIVE" : "INACTIVE"}
                </dd>
              </div>
              <div className="flex items-center justify-between py-2.5">
                <dt className="text-[#8a939e]">Capture Ready</dt>
                <dd
                  className={`font-semibold ${
                    state.captureReady ? "text-[#9fc3a8]" : "text-[#98a0aa]"
                  }`}
                >
                  {state.captureReady ? "YES" : "NO"}
                </dd>
              </div>
              <div className="flex items-center justify-between py-2.5">
                <dt className="text-[#8a939e]">Keyboard Hook</dt>
                <dd
                  className={`font-medium ${
                    state.hookRunning ? "text-[#c8cfd7]" : "text-[#c99b5b]"
                  }`}
                >
                  {state.hookRunning ? "Running" : "Stopped"}
                </dd>
              </div>
              <div className="flex items-center justify-between py-2.5">
                <dt className="text-[#8a939e]">Last Detected Key</dt>
                <dd className="font-medium text-[#e6e8eb]">
                  {state.lastKeyLabel ? (
                    <kbd className="rounded border border-[#363d46] bg-[#20242a] px-2 py-0.5 text-xs font-semibold text-[#e6e8eb]">
                      {state.lastKeyLabel}
                    </kbd>
                  ) : (
                    <span className="text-[#6f7883]">None yet</span>
                  )}
                </dd>
              </div>
              <div className="flex items-center justify-between py-2.5">
                <dt className="text-[#8a939e]">Last Event Type</dt>
                <dd className="font-mono text-xs font-medium text-[#c8cfd7]">
                  {state.lastEventType || "—"}
                </dd>
              </div>
              <div className="flex items-center justify-between py-2.5">
                <dt className="text-[#8a939e]">Active Profile</dt>
                <dd className="font-medium text-[#e6e8eb]">
                  {activeProfile?.name ?? "Default"}
                </dd>
              </div>
            </dl>
          </section>
        </div>
      </div>
    </div>
  );
}
