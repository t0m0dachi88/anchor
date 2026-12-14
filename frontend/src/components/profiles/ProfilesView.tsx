import { useState, type FormEvent } from "react";
import { Check, Layers, Plus } from "lucide-react";
import type { AppState } from "../../api/anchor";

interface ProfilesViewProps {
  state: AppState;
  busy: boolean;
  onSelectProfile: (profileId: string) => void;
  onCreateProfile: (name: string) => Promise<boolean>;
}

export function ProfilesView({
  state,
  busy,
  onSelectProfile,
  onCreateProfile,
}: ProfilesViewProps) {
  const [newName, setNewName] = useState("");
  const profiles = state.profiles ?? [];

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    const trimmed = newName.trim();
    if (!trimmed) return;
    const ok = await onCreateProfile(trimmed);
    if (ok) {
      setNewName("");
    }
  };

  return (
    <div className="max-w-3xl space-y-5">
      <section className="rounded-lg border border-[#282d34] bg-[#181b1f] p-6">
        <div className="flex items-center justify-between gap-4">
          <div>
            <div className="text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase">
              Saved Configurations
            </div>
            <h2 className="mt-1 text-base font-semibold text-[#f1f3f5]">
              Profiles{" "}
              <span className="font-normal text-[#7e8792]">
                ({profiles.length})
              </span>
            </h2>
          </div>
          <span className="rounded border border-[#2e343c] bg-[#1e2228] px-2.5 py-1 text-[11px] text-[#8d96a0]">
            Stored locally in JSON
          </span>
        </div>

        <p className="mt-1.5 text-sm text-[#8a939e]">
          Select your active profile or create a new one. Automatic per-app
          profile switching is not included in Phase 1.
        </p>

        <div className="mt-5 flex flex-col gap-2.5">
          {profiles.map((profile) => {
            const isActive = profile.id === state.activeProfile;
            return (
              <button
                key={profile.id}
                type="button"
                disabled={busy}
                onClick={() => onSelectProfile(profile.id)}
                className={`flex w-full cursor-pointer items-center gap-3.5 rounded-lg border px-4 py-3.5 text-left transition-colors disabled:opacity-60 ${
                  isActive
                    ? "border-[#54755d] bg-[#1d2720]"
                    : "border-[#2b3038] bg-[#1d2126] hover:border-[#3b424c]"
                }`}
              >
                <div
                  className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-md border ${
                    isActive
                      ? "border-[#4e6d56] bg-[#243228] text-[#a7c8af]"
                      : "border-[#323841] bg-[#23282f] text-[#8a939e]"
                  }`}
                >
                  <Layers className="h-4 w-4" />
                </div>

                <div className="min-w-0 flex-1">
                  <div className="truncate text-sm font-medium text-[#f1f3f5]">
                    {profile.name}
                  </div>
                  <div className="mt-0.5 text-xs text-[#848d98]">
                    {profile.id === "default"
                      ? "Built-in default profile"
                      : "Custom profile"}
                  </div>
                </div>

                {isActive ? (
                  <span className="inline-flex items-center gap-1.5 rounded-full border border-[#4c6b54] bg-[#233227] px-2.5 py-1 text-xs font-medium text-[#b1d0b8]">
                    <Check className="h-3.5 w-3.5" />
                    Active
                  </span>
                ) : (
                  <span className="text-xs font-medium text-[#8a939e]">
                    Select
                  </span>
                )}
              </button>
            );
          })}
        </div>

        <form
          onSubmit={handleSubmit}
          className="mt-6 border-t border-[#262b32] pt-5"
        >
          <label
            htmlFor="new-profile-name"
            className="block text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase"
          >
            Create New Profile
          </label>
          <div className="mt-2 flex flex-col gap-2.5 sm:flex-row">
            <input
              id="new-profile-name"
              type="text"
              value={newName}
              maxLength={60}
              disabled={busy}
              onChange={(e) => setNewName(e.target.value)}
              placeholder="e.g. Video Editing, Streaming, Coding"
              className="flex-1 rounded-md border border-[#353b44] bg-[#20242a] px-3.5 py-2 text-sm text-[#e6e8eb] placeholder-[#68717c] outline-none focus:border-[#6a8872] disabled:opacity-50"
            />
            <button
              type="submit"
              disabled={busy || newName.trim().length === 0}
              className="inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-md border border-[#5d8267] bg-[#4a6b53] px-4 py-2 text-sm font-medium text-[#f2f6f3] transition-colors hover:bg-[#557a5f] disabled:cursor-not-allowed disabled:opacity-45"
            >
              <Plus className="h-4 w-4" />
              <span>Create profile</span>
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}
