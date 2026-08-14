"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { api, type Item, type User } from "@/lib/api";
import { ItemCard } from "@/components/ItemCard";

export default function ProfilePage() {
  const params = useParams<{ name: string }>();
  const [data, setData] = useState<{ user: User; offers: Item[]; wants: Item[] } | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    void api
      .profile(params.name)
      .then(setData)
      .catch(() => setData(null))
      .finally(() => setLoading(false));
  }, [params.name]);

  if (loading) return <p className="muted">loading…</p>;
  if (!data) return <p className="muted">no such collector</p>;

  return (
    <div className="space-y-8">
      <header className="card p-6">
        <h1 className="serif text-3xl font-bold">{data.user.name}</h1>
        {data.user.bio && <p className="mt-2">{data.user.bio}</p>}
        <p className="mt-2 text-xs muted">
          collecting here since {data.user.createdAt.slice(0, 10)} · contact details are shared once
          a trade is accepted
        </p>
      </header>

      <section>
        <h2 className="serif mb-3 text-xl font-semibold">On offer ({data.offers.length})</h2>
        {data.offers.length === 0 ? (
          <p className="text-sm muted">nothing on offer right now</p>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {data.offers.map((item) => (
              <ItemCard key={item.id} item={item} />
            ))}
          </div>
        )}
      </section>

      <section>
        <h2 className="serif mb-3 text-xl font-semibold">Looking for ({data.wants.length})</h2>
        {data.wants.length === 0 ? (
          <p className="text-sm muted">nothing on the wishlist</p>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {data.wants.map((item) => (
              <ItemCard key={item.id} item={item} />
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
