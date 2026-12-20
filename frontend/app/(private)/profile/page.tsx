"use client";

import { ChangeEvent, useEffect, useState } from "react";
import { Upload } from "lucide-react";
import { SkillPicker } from "@/components/forms/skill-picker";
import { Avatar } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, Skeleton } from "@/components/ui/card";
import { Field, Input, Select, Textarea } from "@/components/ui/input";
import { useAuth } from "@/hooks/useAuth";
import { api } from "@/services/api";
import type { Dashboard, Skill } from "@/types/api";
import { names } from "@/utils/format";

export default function ProfilePage() {
  const { user, setUser, refreshUser } = useAuth();
  const [editing, setEditing] = useState(false);
  const [skills, setSkills] = useState<Skill[]>([]);
  const [dashboard, setDashboard] = useState<Dashboard | null>(null);
  const [form, setForm] = useState({
    name: user?.name ?? "",
    bio: user?.bio ?? "",
    university: user?.university ?? "",
    course: user?.course ?? 1,
    city: user?.city ?? "",
    github_url: user?.github_url ?? "",
    portfolio_url: user?.portfolio_url ?? "",
    hours_per_week: user?.hours_per_week ?? 10,
    certificates: user?.certificates ?? [],
    skills: user ? names(user.skills) : []
  });
  const [skillLevels, setSkillLevels] = useState<Record<string, number>>({});
  const [verifySkill, setVerifySkill] = useState("");
  const [verifySource, setVerifySource] = useState<"github" | "portfolio" | "certificate">("github");
  const [verifyReference, setVerifyReference] = useState("");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    api.skills().then(setSkills);
    api.dashboard().then(setDashboard);
  }, []);

  useEffect(() => {
    if (user) {
      setForm({
        name: user.name,
        bio: user.bio,
        university: user.university,
        course: user.course,
        city: user.city,
        github_url: user.github_url ?? "",
        portfolio_url: user.portfolio_url ?? "",
        hours_per_week: user.hours_per_week ?? 10,
        certificates: user.certificates ?? [],
        skills: names(user.skills)
      });
      setSkillLevels(Object.fromEntries((user.skill_details ?? []).map((detail) => [detail.skill.name, detail.level])));
      setVerifySkill((previous) => previous || user.skills[0]?.name || "");
    }
  }, [user]);

  const save = async () => {
    setError("");
    try {
      const updated = await api.updateMe(form);
      const leveled = await api.updateSkillLevels(form.skills.map((name) => ({ name, level: skillLevels[name] ?? 1 })));
      setUser(leveled ?? updated);
      setEditing(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Не удалось сохранить профиль");
    }
  };

  const submitVerification = async () => {
    setError(""); setNotice("");
    try { await api.requestSkillVerification({ name: verifySkill, source: verifySource, reference: verifyReference }); setNotice("Запрос на подтверждение отправлен куратору."); }
    catch (err) { setError(err instanceof Error ? err.message : "Не удалось отправить запрос"); }
  };

  const upload = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;
    const updated = await api.uploadAvatar(file);
    setUser(updated);
    await refreshUser();
  };

  if (!user) {
    return <Skeleton className="h-96" />;
  }

  return (
    <div className="grid gap-6 animate-in">
      <Card className="overflow-hidden">
        <div className="grid gap-6 p-6 lg:grid-cols-[280px_1fr_260px]">
          <div className="flex flex-col items-center text-center">
            <Avatar name={user.name} src={user.avatar_url} size={128} />
            <label className="mt-4 inline-flex h-10 cursor-pointer items-center gap-2 rounded-lg border border-border px-4 text-sm font-semibold transition hover:bg-surface">
              <Upload size={16} />
              Фото
              <input type="file" accept="image/png,image/jpeg,image/webp" className="hidden" onChange={upload} />
            </label>
          </div>
          <div>
            <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
              <div>
                <h1 className="text-2xl font-bold">{user.name}</h1>
                <p className="mt-1 text-muted">
                  Студент {user.course} курс, {user.university}
                </p>
              </div>
              <Button variant="secondary" onClick={() => setEditing((prev) => !prev)}>
                {editing ? "Закрыть" : "Редактировать профиль"}
              </Button>
            </div>
            <div className="mt-6">
              <h2 className="font-bold">О себе</h2>
              <p className="mt-2 max-w-2xl text-sm leading-6 text-muted">{user.bio || "Описание пока не заполнено."}</p>
            </div>
            <div className="mt-6">
              <h2 className="font-bold">Навыки</h2>
              <div className="mt-3 flex flex-wrap gap-2">
                {user.skills.map((skill) => (
                  <Badge key={skill.id} tone="brand">
                    {skill.name} · {user.skill_details?.find((detail) => detail.skill_id === skill.id)?.level ?? 1}/5{user.skill_details?.find((detail) => detail.skill_id === skill.id)?.verified ? " · подтверждён" : " · не подтверждён"}
                  </Badge>
                ))}
              </div>
            </div>
          </div>
          <div className="grid gap-3 border-t border-border pt-4 lg:border-l lg:border-t-0 lg:pl-6 lg:pt-0">
            <Info label="Email" value={user.email} />
            <Info label="Курс" value={`${user.course}`} />
            <Info label="Университет" value={user.university || "Не указан"} />
            <Info label="Город" value={user.city || "Не указан"} />
            <Info label="Доступность" value={`${user.hours_per_week ?? 0} ч/неделю`} />
            <Info label="GitHub" value={user.github_url || "Не указан"} />
            <Info label="Портфолио" value={user.portfolio_url || "Не указано"} />
          </div>
        </div>
      </Card>

      <div className="grid gap-4 sm:grid-cols-3">
        <Card className="p-5 text-center">
          <p className="text-sm font-semibold text-muted">Проекты</p>
          <p className="mt-2 text-4xl font-bold">{dashboard?.stats.projects ?? 0}</p>
        </Card>
        <Card className="p-5 text-center">
          <p className="text-sm font-semibold text-muted">Заявки</p>
          <p className="mt-2 text-4xl font-bold">{dashboard?.my_applications.length ?? 0}</p>
        </Card>
        <Card className="p-5 text-center">
          <p className="text-sm font-semibold text-muted">Рейтинг</p>
          <p className="mt-2 text-4xl font-bold">{user.rating.toFixed(1)}</p>
        </Card>
      </div>

      {editing ? (
        <Card className="p-5">
          <div className="grid gap-4">
            <div className="grid gap-4 md:grid-cols-2">
              <Field label="Имя">
                <Input value={form.name} onChange={(event) => setForm((prev) => ({ ...prev, name: event.target.value }))} />
              </Field>
              <Field label="Университет">
                <Input
                  value={form.university}
                  onChange={(event) => setForm((prev) => ({ ...prev, university: event.target.value }))}
                />
              </Field>
              <Field label="Курс">
                <Select value={form.course} onChange={(event) => setForm((prev) => ({ ...prev, course: Number(event.target.value) }))}>
                  {[1, 2, 3, 4, 5, 6].map((course) => (
                    <option key={course} value={course}>
                      {course}
                    </option>
                  ))}
                </Select>
              </Field>
              <Field label="Город">
                <Input value={form.city} onChange={(event) => setForm((prev) => ({ ...prev, city: event.target.value }))} />
              </Field>
              <Field label="GitHub">
                <Input value={form.github_url} placeholder="https://github.com/..." onChange={(event) => setForm((prev) => ({ ...prev, github_url: event.target.value }))} />
              </Field>
              <Field label="Портфолио">
                <Input value={form.portfolio_url} placeholder="https://..." onChange={(event) => setForm((prev) => ({ ...prev, portfolio_url: event.target.value }))} />
              </Field>
              <Field label="Доступность, часов в неделю">
                <Input type="number" min={1} max={80} value={form.hours_per_week} onChange={(event) => setForm((prev) => ({ ...prev, hours_per_week: Number(event.target.value) }))} />
              </Field>
              <Field label="Сертификаты, по одному URL на строку">
                <Textarea value={form.certificates.join("\n")} onChange={(event) => setForm((prev) => ({ ...prev, certificates: event.target.value.split(/\r?\n/).map((value) => value.trim()).filter(Boolean) }))} />
              </Field>
            </div>
            <Field label="О себе">
              <Textarea value={form.bio} onChange={(event) => setForm((prev) => ({ ...prev, bio: event.target.value }))} />
            </Field>
            <Field label="Навыки">
              <SkillPicker skills={skills} value={form.skills} onChange={(next) => setForm((prev) => ({ ...prev, skills: next }))} />
            </Field>
            <div className="grid gap-3 rounded-xl border border-border p-4">
              <h3 className="font-bold">Уровень навыка</h3>
              {form.skills.map((name) => <Field key={name} label={`${name}, уровень 1–5`}><Select value={skillLevels[name] ?? 1} onChange={(event) => setSkillLevels((current) => ({ ...current, [name]: Number(event.target.value) }))}>{[1,2,3,4,5].map((level) => <option key={level} value={level}>{level}</option>)}</Select></Field>)}
              <p className="text-xs text-muted">Уровень указывает студент. Подтверждение ставит куратор или peer review.</p>
            </div>
            <div className="grid gap-3 rounded-xl border border-border p-4">
              <h3 className="font-bold">Запросить подтверждение навыка</h3>
              <Field label="Навык"><Select value={verifySkill} onChange={(event) => setVerifySkill(event.target.value)}>{form.skills.map((name) => <option key={name} value={name}>{name}</option>)}</Select></Field>
              <Field label="Источник"><Select value={verifySource} onChange={(event) => setVerifySource(event.target.value as typeof verifySource)}><option value="github">GitHub</option><option value="portfolio">Портфолио</option><option value="certificate">Сертификат</option></Select></Field>
              <Field label="Ссылка на подтверждение"><Input value={verifyReference} placeholder="URL публичного проекта или сертификата" onChange={(event) => setVerifyReference(event.target.value)} /></Field>
              <Button variant="secondary" onClick={submitVerification} disabled={!verifySkill}>Отправить куратору</Button>
            </div>
            {error ? <p className="rounded-lg bg-danger/10 p-3 text-sm text-danger">{error}</p> : null}
            {notice ? <p role="status" className="rounded-lg bg-success/10 p-3 text-sm text-success">{notice}</p> : null}
            <Button onClick={save} className="w-full sm:w-fit">
              Сохранить
            </Button>
          </div>
        </Card>
      ) : null}
    </div>
  );
}

function Info({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p className="text-xs font-bold text-muted">{label}</p>
      <p className="mt-1 text-sm font-semibold">{value}</p>
    </div>
  );
}
