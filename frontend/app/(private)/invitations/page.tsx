"use client";

import { useEffect, useState } from "react";
import { Check, Clock3, X } from "lucide-react";
import { Avatar } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, Skeleton } from "@/components/ui/card";
import { api } from "@/services/api";
import { useAuth } from "@/hooks/useAuth";
import type { Invitation } from "@/types/api";

export default function InvitationsPage() {
  const { user } = useAuth();
  const [incoming, setIncoming] = useState<Invitation[] | null>(null);
  const [outgoing, setOutgoing] = useState<Invitation[] | null>(null);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const load = () => Promise.all([api.invitationsMine(), api.invitationsOutgoing()]).then(([mine, sent]) => { setIncoming(mine); setOutgoing(sent); }).catch((err) => setError(err instanceof Error ? err.message : "Не удалось загрузить приглашения"));
  useEffect(() => { load(); }, []);

  const respond = async (id: number, status: "accepted" | "rejected" | "cancelled") => {
    setError(""); setNotice("");
    try {
      await api.respondInvitation(id, status);
      setNotice(status === "accepted" ? "Приглашение принято, состав проекта обновлён." : status === "rejected" ? "Приглашение отклонено." : "Приглашение отменено.");
      await load();
    } catch (err) { setError(err instanceof Error ? err.message : "Не удалось обновить приглашение"); }
  };

  if (!incoming || !outgoing) return <Skeleton className="h-96" />;
  const pendingMine = incoming.filter((item) => item.status === "pending");
  return <div className="grid gap-6 animate-in">
    <header><h1 className="text-2xl font-bold">Приглашения</h1><p className="mt-1 text-sm text-muted">Ответьте на приглашения в команду или проверьте отправленные.</p></header>
    {error ? <p role="alert" className="rounded-lg bg-danger/10 p-3 text-sm text-danger">{error}</p> : null}
    {notice ? <p role="status" className="rounded-lg bg-emerald-500/10 p-3 text-sm text-emerald-700">{notice}</p> : null}
    <section className="grid gap-3"><h2 className="font-bold">Входящие{pendingMine.length ? ` · ${pendingMine.length} ждут ответа` : ""}</h2>
      {incoming.length ? incoming.map((item) => <Card key={item.id} className="flex flex-col gap-4 p-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-3"><Avatar name={item.project.owner.name} src={item.project.owner.avatar_url} size={44} /><div><p className="font-bold">{item.project.title}</p><p className="text-sm text-muted">{item.project_role.name} · от {item.project.owner.name}</p><p className="mt-1 text-xs text-muted">{new Date(item.created_at).toLocaleString()}</p></div></div>
        <div className="flex items-center gap-2"><Badge tone={item.status === "accepted" ? "success" : item.status === "rejected" || item.status === "cancelled" ? "danger" : "warning"}>{statusLabel(item.status)}</Badge>{item.status === "pending" ? <><Button onClick={() => respond(item.id, "accepted")}><Check size={15} />Принять</Button><Button variant="danger" onClick={() => respond(item.id, "rejected")}><X size={15} />Отклонить</Button></> : null}</div>
      </Card>) : <Card className="p-6 text-center text-sm text-muted">Пока нет входящих приглашений.</Card>}
    </section>
    <section className="grid gap-3"><h2 className="font-bold">Отправленные</h2>
      {outgoing.length ? outgoing.map((item) => <Card key={item.id} className="flex flex-col gap-4 p-4 sm:flex-row sm:items-center sm:justify-between"><div><p className="font-bold">{item.project.title}</p><p className="text-sm text-muted">{item.project_role.name} · {item.invitee.name}</p></div><div className="flex items-center gap-2"><Badge tone={item.status === "accepted" ? "success" : item.status === "rejected" || item.status === "cancelled" ? "danger" : "warning"}>{statusLabel(item.status)}</Badge>{item.status === "pending" && item.inviter_id === user?.id ? <Button variant="secondary" onClick={() => respond(item.id, "cancelled")}><Clock3 size={15} />Отменить</Button> : null}</div></Card>) : <Card className="p-6 text-center text-sm text-muted">Вы ещё не отправляли приглашения.</Card>}
    </section>
  </div>;
}

function statusLabel(status: Invitation["status"]) { return ({ pending: "Ожидает ответа", accepted: "Принято", rejected: "Отклонено", cancelled: "Отменено" })[status]; }
