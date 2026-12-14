import { Events } from "@wailsio/runtime";
import * as AnchorService from "../../bindings/changeme/internal/app/anchorservice";
import type { AppState } from "../../bindings/changeme/internal/app/models";
import type { DetectedKeyEvent } from "../../bindings/changeme/internal/capture/models";
import type { Profile } from "../../bindings/changeme/internal/config/models";
import { AnchorKey, AnchorState } from "../../bindings/events";

export type { AppState, DetectedKeyEvent, Profile };

export function normalizeState(state: AppState): AppState {
  return {
    ...state,
    profiles: state.profiles ?? [],
  };
}

export async function getState(): Promise<AppState> {
  return normalizeState(await AnchorService.GetState());
}

export async function toggleCapture(): Promise<AppState> {
  return normalizeState(await AnchorService.ToggleCapture());
}

export async function createProfile(name: string): Promise<AppState> {
  return normalizeState(await AnchorService.CreateProfile(name));
}

export async function selectProfile(id: string): Promise<AppState> {
  return normalizeState(await AnchorService.SelectProfile(id));
}

export async function setStartWithWindows(enabled: boolean): Promise<AppState> {
  return normalizeState(await AnchorService.SetStartWithWindows(enabled));
}

export function subscribeToState(
  listener: (state: AppState) => void,
): () => void {
  return Events.On(AnchorState, (event) => {
    if (event.data) {
      listener(normalizeState(event.data));
    }
  });
}

export function subscribeToKeyEvents(
  listener: (event: DetectedKeyEvent) => void,
): () => void {
  return Events.On(AnchorKey, (event) => {
    if (event.data) {
      listener(event.data);
    }
  });
}

export function formatBackendError(err: unknown): string {
  if (err instanceof Error && err.message) {
    return err.message;
  }
  if (typeof err === "string" && err.trim().length > 0) {
    return err;
  }
  return "An unexpected error occurred while communicating with the Anchor backend.";
}
