"use client";

import { useEffect, useState } from "react";
import { Card, Skeleton } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { api } from "@/services/api";
import type { NotificationLog } from "@/types/api";

export default function NotificationHistoryPage() {
  const [items, setItems] = useState<NotificationLog[] | null>(null);
  const [error, setError] = useState("");
  useEffect(() => { api.notificationHistory().then(setItems).catch((err) => setError(err instanceof Error ? err.message : "Не удалось загрузить историю")); }, []);
  return <div className="grid gap-5 animate-in"><header><h1 className="text-2xl font-bold">История уведомлений</h1><p className="mt-1 text-sm text-muted">Статусы доставки Telegram, число попыток и ошибки.</p></header>
    {error ? <p role="alert" className="rounded-lg bg-danger/10 p-3 text-sm text-danger">{error}</p> : null}
    {!items ? <Skeleton className="h-72" /> : items.length ? <div className="grid gap-3">{items.map((item) => <Card key={item.id} className="grid gap-3 p-4 sm:grid-cols-[1fr_auto] sm:items-center"><div><p className="font-semibold">{item.text}</p><p className="mt-1 text-xs text-muted">{new Date(item.created_at).toLocaleString()} · Telegram · попыток: {item.attempts}</p>{item.error ? <p className="mt-1 text-xs text-danger">{item.error}</p> : null}</div><Badge tone={item.status === "sent" ? "success" : item.status === "failed" ? "danger" : "warning"}>{item.status === "sent" ? "Доставлено" : item.status === "failed" ? "Ошибка" : "В очереди"}</Badge></Card>)}</div> : <Card className="p-8 text-center text-sm text-muted">Пока нет отправленных уведомлений Telegram. Подключите бота в настройках.</Card>}
  </div>;
}
