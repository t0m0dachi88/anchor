import { Info } from "lucide-react";

interface NumpadKeySpec {
  id: string;
  label: string;
  sublabel?: string;
  spanClass?: string;
  accent?: boolean;
}

const NUMPAD_KEYS: NumpadKeySpec[] = [
  { id: "numlock", label: "Num Lock", accent: true },
  { id: "divide", label: "/" },
  { id: "multiply", label: "*" },
  { id: "subtract", label: "-" },

  { id: "7", label: "7", sublabel: "NUM 7" },
  { id: "8", label: "8", sublabel: "NUM 8" },
  { id: "9", label: "9", sublabel: "NUM 9" },
  {
    id: "add",
    label: "+",
    spanClass: "col-start-4 row-start-2 row-span-2",
    accent: true,
  },

  { id: "4", label: "4", sublabel: "NUM 4" },
  { id: "5", label: "5", sublabel: "NUM 5" },
  { id: "6", label: "6", sublabel: "NUM 6" },

  { id: "1", label: "1", sublabel: "NUM 1" },
  { id: "2", label: "2", sublabel: "NUM 2" },
  { id: "3", label: "3", sublabel: "NUM 3" },
  {
    id: "enter",
    label: "Enter",
    spanClass: "col-start-4 row-start-4 row-span-2",
    accent: true,
  },

  {
    id: "0",
    label: "0",
    sublabel: "NUM 0",
    spanClass: "col-start-1 col-span-2 row-start-5",
  },
  {
    id: "decimal",
    label: ".",
    sublabel: "DECIMAL",
    spanClass: "col-start-3 row-start-5",
  },
];

interface NumpadGridProps {
  pressedKeys: ReadonlySet<string>;
  lastKeyId: string;
  numLockOn: boolean;
  captureReady: boolean;
}

export function NumpadGrid({
  pressedKeys,
  lastKeyId,
  numLockOn,
  captureReady,
}: NumpadGridProps) {
  return (
    <section className="flex flex-col rounded-lg border border-[#282d34] bg-[#181b1f] p-6">
      <div className="mb-5 flex items-start justify-between gap-4">
        <div>
          <div className="text-[10px] font-semibold tracking-widest text-[#7c8590] uppercase">
            Layout Preview
          </div>
          <h2 className="mt-1 text-base font-semibold text-[#f1f3f5]">
            Numeric keypad
          </h2>
        </div>
        <span
          className={`rounded border px-2.5 py-1 text-[11px] font-medium ${
            captureReady
              ? "border-[#4b6b53] bg-[#1c2820] text-[#b8d4be]"
              : "border-[#30363f] bg-[#1f2329] text-[#9aa2ac]"
          }`}
        >
          {captureReady ? "Capturing · 17 keys" : "17 keys"}
        </span>
      </div>

      <div className="mx-auto my-2 w-full max-w-[440px]">
        <div className="grid grid-cols-4 grid-rows-5 gap-2.5">
          {NUMPAD_KEYS.map((key) => {
            const isPressed = pressedKeys.has(key.id);
            const isLast = !isPressed && lastKeyId === key.id;
            const isNumLock = key.id === "numlock";

            let tileStyle = key.accent
              ? "border-[#384048] border-b-2 border-b-[#2c333b] bg-[#23282e] text-[#e6e8eb]"
              : "border-[#313740] border-b-2 border-b-[#252a31] bg-[#1f2328] text-[#e6e8eb]";

            if (isPressed) {
              tileStyle =
                "border-[#739c7e] border-b border-b-[#55795e] bg-[#26382b] text-[#f2f8f3] translate-y-[1px]";
            } else if (isLast) {
              tileStyle =
                "border-[#55795e] border-b-2 border-b-[#3c5743] bg-[#202a23] text-[#e8f2ea]";
            }

            return (
              <div
                key={key.id}
                className={`flex min-h-[68px] flex-col items-center justify-center rounded-md border px-2 py-2 text-center select-none transition-colors ${tileStyle} ${
                  key.spanClass ?? ""
                }`}
              >
                <span
                  className={`font-semibold ${
                    key.label.length > 3 ? "text-xs leading-tight" : "text-base"
                  }`}
                >
                  {key.label}
                </span>
                {isNumLock ? (
                  <span className="mt-1 flex items-center gap-1 text-[9px] font-medium tracking-wider text-[#858f9a]">
                    <span
                      className={`h-1.5 w-1.5 rounded-full ${
                        numLockOn ? "bg-[#c8cfd7]" : "bg-[#555e68]"
                      }`}
                    />
                    {numLockOn ? "ON" : "OFF"}
                  </span>
                ) : (
                  key.sublabel && (
                    <span className="mt-1 text-[9px] font-medium tracking-wider text-[#747e89]">
                      {key.sublabel}
                    </span>
                  )
                )}
              </div>
            );
          })}
        </div>
      </div>

      <div className="mt-6 flex items-center gap-2 border-t border-[#262b32] pt-4 text-xs text-[#88919b]">
        <Info className="h-3.5 w-3.5 shrink-0 text-[#6e7782]" />
        <span>
          Numpad events are captured only when Num Lock is OFF and Capture Mode
          is ACTIVE. Action bindings are coming in Phase 3.
        </span>
      </div>
    </section>
  );
}
