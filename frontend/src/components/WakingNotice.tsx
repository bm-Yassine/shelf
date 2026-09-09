"use client";

import { useEffect, useState } from "react";

// Render's free tier puts the API to sleep after 15 minutes of quiet, and waking
// it takes the best part of a minute. Rather than a permanent line on the page,
// this only turns up while a load is genuinely dragging - a quick one never sees
// it - and it can be closed for the rest of the visit.
const DELAY = 1200;
const DISMISSED = "shelf-waking-dismissed";

export function WakingNotice({ loading }: { loading: boolean }) {
  const [visible, setVisible] = useState(false);
  const [dismissed, setDismissed] = useState(false);

  useEffect(() => {
    try {
      setDismissed(sessionStorage.getItem(DISMISSED) === "true");
    } catch {
      // private browsing, or storage turned off - showing it again is harmless
    }
  }, []);

  useEffect(() => {
    if (!loading) {
      setVisible(false);
      return;
    }
    const timer = setTimeout(() => setVisible(true), DELAY);
    return () => clearTimeout(timer);
  }, [loading]);

  if (!visible || dismissed) return null;

  function close() {
    setDismissed(true);
    try {
      sessionStorage.setItem(DISMISSED, "true");
    } catch {
      // not being able to remember it is not worth failing over
    }
  }

  return (
    <aside
      role="status"
      aria-live="polite"
      className="waking-notice card fixed bottom-4 right-4 left-4 z-30 p-4 shadow-lg sm:left-auto sm:w-80"
    >
      <div className="flex items-start gap-3">
        <span className="text-lg leading-none" aria-hidden="true">
          ☕
        </span>
        <div className="flex-1">
          <p className="font-semibold">Waking the server up</p>
          <p className="mt-1 text-sm muted">
            It sleeps when nobody&apos;s around (free hosting), so this first load takes about 30
            seconds. Everything after it is quick.
          </p>
        </div>
        <button
          onClick={close}
          className="btn-ghost !px-2 !py-0.5 text-sm"
          aria-label="Dismiss this message"
        >
          ✕
        </button>
      </div>
    </aside>
  );
}
