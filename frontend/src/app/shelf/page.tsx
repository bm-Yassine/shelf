"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, type Item } from "@/lib/api";
import { loginHref, useAuth } from "@/lib/auth";
import { ItemCard } from "@/components/ItemCard";

export default function ShelfPage() {
  const { me, loading: authLoading } = useAuth();
  const router = useRouter();
  const [items, setItems] = useState<Item[]>([]);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    try {
      setItems(await api.items({ mine: true }));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!authLoading && !me) router.push(loginHref());
    if (me) void load();
  }, [authLoading, me, router, load]);

  if (authLoading || !me) return <p className="muted">…</p>;

  const offers = items.filter((i) => i.shelf === "offer");
  const wants = items.filter((i) => i.shelf === "wanted");

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="serif text-3xl font-bold">My shelf</h1>
          <p className="mt-1 muted">Everything you&apos;ve listed, in both directions.</p>
        </div>
        <Link href="/new" className="btn">
          + List an item
        </Link>
      </div>

      {loading ? (
        <p className="muted">loading…</p>
      ) : items.length === 0 ? (
        <div className="card p-8 text-center">
          <p className="serif text-lg">Your shelf is empty.</p>
          <p className="mt-1 text-sm muted">List something you&apos;d part with to start trading.</p>
          <Link href="/new" className="btn mt-4">
            List your first item
          </Link>
        </div>
      ) : (
        <>
          <section>
            <h2 className="serif mb-3 text-xl font-semibold">On offer ({offers.length})</h2>
            {offers.length === 0 ? (
              <p className="text-sm muted">nothing on offer yet</p>
            ) : (
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {offers.map((item) => (
                  <ItemCard key={item.id} item={item} onChange={load} />
                ))}
              </div>
            )}
          </section>

          <section>
            <h2 className="serif mb-3 text-xl font-semibold">Looking for ({wants.length})</h2>
            {wants.length === 0 ? (
              <p className="text-sm muted">nothing on the wishlist yet</p>
            ) : (
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {wants.map((item) => (
                  <ItemCard key={item.id} item={item} onChange={load} />
                ))}
              </div>
            )}
          </section>
        </>
      )}
    </div>
  );
}
