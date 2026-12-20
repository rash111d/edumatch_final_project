"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { Bell, Moon, Send, Sun } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { useAuth } from "@/hooks/useAuth";
import { api } from "@/services/api";

export default function SettingsPage() {
  const router = useRouter();
  const { logout } = useAuth();
  const [theme, setTheme] = useState<"light" | "dark">("light");
  const [telegram, setTelegram] = useState<{ connected: boolean; notifications_on?: boolean }>({ connected: false });
  const [telegramLink, setTelegramLink] = useState("");
  const [telegramError, setTelegramError] = useState("");
  const [telegramLoading, setTelegramLoading] = useState(false);

  useEffect(() => {
    setTheme(document.documentElement.classList.contains("dark") ? "dark" : "light");
    api.telegramAccount().then(setTelegram).catch(() => setTelegram({ connected: false }));
  }, []);

  const connectTelegram = async () => {
    setTelegramError(""); setTelegramLoading(true);
    try { const link = await api.createTelegramLink(); setTelegramLink(link.deep_link); }
    catch (err) { setTelegramError(err instanceof Error ? err.message : "Не удалось создать ссылку"); }
    finally { setTelegramLoading(false); }
  };

  const toggleTelegram = async () => {
    setTelegramError("");
    try { const result = await api.setTelegramNotifications(!telegram.notifications_on); setTelegram({ ...telegram, notifications_on: result.notifications_on }); }
    catch (err) { setTelegramError(err instanceof Error ? err.message : "Не удалось изменить уведомления"); }
  };

  const toggleTheme = () => {
    const next = theme === "dark" ? "light" : "dark";
    setTheme(next);
    document.documentElement.classList.toggle("dark", next === "dark");
    window.localStorage.setItem("edumatch.theme", next);
  };

  const signOut = async () => {
    await logout();
    router.replace("/login");
  };

  return (
    <div className="mx-auto grid max-w-2xl gap-6 animate-in">
      <div>
        <h1 className="text-2xl font-bold">Настройки</h1>
        <p className="mt-1 text-sm text-muted">Персональные параметры приложения.</p>
      </div>
      <Card className="flex items-center justify-between gap-4 p-5">
        <div>
          <h2 className="font-bold">Тема оформления</h2>
          <p className="mt-1 text-sm text-muted">{theme === "dark" ? "Темная" : "Светлая"}</p>
        </div>
        <Button variant="secondary" onClick={toggleTheme}>
          {theme === "dark" ? <Sun size={16} /> : <Moon size={16} />}
          Переключить
        </Button>
      </Card>
      <Card className="grid gap-4 p-5">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div><h2 className="flex items-center gap-2 font-bold"><Send size={17} />Telegram</h2><p className="mt-1 text-sm text-muted">{telegram.connected ? "Аккаунт привязан." : "Привяжите бота, чтобы получать приглашения и напоминания."}</p></div>
          {telegram.connected ? <Button variant="secondary" onClick={toggleTelegram}><Bell size={16} />{telegram.notifications_on ? "Выключить уведомления" : "Включить уведомления"}</Button> : <Button variant="secondary" disabled={telegramLoading} onClick={connectTelegram}>{telegramLoading ? "Создаём ссылку..." : "Подключить Telegram"}</Button>}
        </div>
        {telegramLink ? <div className="rounded-lg bg-surface p-3 text-sm"><p>Одноразовая ссылка действует 10 минут.</p><a className="mt-2 inline-block break-all font-semibold text-brand underline" href={telegramLink} target="_blank" rel="noreferrer">Открыть Telegram</a></div> : null}
        {telegramError ? <p role="alert" className="text-sm text-danger">{telegramError}</p> : null}
        <Link className="w-fit text-sm font-semibold text-brand underline" href="/notifications/history">История уведомлений</Link>
      </Card>
      <Card className="flex items-center justify-between gap-4 p-5">
        <div>
          <h2 className="font-bold">Сессия</h2>
          <p className="mt-1 text-sm text-muted">Выход завершит текущую refresh-сессию.</p>
        </div>
        <Button variant="danger" onClick={signOut}>
          Выйти
        </Button>
      </Card>
    </div>
  );
}
