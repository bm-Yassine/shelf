"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, ApiError, type Category, type Item } from "@/lib/api";

// Shared by "list an item" and "edit item".
export function ItemForm({ existing }: { existing?: Item }) {
  const router = useRouter();
  const [categories, setCategories] = useState<Category[]>([]);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const [form, setForm] = useState({
    categoryId: existing?.category.id ?? 0,
    title: existing?.title ?? "",
    description: existing?.description ?? "",
    condition: existing?.condition ?? "good",
    shelf: existing?.shelf ?? "offer",
    tags: existing?.tags.join(", ") ?? "",
  });

  useEffect(() => {
    void api
      .categories()
      .then((list) => {
        setCategories(list);
        setForm((f) => ({ ...f, categoryId: f.categoryId || list[0]?.id || 0 }));
      })
      .catch(() => {});
  }, []);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setSaving(true);
    setError("");

    const payload = {
      categoryId: Number(form.categoryId),
      title: form.title,
      description: form.description,
      condition: form.condition,
      shelf: form.shelf,
      tags: form.tags
        .split(",")
        .map((t) => t.trim())
        .filter(Boolean),
    };

    try {
      const item = existing
        ? await api.updateItem(existing.id, payload)
        : await api.createItem(payload);
      router.push(`/items/${item.id}`);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "could not save");
      setSaving(false);
    }
  }

  return (
    <form onSubmit={submit} className="card mx-auto max-w-2xl space-y-4 p-6">
      <div>
        <label className="label" htmlFor="title">
          What is it?
        </label>
        <input
          id="title"
          className="input"
          placeholder="Dune — 1978 paperback"
          value={form.title}
          maxLength={120}
          onChange={(e) => setForm({ ...form, title: e.target.value })}
          required
        />
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div>
          <label className="label" htmlFor="category">
            Type
          </label>
          <select
            id="category"
            className="input"
            value={form.categoryId}
            onChange={(e) => setForm({ ...form, categoryId: Number(e.target.value) })}
          >
            {categories.map((c) => (
              <option key={c.id} value={c.id}>
                {c.emoji} {c.name}
              </option>
            ))}
          </select>
        </div>

        <div>
          <label className="label" htmlFor="condition">
            Condition
          </label>
          <select
            id="condition"
            className="input"
            value={form.condition}
            onChange={(e) => setForm({ ...form, condition: e.target.value as Item["condition"] })}
          >
            <option value="mint">mint</option>
            <option value="good">good</option>
            <option value="fair">fair</option>
            <option value="worn">worn</option>
          </select>
        </div>
      </div>

      <div>
        <label className="label">Is this something you have, or something you want?</label>
        <div className="flex gap-2">
          {(
            [
              { value: "offer", label: "I have it — open to trade" },
              { value: "wanted", label: "I'm looking for it" },
            ] as const
          ).map((option) => (
            <button
              type="button"
              key={option.value}
              onClick={() => setForm({ ...form, shelf: option.value })}
              className="flex-1 rounded-lg px-3 py-2 text-sm transition"
              style={
                form.shelf === option.value
                  ? { backgroundColor: "var(--green)", color: "#fff" }
                  : { backgroundColor: "var(--green-soft)", color: "var(--green)" }
              }
            >
              {option.label}
            </button>
          ))}
        </div>
      </div>

      <div>
        <label className="label" htmlFor="description">
          Details <span className="font-normal">(condition quirks, edition, story…)</span>
        </label>
        <textarea
          id="description"
          className="input"
          rows={4}
          value={form.description}
          onChange={(e) => setForm({ ...form, description: e.target.value })}
        />
      </div>

      <div>
        <label className="label" htmlFor="tags">
          Tags <span className="font-normal">(comma separated)</span>
        </label>
        <input
          id="tags"
          className="input"
          placeholder="sci-fi, first print"
          value={form.tags}
          onChange={(e) => setForm({ ...form, tags: e.target.value })}
        />
      </div>

      {error && (
        <p className="text-sm" style={{ color: "var(--plum)" }}>
          {error}
        </p>
      )}

      <div className="flex gap-2">
        <button type="submit" className="btn" disabled={saving}>
          {saving ? "saving…" : existing ? "Save changes" : "Put it on the shelf"}
        </button>
        <button type="button" onClick={() => router.back()} className="btn-ghost">
          Cancel
        </button>
      </div>
    </form>
  );
}
