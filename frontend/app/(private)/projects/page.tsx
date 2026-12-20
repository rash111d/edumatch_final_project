"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { ChevronLeft, ChevronRight, Plus, SlidersHorizontal } from "lucide-react";
import { useSearchParams } from "next/navigation";
import { ProjectCard } from "@/components/projects/project-card";
import { Button } from "@/components/ui/button";
import { Card, Skeleton } from "@/components/ui/card";
import { Field, Input, Select } from "@/components/ui/input";
import { api } from "@/services/api";
import type { Paginated, Project, Skill } from "@/types/api";

export default function ProjectsPage() {
  const searchParams = useSearchParams();
  const [skills, setSkills] = useState<Skill[]>([]);
  const [data, setData] = useState<Paginated<Project> | null>(null);
  const [filters, setFilters] = useState({
    search: searchParams.get("search") ?? "",
    stack: "",
    status: "",
    sort: "updated",
    deadline_after: "",
    deadline_before: "",
    suitable: false
  });
  const [page, setPage] = useState(0);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  const params = useMemo(() => {
    const next = new URLSearchParams();
    if (filters.search) next.set("search", filters.search);
    if (filters.stack) next.set("stack", filters.stack);
    if (filters.status) next.set("status", filters.status);
    if (filters.sort) next.set("sort", filters.sort);
    if (filters.deadline_after) next.set("deadline_after", filters.deadline_after);
    if (filters.deadline_before) next.set("deadline_before", filters.deadline_before);
    if (filters.suitable) next.set("suitable", "true");
    next.set("limit", "12");
    next.set("offset", String(page * 12));
    return next;
  }, [filters, page]);

  useEffect(() => { setPage(0); }, [filters]);

  useEffect(() => {
    api.skills().then(setSkills).catch(() => setSkills([]));
  }, []);

  useEffect(() => {
    setLoading(true);
    setError("");
    api.projects(params).then(setData).catch((err) => setError(err instanceof Error ? err.message : "Не удалось загрузить проекты")).finally(() => setLoading(false));
  }, [params]);

  return (
    <div className="grid gap-6 animate-in">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold">Найдено {data?.total ?? 0} проектов</h1>
          <p className="mt-1 text-sm text-muted">Ищите проекты по навыкам, статусу, свободным местам и дедлайну.</p>
        </div>
        <Link href="/projects/new">
          <Button><Plus size={16} />Создать проект</Button>
        </Link>
      </div>

      <Card className="p-4">
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-[1fr_150px_140px_150px_150px_150px]">
          <Field label="Поиск">
            <Input
              value={filters.search}
              placeholder="Название или описание"
              onChange={(event) => setFilters((prev) => ({ ...prev, search: event.target.value }))}
            />
          </Field>
          <Field label="Технология">
            <Select value={filters.stack} onChange={(event) => setFilters((prev) => ({ ...prev, stack: event.target.value }))}>
              <option value="">Любая</option>
              {skills.map((skill) => <option key={skill.id} value={skill.name}>{skill.name}</option>)}
            </Select>
          </Field>
          <Field label="Статус">
            <Select value={filters.status} onChange={(event) => setFilters((prev) => ({ ...prev, status: event.target.value }))}>
              <option value="">Любой</option>
              <option value="open">Открыт</option>
              <option value="in_progress">В работе</option>
              <option value="completed">Завершен</option>
            </Select>
          </Field>
          <Field label="Сортировка">
            <Select value={filters.sort} onChange={(event) => setFilters((prev) => ({ ...prev, sort: event.target.value }))}>
              <option value="updated">Сначала новые</option>
              <option value="deadline">По дедлайну</option>
              <option value="status">По статусу</option>
            </Select>
          </Field>
          <Field label="Дедлайн от"><Input type="date" value={filters.deadline_after} onChange={(event) => setFilters((prev) => ({ ...prev, deadline_after: event.target.value }))} /></Field>
          <Field label="Дедлайн до"><Input type="date" value={filters.deadline_before} onChange={(event) => setFilters((prev) => ({ ...prev, deadline_before: event.target.value }))} /></Field>
        </div>

        <label className="mt-4 flex cursor-pointer items-center gap-3 rounded-lg border border-brand/30 bg-brand/5 p-3">
          <input
            type="checkbox"
            checked={filters.suitable}
            onChange={(event) => setFilters((prev) => ({ ...prev, suitable: event.target.checked }))}
            className="h-4 w-4"
          />
          <div>
            <div className="font-semibold">Подходит мне</div>
            <div className="text-xs text-muted">Показывать проекты, где нужен хотя бы один мой навык.</div>
          </div>
        </label>

        <div className="mt-4 flex items-center gap-2 text-xs font-semibold text-muted md:hidden">
          <SlidersHorizontal size={14} />Фильтры применяются автоматически
        </div>
      </Card>

      {error ? <Card className="p-4 text-sm text-danger"><p role="alert">{error}</p></Card> : null}
      {loading ? (
        <div className="grid gap-4 md:grid-cols-2">
          <Skeleton className="h-52" /><Skeleton className="h-52" /><Skeleton className="h-52" />
        </div>
      ) : data?.items.length ? (
        <div className="grid gap-4 md:grid-cols-2">
          {data.items.map((project) => <ProjectCard key={project.id} project={project} />)}
        </div>
      ) : (
        <Card className="p-8 text-center text-sm text-muted">
          Проекты по этим фильтрам не найдены.
          <div className="mt-3"><Link href="/projects/new" className="font-semibold text-brand">Создать свой проект</Link></div>
        </Card>
      )}
      {data && data.total > 12 ? <div className="flex items-center justify-between"><Button variant="secondary" disabled={page===0||loading} onClick={()=>setPage((value)=>Math.max(0,value-1))}><ChevronLeft size={16}/>Назад</Button><span className="text-sm text-muted">Страница {page+1} из {Math.ceil(data.total/12)}</span><Button variant="secondary" disabled={(page+1)*12>=data.total||loading} onClick={()=>setPage((value)=>value+1)}>Дальше<ChevronRight size={16}/></Button></div> : null}
    </div>
  );
}
