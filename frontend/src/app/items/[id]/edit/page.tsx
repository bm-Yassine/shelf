"use client";

import { useParams, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { api, type Item } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { ItemForm } from "@/components/ItemForm";

export default function EditItemPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const { me, loading: authLoading } = useAuth();
  const [item, setItem] = useState<Item | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    void api
      .item(Number(params.id))
      .then(setItem)
      .catch(() => setItem(null))
      .finally(() => setLoading(false));
  }, [params.id]);

  useEffect(() => {
    // only the owner may edit
    if (!loading && !authLoading && item && me && item.ownerId !== me.user.id) {
      router.push(`/items/${item.id}`);
    }
  }, [loading, authLoading, item, me, router]);

  if (loading || authLoading) return <p className="muted">loading…</p>;
  if (!item) return <p className="muted">not found</p>;

  return (
    <div>
      <h1 className="serif mb-6 text-3xl font-bold">Edit listing</h1>
      <ItemForm existing={item} />
    </div>
  );
}
