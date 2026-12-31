"use client";

import { useEffect, useRef, useState } from "react";

type State = "idle" | "copied" | "selected";

const SAYS: Record<State, string> = {
  idle: "",
  copied: "Copied",
  selected: "Copying was blocked. The command is selected.",
};

// Copies the text of the element with the id `from`. If the browser refuses,
// it selects that text instead, so the reader can copy it with the keyboard.
export function CopyButton({ from, name }: { from: string; name: string }) {
  const [state, setState] = useState<State>("idle");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  useEffect(() => () => clearTimeout(timer.current), []);

  const copy = async () => {
    const source = document.getElementById(from);
    if (!source) return;
    let next: State = "copied";
    try {
      await navigator.clipboard.writeText(source.textContent ?? "");
    } catch {
      window.getSelection()?.selectAllChildren(source);
      next = "selected";
    }
    setState(next);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setState("idle"), 2000);
  };

  return (
    <>
      <button
        type="button"
        onClick={copy}
        aria-label={`Copy ${name}`}
        className="copy font-mono text-sm h-10 w-24 border border-edge rounded-sm text-foreground hover:border-foreground active:bg-rule transition-colors"
      >
        {state === "idle" && "Copy"}
        {state === "copied" && (
          <>
            Copied<span className="text-accent">.</span>
          </>
        )}
        {state === "selected" && "Selected"}
      </button>
      <span role="status" className="sr-only">
        {SAYS[state]}
      </span>
    </>
  );
}
