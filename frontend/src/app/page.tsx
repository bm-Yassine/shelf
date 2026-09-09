"use client";

import { useCallback, useEffect, useState } from "react";
import { api, type Category, type Item, type ItemQuery } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { ItemCard } from "@/components/ItemCard";
import { WakingNotice } from "@/components/WakingNotice";

export default function BrowsePage() {
  const { me } = useAuth();
  const [items, setItems] = useState<Item[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [sellers, setSellers] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);

  const [query, setQuery] = useState("");
  const [filters, setFilters] = useState<ItemQuery>({ shelf: "", category: "", seller: "" });
  const [hideMine, setHideMine] = useState(false);

  useEffect(() => {
    void api.categories().then(setCategories).catch(() => {});
    void api.sellers().then(setSellers).catch(() => {});
  }, []);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setItems(await api.items({ ...filters, q: query, others: hideMine }));
    } catch {
      setItems([]);
    } finally {
      setLoading(false);
    }
  }, [filters, query, hideMine]);

  useEffect(() => {
    const timer = setTimeout(() => void load(), 200); // debounce typing
    return () => clearTimeout(timer);
  }, [load]);

  const activeFilters =
    Boolean(query) || Boolean(filters.seller) || Boolean(filters.category) || Boolean(filters.shelf) || hideMine;

  return (
    <div>
      <WakingNotice loading={loading} />

      <section className="mb-8">
        <h1 className="serif text-3xl font-bold">Find your next trade</h1>
        <p className="mt-1 muted">
          Books, cards, vinyl, toys, consoles — list what you can part with, swap it for what you
          can&apos;t stop thinking about.
        </p>
      </section>

      <p
        className="mb-6 rounded-lg px-4 py-2.5 text-sm muted"
        style={{ backgroundColor: "var(--green-soft)", border: "1px dashed var(--line)" }}
      >
        Listings marked <span className="chip demo-chip">demo</span> are generated sample data,
        added to fill the site while it&apos;s being tested. Anything you list yourself is real.
      </p>

      <section className="card mb-6 p-4">
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div className="lg:col-span-2">
            <label className="label" htmlFor="q">
              Search
            </label>
            <input
              id="q"
              className="input"
              placeholder="dune, charizard, game boy…"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>

          <div>
            <label className="label" htmlFor="category">
              Type
            </label>
            <select
              id="category"
              className="input"
              value={filters.category ?? ""}
              onChange={(e) =>
                setFilters((f) => ({ ...f, category: e.target.value ? Number(e.target.value) : "" }))
              }
            >
              <option value="">All types</option>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.emoji} {c.name}
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="label" htmlFor="seller">
              Collector
            </label>
            <select
              id="seller"
              className="input"
              value={filters.seller ?? ""}
              onChange={(e) => setFilters((f) => ({ ...f, seller: e.target.value }))}
            >
              <option value="">Everyone</option>
              {sellers.map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </select>
          </div>
        </div>

        <div className="mt-3 flex flex-wrap items-center gap-2">
          {(
            [
              { value: "", label: "Everything" },
              { value: "offer", label: "On offer" },
              { value: "wanted", label: "Wanted" },
            ] as const
          ).map((option) => (
            <button
              key={option.value}
              onClick={() => setFilters((f) => ({ ...f, shelf: option.value }))}
              className="rounded-full px-3 py-1 text-sm transition"
              style={
                (filters.shelf ?? "") === option.value
                  ? { backgroundColor: "var(--green)", color: "#fff" }
                  : { backgroundColor: "var(--green-soft)", color: "var(--green)" }
              }
            >
              {option.label}
            </button>
          ))}

          {me && (
            <label className="ml-auto flex items-center gap-2 text-sm muted">
              <input
                type="checkbox"
                checked={hideMine}
                onChange={(e) => setHideMine(e.target.checked)}
              />
              hide my own
            </label>
          )}

          {activeFilters && (
            <button
              onClick={() => {
                setQuery("");
                setFilters({ shelf: "", category: "", seller: "" });
                setHideMine(false);
              }}
              className="btn-ghost !py-1"
            >
              clear
            </button>
          )}
        </div>
      </section>

      {loading ? (
        <p className="muted">looking through the shelves…</p>
      ) : items.length === 0 ? (
        <div className="card p-8 text-center">
          <p className="serif text-lg">Nothing here yet.</p>
          <p className="mt-1 text-sm muted">
            {activeFilters ? "Try a wider search." : "Be the first to list something."}
          </p>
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
