"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { api, type Item } from "@/lib/api";
import { loginHref, useAuth } from "@/lib/auth";
import { isDemo, withoutNotice } from "@/lib/demo";

const conditionLabel: Record<Item["condition"], string> = {
  mint: "mint",
  good: "good",
  fair: "fair",
  worn: "worn",
};

export function ItemCard({ item, onChange }: { item: Item; onChange?: () => void }) {
  const { me } = useAuth();
  const router = useRouter();
  const [saved, setSaved] = useState(item.saved);
  const [busy, setBusy] = useState(false);

  const isMine = me?.user.id === item.ownerId;

  async function toggleSave(e: React.MouseEvent) {
    e.preventDefault();
    // browsing logged out is fine - acting isn't, so go log in and come back
    if (!me) {
      router.push(loginHref());
      return;
    }
    if (busy) return;
    setBusy(true);
    try {
      if (saved) {
        await api.unsave(item.id);
        setSaved(false);
      } else {
        await api.save(item.id);
        setSaved(true);
      }
      onChange?.();
    } finally {
      setBusy(false);
    }
  }

  return (
    <Link href={`/items/${item.id}`} className="card block p-4 transition hover:-translate-y-0.5">
      <div className="mb-2 flex items-start justify-between gap-2">
        <span className="chip">
          {item.category.emoji} {item.category.name}
        </span>
        <div className="flex items-center gap-1">
          {isDemo(item) && (
            <span className="chip demo-chip" title="Generated sample listing — not a real item">
              demo
            </span>
          )}
          {item.shelf === "wanted" && <span className="chip">looking for</span>}
          {item.traded && <span className="chip">traded</span>}
          {!isMine && (
            <button
              onClick={toggleSave}
              disabled={busy}
              aria-label={saved ? "Remove from saved" : "Save item"}
              title={me ? undefined : "Log in to save this"}
              className="rounded-full px-2 py-1 text-lg leading-none transition"
              style={{ color: saved ? "var(--plum)" : "var(--muted)" }}
            >
              {saved ? "♥" : "♡"}
            </button>
          )}
        </div>
      </div>

      <h3 className="serif text-lg font-semibold leading-snug">{item.title}</h3>

      {item.description && (
        <p className="mt-1 line-clamp-2 text-sm muted">{withoutNotice(item.description)}</p>
      )}

      <div className="mt-3 flex flex-wrap items-center gap-2 text-xs muted">
        <span>by {item.ownerName}</span>
        <span>·</span>
        <span>{conditionLabel[item.condition]}</span>
        {item.tags.slice(0, 2).map((tag) => (
          <span key={tag} className="chip">
            #{tag}
          </span>
        ))}
      </div>
    </Link>
  );
}
