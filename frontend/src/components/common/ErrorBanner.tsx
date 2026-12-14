import { AlertCircle, X } from "lucide-react";

interface ErrorBannerProps {
  message: string;
  onDismiss: () => void;
}

export function ErrorBanner({ message, onDismiss }: ErrorBannerProps) {
  return (
    <div
      role="alert"
      className="mb-5 flex items-center justify-between gap-3 rounded-lg border border-[#5c3030] bg-[#2a1919] px-4 py-3 text-sm text-[#f3c6c6]"
    >
      <div className="flex items-center gap-2.5">
        <AlertCircle className="h-4 w-4 shrink-0 text-[#d97777]" />
        <span>{message}</span>
      </div>
      <button
        type="button"
        onClick={onDismiss}
        aria-label="Dismiss error"
        className="rounded p-1 text-[#d9a3a3] hover:bg-[#3a2222] hover:text-white"
      >
        <X className="h-4 w-4" />
      </button>
    </div>
  );
}
