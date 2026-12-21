"use client";

import { Send } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Avatar } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Card, Skeleton } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { api, WS_URL } from "@/services/api";
import type { Message, Project } from "@/types/api";
import { useAuth } from "@/hooks/useAuth";

type SocketPayload = {
  type: "message" | "error";
  message: Message | string;
};

export function ChatRoom({ projectID }: { projectID: number }) {
  const { user } = useAuth();
  const [project, setProject] = useState<Project | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [content, setContent] = useState("");
  const [status, setStatus] = useState("Подключение...");
  const [connected, setConnected] = useState(false);
  const [connectionAttempt, setConnectionAttempt] = useState(0);
  const [sendError, setSendError] = useState("");
  const [loadError, setLoadError] = useState("");
  const socketRef = useRef<WebSocket | null>(null);
  const endRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    let active = true;
    Promise.all([api.project(projectID), api.messages(projectID)]).then(([projectResult, messageResult]) => {
      if (!active) return;
      setProject(projectResult);
      setMessages(messageResult);
    }).catch(() => {
      if (active) setLoadError("Не удалось загрузить чат. Проверьте доступ к проекту и обновите страницу.");
    });
    return () => { active = false; };
  }, [projectID]);

  useEffect(() => {
    let active = true;
    let socket: WebSocket | null = null;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let retries = 0;
    const connect = () => {
      if (!active) return;
      const token = api.getAccessToken();
      if (!token) {
        setStatus("Войдите в аккаунт повторно");
        return;
      }
      setStatus("Подключение...");
      socket = new WebSocket(`${WS_URL}/projects/${projectID}`, [token]);
      socketRef.current = socket;
      socket.onopen = () => {
        if (!active) return;
        retries = 0;
        setConnected(true);
        setStatus("Online");
        setSendError("");
      };
      socket.onclose = () => {
        if (!active) return;
        setConnected(false);
        setStatus("Отключено");
        if (retries < 5) {
          const delay = Math.min(1000 * 2 ** retries, 10000);
          retries += 1;
          setStatus("Повторное подключение...");
          timer = setTimeout(connect, delay);
        }
      };
      socket.onerror = () => {
        if (active) setStatus("Ошибка соединения");
      };
      socket.onmessage = (event) => {
        if (!active) return;
        const payload = JSON.parse(event.data) as SocketPayload;
        if (payload.type === "message" && typeof payload.message !== "string") {
          const incoming = payload.message;
          setMessages((prev) => {
            if (prev.some((item) => item.id === incoming.id)) {
              return prev;
            }
            return [...prev, incoming];
          });
        }
        if (payload.type === "error" && typeof payload.message === "string") {
          setSendError(`Сообщение не отправлено: ${payload.message}`);
        }
      };
    };
    setConnected(false);
    connect();
    return () => {
      active = false;
      if (timer) clearTimeout(timer);
      socketRef.current = null;
      socket?.close();
    };
  }, [projectID, connectionAttempt]);

  useEffect(() => {
    endRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  const send = () => {
    const text = content.trim();
    if (!text || socketRef.current?.readyState !== WebSocket.OPEN) {
      return;
    }
    setSendError("");
    socketRef.current.send(JSON.stringify({ content: text }));
    setContent("");
  };

  if (loadError) {
    return <p role="alert" className="p-4 text-danger">{loadError}</p>;
  }
  if (!project) {
    return <Skeleton className="h-[620px]" />;
  }

  return (
    <Card className="grid h-[calc(100vh-150px)] min-h-[560px] grid-rows-[auto_1fr_auto] overflow-hidden">
      <div className="flex items-center justify-between border-b border-border p-4">
        <div>
          <h1 className="text-lg font-bold">{project.title}</h1>
          <p className="text-sm text-muted">{status}</p>
        </div>
        <div className="flex -space-x-2">
          {project.members.slice(0, 4).map((member) => (
            <Avatar key={member.id} name={member.user.name} src={member.user.avatar_url} size={34} />
          ))}
        </div>
      </div>
      <div className="overflow-y-auto bg-surface/40 p-4">
        <div className="mx-auto grid max-w-3xl gap-3">
          {messages.map((message) => {
            const mine = message.user_id === user?.id;
            return (
              <div key={message.id} className={`flex gap-3 ${mine ? "justify-end" : "justify-start"}`}>
                {!mine ? <Avatar name={message.user.name} src={message.user.avatar_url} size={34} /> : null}
                <div className={`max-w-[78%] rounded-lg border border-border bg-panel p-3 ${mine ? "bg-brand text-white" : ""}`}>
                  <p className={`text-xs font-semibold ${mine ? "text-white/80" : "text-muted"}`}>{message.user.name}</p>
                  <p className="mt-1 whitespace-pre-wrap text-sm leading-6">{message.content}</p>
                </div>
              </div>
            );
          })}
          {!messages.length ? <p className="py-10 text-center text-sm text-muted">Сообщений пока нет.</p> : null}
          <div ref={endRef} />
        </div>
      </div>
      <div className="border-t border-border p-4">
        {sendError ? <p role="alert" className="mb-2 text-sm text-danger">{sendError}</p> : null}
        <div className="flex gap-2">
          <Input
            value={content}
            placeholder="Напишите сообщение"
            onChange={(event) => setContent(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                event.preventDefault();
                send();
              }
            }}
          />
          {!connected && status !== "Подключение..." && status !== "Повторное подключение..." ? (
            <Button type="button" onClick={() => setConnectionAttempt((value) => value + 1)}>Подключить</Button>
          ) : null}
          <Button onClick={send} disabled={!connected || !content.trim()}>
            <Send size={16} />
            Отправить
          </Button>
        </div>
      </div>
    </Card>
  );
}
