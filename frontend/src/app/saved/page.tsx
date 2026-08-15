"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, type Item } from "@/lib/api";
import { loginHref, useAuth } from "@/lib/auth";
import { ItemCard } from "@/components/ItemCard";

export default function SavedPage() {
  const { me, loading: authLoading } = useAuth();
  const router = useRouter();
  const [items, setItems] = useState<Item[]>([]);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    try {
      setItems(await api.saved());
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!authLoading && !me) router.push(loginHref());
    if (me) void load();
  }, [authLoading, me, router, load]);

  if (authLoading || !me) return <p className="muted">…</p>;

  return (
    <div>
      <h1 className="serif text-3xl font-bold">Saved</h1>
      <p className="mb-6 mt-1 muted">Things you liked and might want to trade for.</p>

      {loading ? (
        <p className="muted">loading…</p>
      ) : items.length === 0 ? (
        <div className="card p-8 text-center">
          <p className="serif text-lg">Nothing saved yet.</p>
          <p className="mt-1 text-sm muted">Tap ♡ on anything that catches your eye.</p>
          <Link href="/" className="btn mt-4">
            Browse the shelves
          </Link>
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {items.map((item) => (
            <ItemCard key={item.id} item={item} onChange={load} />
          ))}
        </div>
      )}
    </div>
  );
}
