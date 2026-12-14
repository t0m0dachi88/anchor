import { useCallback, useEffect, useState } from "react";
import {
  createProfile,
  formatBackendError,
  getState,
  selectProfile,
  setStartWithWindows,
  subscribeToKeyEvents,
  subscribeToState,
  toggleCapture,
  type AppState,
} from "./api/anchor";
import { ErrorBanner } from "./components/common/ErrorBanner";
import { DashboardView } from "./components/dashboard/DashboardView";
import { Header } from "./components/layout/Header";
import { Sidebar } from "./components/layout/Sidebar";
import { ProfilesView } from "./components/profiles/ProfilesView";
import { SettingsView } from "./components/settings/SettingsView";
import type { NavPage } from "./types/navigation";

const PAGE_META: Record<NavPage, { title: string; subtitle: string }> = {
  dashboard: {
    title: "Dashboard",
    subtitle: "Your keyboard. Your control.",
  },
  profiles: {
    title: "Profiles",
    subtitle: "Organize and switch your numpad configurations.",
  },
  settings: {
    title: "Settings",
    subtitle: "Configure startup, shortcut status, and appearance.",
  },
};

export default function App() {
  const [state, setState] = useState<AppState | null>(null);
  const [pressedKeys, setPressedKeys] = useState<Set<string>>(() => new Set());
  const [page, setPage] = useState<NavPage>("dashboard");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;

    const loadInitialState = async () => {
      try {
        const next = await getState();
        if (active) {
          setState(next);
        }
      } catch (err) {
        if (active) {
          setError(formatBackendError(err));
        }
      }
    };

    void loadInitialState();

    const unsubscribeState = subscribeToState((next) => {
      if (!active) return;
      setState(next);
      if (!next.captureReady) {
        setPressedKeys((prev) => (prev.size === 0 ? prev : new Set()));
      }
    });

    const unsubscribeKeys = subscribeToKeyEvents((ev) => {
      if (!active) return;
      setPressedKeys((prev) => {
        const next = new Set(prev);
        if (ev.eventType === "KEY_DOWN") {
          next.add(ev.keyId);
        } else if (ev.eventType === "KEY_UP") {
          next.delete(ev.keyId);
        }
        return next;
      });
    });

    return () => {
      active = false;
      unsubscribeState();
      unsubscribeKeys();
    };
  }, []);

  const runMutation = useCallback(
    async (fn: () => Promise<AppState>): Promise<boolean> => {
      setBusy(true);
      setError(null);
      try {
        const next = await fn();
        setState(next);
        return true;
      } catch (err) {
        setError(formatBackendError(err));
        return false;
      } finally {
        setBusy(false);
      }
    },
    [],
  );

  const handleToggleCapture = useCallback(() => {
    void runMutation(() => toggleCapture());
  }, [runMutation]);

  const handleSelectProfile = useCallback(
    (profileId: string) => {
      void runMutation(() => selectProfile(profileId));
    },
    [runMutation],
  );

  const handleCreateProfile = useCallback(
    (name: string) => runMutation(() => createProfile(name)),
    [runMutation],
  );

  const handleToggleStartWithWindows = useCallback(
    (enabled: boolean) => {
      void runMutation(() => setStartWithWindows(enabled));
    },
    [runMutation],
  );

  const profiles = state?.profiles ?? [];
  const activeProfile = profiles.find((p) => p.id === state?.activeProfile);
  const meta = PAGE_META[page];

  return (
    <div className="flex h-screen w-screen overflow-hidden bg-[#111315] text-[#e6e8eb]">
      <Sidebar activePage={page} onSelectPage={setPage} />

      <div className="flex min-w-0 flex-1 flex-col">
        <Header
          activePage={page}
          numLockOn={state?.numLockOn ?? false}
          captureEnabled={state?.captureEnabled ?? false}
          captureReady={state?.captureReady ?? false}
        />

        <main className="flex-1 overflow-y-auto px-8 py-7">
          <div className="mx-auto max-w-6xl">
            <div className="mb-6">
              <h1 className="text-2xl font-semibold tracking-tight text-[#f3f5f7]">
                {meta.title}
              </h1>
              <p className="mt-1 text-sm text-[#8a939e]">{meta.subtitle}</p>
            </div>

            {error && (
              <ErrorBanner message={error} onDismiss={() => setError(null)} />
            )}

            {!state ? (
              <div className="rounded-lg border border-[#282d34] bg-[#181b1f] p-6 text-sm text-[#8a939e]">
                Connecting to Anchor backend…
              </div>
            ) : page === "dashboard" ? (
              <DashboardView
                state={state}
                activeProfile={activeProfile}
                pressedKeys={pressedKeys}
                busy={busy}
                onSelectProfile={handleSelectProfile}
                onToggleCapture={handleToggleCapture}
              />
            ) : page === "profiles" ? (
              <ProfilesView
                state={state}
                busy={busy}
                onSelectProfile={handleSelectProfile}
                onCreateProfile={handleCreateProfile}
              />
            ) : (
              <SettingsView
                state={state}
                busy={busy}
                onToggleStartWithWindows={handleToggleStartWithWindows}
              />
            )}
          </div>
        </main>
      </div>
    </div>
  );
}
