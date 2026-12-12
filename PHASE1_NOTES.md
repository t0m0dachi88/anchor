# Anchor Phase 1 implementation notes

## Changes
- `main.go`: preserves the Wails v3 app and existing greeting service; registers `AnchorService`, renames the window and app, removes demo timer.
- `service.go`: backend state, default/custom profiles, JSON persistence in user config directory, capture state and startup integration API.
- `shortcut_windows.go`: Windows `RegisterHotKey` for Ctrl+Shift+Space with `MOD_NOREPEAT`, message loop, and per-user Startup-folder `.cmd` registration.
- `thread_windows.go`: locks Windows message loop to its OS thread.
- `shortcut_other.go`: explicit unsupported platform behavior.
- `frontend/src/App.tsx`: dashboard, numpad, profile selection/creation, settings, backend calls and errors.
- `frontend/src/anchor.css`: dark responsive desktop design without gradients or glass effects.
- `frontend/src/main.tsx`: simplified existing React entry point.

## Limitations
- Capture mode is a state toggle only. No numpad interception or actions.
- Shortcut is fixed to Ctrl+Shift+Space for now; configuration architecture holds its label, but editing is not available.
- Launch behavior is normal only; alternative modes are not implemented.
- Uses CSS and Unicode navigation symbols because Tailwind and Lucide dependencies could not be fetched in this offline environment.
- Wails bindings need regeneration with `wails3 generate bindings` on a Windows development machine. Existing bindings are preserved.
- Existing `bin/anchor.exe` is the original binary, not a rebuilt Phase 1 binary.

## Validation
- TypeScript `tsc --noEmit`: passed.
- Frontend build: blocked because uploaded node_modules only contain Windows Rolldown native binding; Linux binding cannot be downloaded offline.
- Go formatting: passed.
- Go tests: blocked because Go 1.26.0 required by project is not available here and network is disabled.
- `wails3 dev`: cannot run in Linux environment without Wails CLI and Windows GUI.

## Windows verification steps
1. Run `npm install` inside `frontend` (to obtain platform dependencies).
2. Install Wails v3 CLI and Go 1.26 as specified by the original project.
3. Run `wails3 generate bindings` and `wails3 dev` from the repository root.
4. Verify shortcut works while the window is unfocused, toggles only once per key press, and does not intercept numpad input.
5. Verify profile persistence after restart and Windows startup checkbox behavior.
