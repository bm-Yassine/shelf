// Typed client for the Go API. Every call sends the session cookie.
//
// Requests go to /api on this same origin; next.config.ts proxies them to the
// Go server (API_ORIGIN). Same-origin means the cookie is first-party, so no
// CORS and nothing for a browser's third-party-cookie policy to block.
const BASE = "";

export type User = {
  id: number;
  name: string;
  bio: string;
  createdAt: string;
};

export type Category = {
  id: number;
  name: string;
  emoji: string;
};

export type Item = {
  id: number;
  ownerId: number;
  ownerName: string;
  category: Category;
  title: string;
  description: string;
  condition: "mint" | "good" | "fair" | "worn";
  shelf: "offer" | "wanted";
  traded: boolean;
  tags: string[];
  createdAt: string;
  saved: boolean;
};

export type Contact = {
  name: string;
  email: string;
  phone: string;
};

export type Trade = {
  id: number;
  proposerId: number;
  proposerName: string;
  receiverId: number;
  receiverName: string;
  offeredItem: Item;
  wantedItem: Item;
  message: string;
  status: "pending" | "accepted" | "declined" | "cancelled";
  createdAt: string;
  respondedAt?: string;
  contact?: Contact;
};

export type Collector = {
  name: string;
  matches: number;
  samples: string[];
};

// What /api/ask answers with. `source` is "claude" when the assistant ran and
// "keywords" when it fell back to a plain search.
export type AskResult = {
  answer: string;
  items: Item[];
  collectors: Collector[];
  interpreted: {
    query?: string;
    category?: string;
    shelf?: "offer" | "wanted";
    condition?: string;
    tag?: string;
  };
  source: "claude" | "keywords";
};

export type Me = {
  user: User;
  email: string;
  phone: string;
};

// /api/me answers 200 either way: a user, or null when browsing logged out.
export type MeResponse = Me | { user: null };

export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const res = await fetch(BASE + path, {
    ...options,
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      ...(options.headers ?? {}),
    },
  });

  const text = await res.text();
  const data = text ? JSON.parse(text) : null;

  if (!res.ok) {
    throw new ApiError(data?.error ?? "something went wrong", res.status);
  }
  return data as T;
}

export type ItemQuery = {
  q?: string;
  seller?: string;
  category?: number | "";
  shelf?: "offer" | "wanted" | "";
  condition?: string;
  tag?: string;
  others?: boolean;
  mine?: boolean;
};

function toQueryString(query: ItemQuery): string {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === "" || value === false) continue;
    params.set(key, String(value));
  }
  const s = params.toString();
  return s ? `?${s}` : "";
}

export const api = {
  // auth
  me: () => request<MeResponse>("/api/me"),
  login: (name: string, password: string) =>
    request<Me>("/api/login", { method: "POST", body: JSON.stringify({ name, password }) }),
  register: (body: { name: string; password: string; email: string; phone: string }) =>
    request<Me>("/api/register", { method: "POST", body: JSON.stringify(body) }),
  logout: () => request<{ status: string }>("/api/logout", { method: "POST" }),
  updateProfile: (body: { email: string; phone: string; bio: string }) =>
    request<Me>("/api/me", { method: "PATCH", body: JSON.stringify(body) }),

  // the assistant
  ask: (question: string) =>
    request<AskResult>("/api/ask", { method: "POST", body: JSON.stringify({ question }) }),

  // catalog
  items: (query: ItemQuery = {}) => request<Item[]>(`/api/items${toQueryString(query)}`),
  item: (id: number) => request<Item>(`/api/items/${id}`),
  createItem: (body: {
    categoryId: number;
    title: string;
    description: string;
    condition: string;
    shelf: string;
    tags: string[];
  }) => request<Item>("/api/items", { method: "POST", body: JSON.stringify(body) }),
  updateItem: (
    id: number,
    body: {
      categoryId: number;
      title: string;
      description: string;
      condition: string;
      shelf: string;
      tags: string[];
    },
  ) => request<Item>(`/api/items/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
  deleteItem: (id: number) => request<{ status: string }>(`/api/items/${id}`, { method: "DELETE" }),
  categories: () => request<Category[]>("/api/categories"),
  sellers: () => request<string[]>("/api/sellers"),

  // saved
  saved: () => request<Item[]>("/api/saved"),
  save: (id: number) => request<{ saved: boolean }>(`/api/items/${id}/saved`, { method: "PUT" }),
  unsave: (id: number) =>
    request<{ saved: boolean }>(`/api/items/${id}/saved`, { method: "DELETE" }),

  // people
  profile: (name: string) =>
    request<{ user: User; offers: Item[]; wants: Item[] }>(`/api/users/${encodeURIComponent(name)}`),

  // trades
  trades: () => request<Trade[]>("/api/trades"),
  trade: (id: number) => request<Trade>(`/api/trades/${id}`),
  proposeTrade: (body: { offeredItemId: number; wantedItemId: number; message: string }) =>
    request<Trade>("/api/trades", { method: "POST", body: JSON.stringify(body) }),
  respondToTrade: (id: number, action: "accept" | "decline" | "cancel") =>
    request<Trade>(`/api/trades/${id}/${action}`, { method: "POST" }),
};
