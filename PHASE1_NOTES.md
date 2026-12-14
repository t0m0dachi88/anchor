# Anchor — Phase 1 Implementation Notes

## Architecture

### Go Backend (`internal/`)
- `main.go`: Minimal Wails v3 entry point, registers `anchor:state` typed event and `AnchorService`, configures window metadata and dark charcoal background (`#111315`).
- `internal/config`: Persistent JSON configuration (`%APPDATA%\Anchor\config.json`), atomic save, default profile guarantees, and load normalization.
- `internal/hotkey`: Configurable shortcut parser (`Ctrl+Shift+Space`, etc.) and Windows `RegisterHotKey` manager with `MOD_NOREPEAT` on a dedicated OS-thread-locked message loop (no keyboard hook or input interception).
- `internal/startup`: Windows per-user `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` integration (also migrates/cleans legacy `Anchor.cmd` startup entries) and non-Windows stub.
- `internal/app`: `AnchorService` exposed through Wails v3 bindings with `ServiceStartup` / `ServiceShutdown` lifecycle hooks, profile management, capture state toggle, Windows startup toggle, and real-time `anchor:state` event emission.

### Frontend (`frontend/src/`)
- Styled with Tailwind CSS v4 (`@tailwindcss/vite`) and Lucide React icons using a restrained dark charcoal palette with subtle borders (no gradients, glassmorphism, or neon colors).
- Uses Wails-generated TypeScript bindings (`frontend/bindings/changeme/internal/app/anchorservice.ts`) and subscribes to `anchor:state` events (zero polling).
- Modular layout and view components:
  - `src/api/anchor.ts`
  - `src/components/layout/Sidebar.tsx` & `Header.tsx`
  - `src/components/dashboard/DashboardView.tsx` & `NumpadGrid.tsx`
  - `src/components/profiles/ProfilesView.tsx`
  - `src/components/settings/SettingsView.tsx`
  - `src/components/common/ErrorBanner.tsx` & `ToggleSwitch.tsx`

## Phase 1 Scope Boundaries
- Capture mode is a state toggle only; global numpad interception and action execution are intentionally excluded until Phase 2.
- Shortcut editing and alternative launch behaviors (e.g., start minimized / tray) are explicitly labeled as coming soon.
- Dark appearance only in Phase 1.
