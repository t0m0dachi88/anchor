# Anchor — Phase 2 Manual Test Plan (Windows Hardware)

Run `wails3 dev` from the repository root and keep Notepad (or another text editor) open alongside Anchor so you can confirm whether keystrokes pass through or are intercepted.

## Verification Checklist

| # | Scenario | Steps | Expected Result |
| --- | --- | --- | --- |
| 1 | **Initial Launch State** | Launch Anchor via `wails3 dev`. | `Capture Mode` is `INACTIVE`, `Capture Ready` is `NO`, `Keyboard Hook` is `Running`, and `Num Lock` matches your keyboard's actual LED state without changing it. |
| 2 | **Num Lock ON + Capture OFF** | Ensure `Num Lock` is ON and `Capture Mode` is `INACTIVE`. Focus Notepad and type on the numpad (`0–9`, `.`, `/`, `*`, `-`, `+`, `Enter`). | All numpad keys type normally into Notepad. `Capture Ready` is `NO` and no keys are intercepted by Anchor. |
| 3 | **Num Lock ON + Capture ON** | Keep `Num Lock` ON. Toggle `Capture Mode` to `ACTIVE`. Focus Notepad and type on the numpad. | All numpad keys still type normally into Notepad. `Capture Ready` remains `NO` and Anchor does not intercept events. |
| 4 | **Num Lock OFF + Capture OFF** | Turn `Num Lock` OFF and set `Capture Mode` to `INACTIVE`. Focus Notepad and press numpad `4`/`6`/`8`/`2` (arrows), `7`/`1` (Home/End), `0` (Insert), `.` (Delete). | Normal Windows Num Lock OFF navigation works in Notepad. `Num Lock` shows `OFF`, `Capture Ready` is `NO`. |
| 5 | **Num Lock OFF + Capture ON** | Keep `Num Lock` OFF and enable `Capture Mode` (`ACTIVE`). Focus Notepad and press every numpad key (`0–9`, `.`, `/`, `*`, `-`, `+`, `Numpad Enter`). | `Capture Ready` is `YES`. No characters/navigation leak into Notepad. Anchor highlights each key tile on press (`KEY_DOWN`), clears on release (`KEY_UP`), and updates `Last Detected Key` and `Last Event Type`. Holding a key does not spam duplicate `KEY_DOWN` events. |
| 6 | **Turn Num Lock ON while Capture Active** | With `Capture Ready: YES`, press physical `Num Lock`. Immediately type on the numpad in Notepad. | `Num Lock` toggles ON normally (never swallowed), UI updates immediately to `Num Lock: ON` and `Capture Ready: NO`, and numpad typing immediately resumes in Notepad. |
| 7 | **Turn Num Lock OFF while Capture Active** | With `Capture Mode: ACTIVE` and `Num Lock: ON`, press physical `Num Lock` to turn it OFF. Press numpad keys. | UI updates immediately to `Num Lock: OFF` and `Capture Ready: YES`, and numpad keys are intercepted again. |
| 8 | **Toggle Capture OFF while Num Lock OFF** | With `Capture Ready: YES`, turn `Capture Mode` OFF (via UI toggle or `Ctrl + Shift + Space`). Press numpad keys in Notepad. | `Capture Ready` immediately becomes `NO` and normal Num Lock OFF navigation immediately resumes in Notepad. |
| 9 | **Top-Row Number Keys** | With `Capture Ready: YES`, focus Notepad and press top-row `0–9`, `-`, `=`, `/`, and main `Enter`. | Every top-row and main-keyboard key types normally in Notepad and is never intercepted by Anchor. |
| 10 | **Main Keyboard Navigation Keys** | With `Capture Ready: YES`, focus Notepad and press dedicated `Insert`, `Delete`, `Home`, `End`, `Page Up`, `Page Down`, and dedicated `Up`/`Down`/`Left`/`Right` arrow keys. | All dedicated navigation keys behave normally in Notepad and are never misidentified as numpad keys. |
| 11 | **Global Shortcut While Unfocused** | Focus Notepad (Anchor unfocused). Press `Ctrl + Shift + Space` once with Num Lock ON, and again with Num Lock OFF. Also try holding the shortcut briefly. | `Capture Mode` toggles cleanly once per press (no repeat flicker) regardless of Num Lock state, and `Capture Ready` updates immediately. |
| 12 | **Clean Shutdown & Unhook** | With `Capture Ready: YES`, close the Anchor window. Press numpad keys in Notepad. | Anchor exits cleanly, `WH_KEYBOARD_LL` is removed, and all numpad keys immediately behave normally in Windows with no stuck keys or lag. |
