"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { loginHref, useAuth } from "@/lib/auth";
import { ItemForm } from "@/components/ItemForm";

export default function NewItemPage() {
  const { me, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!loading && !me) router.push(loginHref());
  }, [loading, me, router]);

  if (loading || !me) return <p className="muted">…</p>;

  return (
    <div>
      <h1 className="serif mb-1 text-3xl font-bold">List an item</h1>
      <p className="mb-6 muted">Put something on your shelf, or note what you&apos;re hunting for.</p>
      <ItemForm />
    </div>
  );
}
