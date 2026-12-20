"use client";

import { useEffect, useMemo, useState } from "react";
import { useSearchParams } from "next/navigation";
import { Plus, RefreshCw, Send, Trash2, Users } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, Skeleton } from "@/components/ui/card";
import { Field, Input, Select } from "@/components/ui/input";
import { api } from "@/services/api";
import { useAuth } from "@/hooks/useAuth";
import type { BuilderRole, Project, RoleInput, Skill, TeamBuilderResult, TeamOption } from "@/types/api";

const starterRoles = ["Frontend Developer", "Backend Developer", "UI/UX Designer", "QA Engineer", "Project Manager"];
const emptyRole = (name: string, skill = "") => ({ name, hours_per_week: 6, required_skills: [{ name: skill, min_level: 2, weight: 1 }] });

export default function TeamBuilderPage() {
  const { user } = useAuth();
  const searchParams = useSearchParams();
  const requestedProject = searchParams.get("project");
  const [projects, setProjects] = useState<Project[]>([]);
  const [projectId, setProjectId] = useState<number>(0);
  const [skills, setSkills] = useState<Skill[]>([]);
  const [roles, setRoles] = useState<RoleInput[]>([]);
  const [result, setResult] = useState<TeamBuilderResult | null>(null);
  const [variant, setVariant] = useState(0);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const project = useMemo(() => projects.find((item) => item.id === projectId), [projects, projectId]);

  useEffect(() => {
    Promise.all([api.myProjects(), api.skills()])
      .then(([items, availableSkills]) => {
        const owned = user ? items.filter((item) => item.owner_id === user.id) : [];
        setProjects(owned);
        const requested = Number(requestedProject);
        setProjectId(owned.some((item) => item.id === requested) ? requested : owned[0]?.id ?? 0);
        setSkills(availableSkills);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Не удалось загрузить данные"))
      .finally(() => setLoading(false));
  }, [user, requestedProject]);

  useEffect(() => {
    if (!projectId || skills.length === 0) return;
    setResult(null);
    setError("");
    api.projectRoles(projectId)
      .then((saved) => {
        if (saved.length) {
          setRoles(saved.map((role) => ({
            name: role.name,
            hours_per_week: role.hours_per_week,
            required_skills: role.required_skills.map((item) => ({ name: item.skill.name, min_level: item.min_level, weight: item.weight }))
          })));
        } else {
          setRoles(starterRoles.map((name, index) => emptyRole(name, skills[index % skills.length]?.name ?? "")));
        }
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Не удалось загрузить роли"));
  }, [projectId, skills]);

  const updateRole = (index: number, update: Partial<RoleInput>) => setRoles((current) => current.map((role, i) => i === index ? { ...role, ...update } : role));
  const updateSkill = (roleIndex: number, skillIndex: number, update: Partial<RoleInput["required_skills"][number]>) => {
    setRoles((current) => current.map((role, index) => index === roleIndex ? {
      ...role,
      required_skills: role.required_skills.map((skill, index2) => index2 === skillIndex ? { ...skill, ...update } : skill)
    } : role));
  };

  const saveAndBuild = async () => {
    if (!projectId) return;
    setSaving(true); setError(""); setNotice("");
    try {
      const clean = roles.map((role) => ({ ...role, required_skills: role.required_skills.filter((item) => item.name) }));
      await api.saveProjectRoles(projectId, clean);
      setResult(await api.buildTeam(projectId));
      setVariant(0);
      setNotice("Роли сохранены. Расчёт кандидатов обновлён.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Не удалось рассчитать команду");
    } finally { setSaving(false); }
  };

  const sendInvite = async (role: BuilderRole, team: TeamOption) => {
    const selected = team.members[role.name];
    if (!selected || !projectId) return;
    setError(""); setNotice("");
    try {
      await api.createInvitation(projectId, selected.candidate.id, role.id);
      setNotice(`Приглашение отправлено: ${selected.candidate.name}, роль «${role.name}».`);
    } catch (err) { setError(err instanceof Error ? err.message : "Не удалось отправить приглашение"); }
  };

  if (loading) return <Skeleton className="h-96" />;

  return (
    <div className="grid gap-6 animate-in">
      <header>
        <h1 className="text-2xl font-bold">Smart Team Builder</h1>
        <p className="mt-1 text-sm text-muted">Оценка кандидатов: навыки 60%, время 20%, надёжность по peer review 20%. Проходной балл — 40.</p>
      </header>

      {error ? <p role="alert" className="rounded-lg bg-danger/10 p-3 text-sm text-danger">{error}</p> : null}
      {notice ? <p role="status" className="rounded-lg bg-emerald-500/10 p-3 text-sm text-emerald-700">{notice}</p> : null}

      {!projects.length ? (
        <Card className="p-8 text-center text-sm text-muted">Создайте проект, чтобы настроить роли и собрать команду.</Card>
      ) : (
        <>
          <Card className="grid gap-5 p-5">
            <Field label="Ваш проект">
              <Select value={projectId} onChange={(event) => setProjectId(Number(event.target.value))}>
                {projects.map((item) => <option key={item.id} value={item.id}>{item.title}</option>)}
              </Select>
            </Field>
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div><h2 className="font-bold">Роли и требования</h2><p className="text-sm text-muted">Задайте требования для каждой позиции команды.</p></div>
              <Button variant="secondary" onClick={() => setRoles((current) => [...current, emptyRole("Новая роль", skills[0]?.name ?? "")])}><Plus size={16} />Добавить роль</Button>
            </div>
            {roles.map((role, roleIndex) => (
              <section key={`${roleIndex}-${role.name}`} className="grid gap-4 rounded-xl border border-border p-4">
                <div className="grid gap-3 sm:grid-cols-[1fr_160px_auto] sm:items-end">
                  <Field label="Название роли"><Input value={role.name} onChange={(event) => updateRole(roleIndex, { name: event.target.value })} /></Field>
                  <Field label="Часов в неделю"><Input type="number" min={1} max={80} value={role.hours_per_week} onChange={(event) => updateRole(roleIndex, { hours_per_week: Number(event.target.value) })} /></Field>
                  <Button variant="ghost" title="Удалить роль" onClick={() => setRoles((current) => current.filter((_, index) => index !== roleIndex))}><Trash2 size={16} /></Button>
                </div>
                <div className="grid gap-3">
                  {role.required_skills.map((required, skillIndex) => (
                    <div key={skillIndex} className="grid gap-3 sm:grid-cols-[1fr_130px_130px_auto] sm:items-end">
                      <Field label="Навык">
                        <Select value={required.name} onChange={(event) => updateSkill(roleIndex, skillIndex, { name: event.target.value })}>
                          <option value="">Выберите навык</option>{skills.map((skill) => <option key={skill.id} value={skill.name}>{skill.name}</option>)}
                        </Select>
                      </Field>
                      <Field label="Уровень 1–5"><Input type="number" min={1} max={5} value={required.min_level} onChange={(event) => updateSkill(roleIndex, skillIndex, { min_level: Number(event.target.value) })} /></Field>
                      <Field label="Вес"><Input type="number" min={0.1} step={0.1} max={100} value={required.weight} onChange={(event) => updateSkill(roleIndex, skillIndex, { weight: Number(event.target.value) })} /></Field>
                      <Button variant="ghost" title="Удалить навык" onClick={() => updateRole(roleIndex, { required_skills: role.required_skills.filter((_, index) => index !== skillIndex) })}><Trash2 size={16} /></Button>
                    </div>
                  ))}
                  <Button variant="ghost" className="w-fit" onClick={() => updateRole(roleIndex, { required_skills: [...role.required_skills, { name: skills[0]?.name ?? "", min_level: 2, weight: 1 }] })}><Plus size={15} />Добавить навык</Button>
                </div>
              </section>
            ))}
            <Button disabled={saving || roles.length === 0} onClick={saveAndBuild} className="w-full sm:w-fit"><RefreshCw size={16} />{saving ? "Считаем кандидатов..." : "Сохранить роли и подобрать команду"}</Button>
          </Card>

          {result ? <Results result={result} variant={variant} onVariant={setVariant} onInvite={sendInvite} /> : null}
          {project ? <p className="text-xs text-muted">Проект: {project.title}. Незакрытые роли останутся отмеченными в вариантах.</p> : null}
        </>
      )}
    </div>
  );
}

function Results({ result, variant, onVariant, onInvite }: { result: TeamBuilderResult; variant: number; onVariant: (value: number) => void; onInvite: (role: BuilderRole, team: TeamOption) => void }) {
  const team = result.variants[variant];
  return (
    <section className="grid gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div><h2 className="text-xl font-bold">Варианты команды</h2><p className="text-sm text-muted">Рейтинг команды — средний балл участников выбранных ролей.</p></div>
        <div className="flex gap-2">{result.variants.map((item, index) => <Button key={item.number} variant={variant === index ? "primary" : "secondary"} onClick={() => onVariant(index)}>Вариант {item.number}</Button>)}</div>
      </div>
      <Card className="p-5">
        <div className="flex flex-wrap items-center gap-3"><Users className="text-brand" size={20} /><h3 className="font-bold">Вариант {team.number}</h3><span className="rounded-full bg-brand/10 px-3 py-1 text-sm font-bold text-brand">{team.score}%</span></div>
        {team.open_roles.length ? <p className="mt-3 rounded-lg bg-amber-500/10 p-3 text-sm text-amber-800">Не закрыты: {team.open_roles.join(", ")}</p> : null}
        <div className="mt-4 grid gap-3 md:grid-cols-2">
          {result.roles.map((role) => {
            const selected = team.members[role.name];
            return <article key={role.id} className="rounded-xl border border-border p-4">
              <div className="flex items-start justify-between gap-3"><div><p className="text-xs font-bold uppercase tracking-wide text-muted">{role.name}</p>{selected ? <h4 className="mt-1 font-bold">{selected.candidate.name}</h4> : <p className="mt-1 text-sm text-muted">Нет кандидата выше порога 40</p>}</div>{selected ? <span className="text-lg font-bold text-brand">{selected.score}%</span> : null}</div>
              {selected ? <>
                <div className="mt-3 grid grid-cols-3 gap-2 text-xs"><Score label="Навыки" value={selected.skills_score} /><Score label="Время" value={selected.time_score} /><Score label="Надёжность" value={selected.reliability_score} /></div>
                <p className="mt-3 text-xs text-muted">Подходят: {selected.matched_skills.join(", ") || "нет"}</p>
                {selected.missing_skills.length ? <p className="mt-1 text-xs text-amber-700">Не хватает: {selected.missing_skills.join(", ")}</p> : null}
                <ul className="mt-3 grid gap-1 text-xs text-muted">{selected.reasons.map((reason) => <li key={reason}>• {reason}</li>)}</ul>
                <Button className="mt-4" variant="secondary" onClick={() => onInvite(role, team)}><Send size={15} />Пригласить</Button>
              </> : null}
              <div className="mt-4 border-t border-border pt-3"><p className="mb-2 text-xs font-bold text-muted">Кандидаты на роль</p><div className="grid gap-1">{role.candidates.slice(0, 4).map((candidate) => <p key={candidate.candidate.id} className="text-xs text-muted">{candidate.candidate.name} · {candidate.score}%{candidate.eligible ? "" : " · не проходит фильтры"}</p>)}</div></div>
            </article>;
          })}
        </div>
        <div className="mt-4 grid gap-1 text-sm text-muted">{team.reasons.map((reason) => <p key={reason}>{reason}</p>)}</div>
      </Card>
    </section>
  );
}

function Score({ label, value }: { label: string; value: number }) { return <div className="rounded-lg bg-surface p-2"><p className="text-muted">{label}</p><p className="mt-1 font-bold text-ink">{value}%</p></div>; }
