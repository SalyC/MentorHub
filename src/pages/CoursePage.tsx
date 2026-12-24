import { Link, useParams } from "react-router-dom"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { Plus, Clock, CheckCircle2, MessageCircle } from "lucide-react"
import { Button } from "@/components/ui/Button"
import { Card, CardContent } from "@/components/ui/Card"
import { Input } from "@/components/ui/Input"
import { apiClient } from "@/lib/apiClient"
import type { Course, Module, Assignment, Submission } from "@/types"
import { useState } from "react"
import { toast } from "sonner"
import { useAuthStore } from "@/store/authStore"
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/Dialog"

export function CoursePage() {
  const { id = "" } = useParams<{ id: string }>()
  const user = useAuthStore((state) => state.user)
  const queryClient = useQueryClient()

  // --- Стейты для Модулей ---
  const [isModuleOpen, setIsModuleOpen] = useState(false)
  const [modTitle, setModTitle] = useState("")
  const [modContent, setModContent] = useState("")
  const [modOrder, setModOrder] = useState("")

  // --- Стейты для Создания Заданий ---
  const [isAssignOpen, setIsAssignOpen] = useState(false)
  const [assignTitle, setAssignTitle] = useState("")
  const [assignDesc, setAssignDesc] = useState("")
  const [assignMaxScore, setAssignMaxScore] = useState("100")
  const [assignDeadline, setAssignDeadline] = useState("")

  // --- Стейты для Сдачи Работы (Студент) ---
  const [isSubmitOpen, setIsSubmitOpen] = useState(false)
  const [submitContent, setSubmitContent] = useState("")
  const [activeAssignmentId, setActiveAssignmentId] = useState("")

  // --- Стейты для Проверки Работ (Ментор) ---
  const [isGradeOpen, setIsGradeOpen] = useState(false)
  const [gradeScore, setGradeScore] = useState("")
  const [gradeFeedback, setGradeFeedback] = useState("")

  // --- Запросы ---
  const courseQuery = useQuery({ queryKey: ["course", id], queryFn: () => apiClient.get<Course>(`/courses/${id}`) })
  const modulesQuery = useQuery({ queryKey: ["modules", id], queryFn: () => apiClient.get<Module[]>(`/courses/${id}/modules`) })
  const assignmentsQuery = useQuery({ queryKey: ["assignments", id], queryFn: () => apiClient.get<Assignment[]>(`/assignments?course_id=${id}`) })
  const enrollmentsQuery = useQuery({
    queryKey: ["course-enrollments", "mine"],
    queryFn: () => apiClient.get<string[]>("/courses/enrollments/mine"),
    enabled: user?.role === "student",
  })
  
  // Запрос на получение решений (работает только когда ментор открыл модалку проверки)
  const submissionsQuery = useQuery({
    queryKey: ["submissions", activeAssignmentId],
    queryFn: () => apiClient.get<Submission[]>(`/submissions?assignment_id=${activeAssignmentId}`),
    enabled: isGradeOpen && !!activeAssignmentId,
  })

  // --- Мутации ---
  const addModuleMutation = useMutation({
    mutationFn: (payload: { title: string; content: string; order_index: number }) => apiClient.post(`/courses/${id}/modules`, payload),
    onSuccess: () => { setModTitle(""); setModContent(""); setModOrder(""); setIsModuleOpen(false); queryClient.invalidateQueries({ queryKey: ["modules", id] }); toast.success("Модуль добавлен!") },
    onError: () => toast.error("Ошибка при создании модуля"),
  })

  const createAssignmentMutation = useMutation({
    mutationFn: (payload: {
      course_id: string
      title: string
      description: string
      max_score: number
      deadline: string
    }) => apiClient.post("/assignments", payload),
    onSuccess: () => { setAssignTitle(""); setAssignDesc(""); setAssignMaxScore("100"); setAssignDeadline(""); setIsAssignOpen(false); queryClient.invalidateQueries({ queryKey: ["assignments", id] }); toast.success("Задание создано!") },
    onError: () => toast.error("Ошибка при создании задания"),
  })

  const submitAssignmentMutation = useMutation({
    mutationFn: (payload: { assignment_id: string; content: string }) => apiClient.post("/submissions", payload),
    onSuccess: () => { setSubmitContent(""); setIsSubmitOpen(false); toast.success("Работа успешно сдана!") },
    onError: () => toast.error("Ошибка при сдаче работы"),
  })

  const enrollMutation = useMutation({
    mutationFn: () => apiClient.post(`/courses/${id}/enroll`, {}),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["course-enrollments", "mine"] })
      toast.success("Вы записались на курс")
    },
    onError: () => toast.error("Не удалось записаться на курс"),
  })

  const gradeSubmissionMutation = useMutation({
    mutationFn: (payload: { id: string; score: number; feedback: string }) => apiClient.post(`/submissions/${payload.id}/grade`, { score: payload.score, feedback: payload.feedback }),
    onSuccess: () => { setGradeScore(""); setGradeFeedback(""); queryClient.invalidateQueries({ queryKey: ["submissions", activeAssignmentId] }); toast.success("Оценка выставлена!") },
    onError: () => toast.error("Ошибка при выставлении оценки"),
  })

  // --- Обработчики ---
  const handleAddModule = (e: React.FormEvent) => { e.preventDefault(); addModuleMutation.mutate({ title: modTitle, content: modContent, order_index: Number(modOrder) }) }
  const handleCreateAssignment = (e: React.FormEvent) => { e.preventDefault(); createAssignmentMutation.mutate({ course_id: id, title: assignTitle, description: assignDesc, max_score: Number(assignMaxScore), deadline: new Date(assignDeadline).toISOString() }) }
  const handleSubmit = (e: React.FormEvent) => { e.preventDefault(); submitAssignmentMutation.mutate({ assignment_id: activeAssignmentId, content: submitContent }) }

  if (courseQuery.isLoading) return <CourseSkeleton />
  if (courseQuery.isError || !courseQuery.data) return <p className="text-danger">Курс не найден</p>

  const course = courseQuery.data
  const activeAssignment = assignmentsQuery.data?.find((assignment) => assignment.id === activeAssignmentId)
  const isMentor = user?.role === "mentor" || user?.role === "admin"
  const isStudent = user?.role === "student"
  const isEnrolled = enrollmentsQuery.data?.includes(course.id) ?? false

  return (
    <div className="flex flex-col gap-8">
      {/* Шапка курса */}
      <section className="grid gap-6 md:grid-cols-[minmax(0,1.15fr)_minmax(280px,0.85fr)] md:items-center">
        <img src={course.cover_url || "https://images.unsplash.com/photo-1516321318423-f06f85e504b3?q=80&w=1000"} alt={course.title} className="aspect-[16/9] w-full rounded-md object-cover" />
        <div className="flex flex-col items-start gap-4">
          <h1 className="mt-2 font-display text-3xl text-ink">{course.title}</h1>
          <p className="leading-7 text-ink-soft">{course.description}</p>
          {isStudent && (
            <div className="flex flex-col items-start gap-2">
              <Button
                type="button"
                variant={isEnrolled ? "outline" : "primary"}
                disabled={isEnrolled || enrollMutation.isPending || enrollmentsQuery.isLoading}
                onClick={() => enrollMutation.mutate()}
              >
                {isEnrolled ? "Вы записаны на курс" : enrollMutation.isPending ? "Записываем..." : "Записаться на курс"}
              </Button>
              {enrollmentsQuery.isError && (
                <p className="text-sm text-danger" role="alert">Не удалось проверить запись на курс. Обновите страницу.</p>
              )}
            </div>
          )}
          {user && (
            <Button asChild variant="outline" className="mt-1">
              <Link to={`/chat/${course.id}`}>
                <MessageCircle className="h-4 w-4" aria-hidden="true" />
                Перейти в чат курса
              </Link>
            </Button>
          )}
        </div>
      </section>

      {/* Секция Модулей */}
      <section className="flex flex-col gap-4">
        <div className="flex items-center justify-between">
          <h2 className="font-display text-2xl text-ink">Модули курса</h2>
          {isMentor && (
            <Dialog open={isModuleOpen} onOpenChange={setIsModuleOpen}>
              <DialogTrigger asChild><Button className="gap-2"><Plus className="h-4 w-4" /> Добавить модуль</Button></DialogTrigger>
              <DialogContent>
                <DialogHeader><DialogTitle>Новый модуль</DialogTitle></DialogHeader>
                <form onSubmit={handleAddModule} className="flex flex-col gap-4 mt-4">
                  <Input placeholder="Название" value={modTitle} onChange={(e) => setModTitle(e.target.value)} required />
                  <Input placeholder="Контент" value={modContent} onChange={(e) => setModContent(e.target.value)} required />
                  <Input type="number" placeholder="Порядковый номер" value={modOrder} onChange={(e) => setModOrder(e.target.value)} required />
                  <Button type="submit" disabled={addModuleMutation.isPending}>Создать</Button>
                </form>
              </DialogContent>
            </Dialog>
          )}
        </div>
        <div className="grid gap-3 sm:grid-cols-2">
          {modulesQuery.isLoading && (
            <p className="text-sm text-ink-faint" role="status">Загружаем модули...</p>
          )}
          {modulesQuery.isError && (
            <div className="flex flex-wrap items-center gap-3 text-sm text-danger" role="alert">
              <span>Не удалось загрузить модули.</span>
              <Button type="button" variant="outline" size="sm" onClick={() => modulesQuery.refetch()}>
                Повторить
              </Button>
            </div>
          )}
          {modulesQuery.isSuccess && (modulesQuery.data ?? []).length === 0 && (
            <p className="text-sm text-ink-faint">Материалы курса скоро появятся.</p>
          )}
          {modulesQuery.data?.map((module, index) => (
            <Card key={module.id}>
              <CardContent className="flex gap-4 p-5">
                <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded bg-pine-50 text-sm font-medium text-pine">{module.order_index || index + 1}</span>
                <div><h3 className="font-display text-lg text-ink">{module.title}</h3><p className="mt-1 text-sm leading-6 text-ink-soft">{module.content}</p></div>
              </CardContent>
            </Card>
          ))}
        </div>
      </section>

      {/* Секция Заданий */}
      <section className="flex flex-col gap-4">
        <div className="flex items-center justify-between">
          <h2 className="font-display text-2xl text-ink">Задания</h2>
          {isMentor && (
            <Dialog open={isAssignOpen} onOpenChange={setIsAssignOpen}>
              <DialogTrigger asChild><Button className="gap-2" variant="outline"><Plus className="h-4 w-4" /> Создать задание</Button></DialogTrigger>
              <DialogContent>
                <DialogHeader><DialogTitle>Новое задание</DialogTitle></DialogHeader>
                <form onSubmit={handleCreateAssignment} className="flex flex-col gap-4 mt-4">
                  <Input placeholder="Название" value={assignTitle} onChange={(e) => setAssignTitle(e.target.value)} required />
                  <Input placeholder="Описание" value={assignDesc} onChange={(e) => setAssignDesc(e.target.value)} required />
                  <Input type="number" placeholder="Максимальный балл" value={assignMaxScore} onChange={(e) => setAssignMaxScore(e.target.value)} required />
                  <div className="flex flex-col gap-1"><label className="text-sm text-ink-soft">Дедлайн</label><Input type="datetime-local" value={assignDeadline} onChange={(e) => setAssignDeadline(e.target.value)} required /></div>
                  <Button type="submit" disabled={createAssignmentMutation.isPending}>Создать</Button>
                </form>
              </DialogContent>
            </Dialog>
          )}
        </div>
        
        <div className="grid gap-3">
          {assignmentsQuery.isLoading && (
            <p className="text-sm text-ink-faint" role="status">Загружаем задания...</p>
          )}
          {assignmentsQuery.isError && (
            <div className="flex flex-wrap items-center gap-3 text-sm text-danger" role="alert">
              <span>Не удалось загрузить задания.</span>
              <Button type="button" variant="outline" size="sm" onClick={() => assignmentsQuery.refetch()}>
                Повторить
              </Button>
            </div>
          )}
          {assignmentsQuery.isSuccess && (assignmentsQuery.data ?? []).length === 0 && (
            <p className="text-sm text-ink-faint">Заданий пока нет.</p>
          )}
          {assignmentsQuery.data?.map((assignment) => (
            <Card key={assignment.id}>
              <CardContent className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 p-5">
                <div>
                  <h3 className="font-display text-lg text-ink">{assignment.title}</h3>
                  <p className="mt-1 text-sm text-ink-soft">{assignment.description}</p>
                  <div className="mt-2 flex items-center gap-4 text-xs text-ink-faint">
                    <span className="flex items-center gap-1"><Clock className="h-3 w-3" /> Дедлайн: {new Date(assignment.deadline).toLocaleString("ru-RU")}</span>
                    <span>Макс. балл: {assignment.max_score}</span>
                  </div>
                </div>
                <div className="shrink-0">
                  {isStudent && isEnrolled ? (
                    <Button variant="primary" onClick={() => { setActiveAssignmentId(assignment.id); setIsSubmitOpen(true); }}>Сдать работу</Button>
                  ) : isStudent ? (
                    <span className="text-sm text-ink-faint">Запишитесь на курс, чтобы сдавать задания</span>
                  ) : isMentor ? (
                    <Button variant="outline" onClick={() => { setActiveAssignmentId(assignment.id); setIsGradeOpen(true); }}>Проверить работы</Button>
                  ) : (
                    <Link className="text-sm font-medium text-pine underline" to="/login">Войдите, чтобы продолжить</Link>
                  )}
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      </section>

      {/* МОДАЛКА: Сдача работы студентом */}
      <Dialog open={isSubmitOpen} onOpenChange={setIsSubmitOpen}>
        <DialogContent>
          <DialogHeader><DialogTitle>Сдача работы</DialogTitle></DialogHeader>
          <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-4">
            <textarea className="w-full rounded border border-line p-3 text-sm" rows={6} placeholder="Введите текст решения или ссылку на GitHub..." value={submitContent} onChange={(e) => setSubmitContent(e.target.value)} required />
            <Button type="submit" disabled={submitAssignmentMutation.isPending}>Отправить</Button>
          </form>
        </DialogContent>
      </Dialog>

      {/* МОДАЛКА: Проверка работ ментором */}
      <Dialog open={isGradeOpen} onOpenChange={setIsGradeOpen}>
        <DialogContent className="sm:max-w-[600px]">
          <DialogHeader><DialogTitle>Решения студентов</DialogTitle></DialogHeader>
          <div className="flex flex-col gap-4 mt-4 max-h-[60vh] overflow-y-auto">
            {submissionsQuery.isLoading && <p className="text-sm text-ink-faint">Загрузка решений...</p>}
            {submissionsQuery.data?.length === 0 && <p className="text-sm text-ink-faint">Никто еще не сдал эту работу.</p>}
            
            {submissionsQuery.data?.map((sub) => (
              <div key={sub.id} className="rounded border p-4 bg-gray-50 flex flex-col gap-2">
                <div className="flex justify-between items-center">
                  <span className="text-xs text-ink-faint">Студент ID: {sub.student_id}</span>
                  {sub.score !== null && <span className="text-sm font-bold text-green-600 flex items-center gap-1"><CheckCircle2 className="h-4 w-4"/> Оценено: {sub.score}</span>}
                </div>
                <p className="text-sm bg-white p-3 rounded border">{sub.content}</p>
                
                {sub.score === null && activeAssignment && (
                  <form onSubmit={(e) => { e.preventDefault(); gradeSubmissionMutation.mutate({ id: sub.id, score: Number(gradeScore), feedback: gradeFeedback }); }} className="flex flex-col gap-2 mt-2">
                    <div className="flex gap-2">
                      <Input type="number" min={0} max={activeAssignment.max_score} step={1} placeholder={`Оценка (0–${activeAssignment.max_score})`} className="w-32" value={gradeScore} onChange={(e) => setGradeScore(e.target.value)} required />
                      <Input placeholder="Комментарий" value={gradeFeedback} onChange={(e) => setGradeFeedback(e.target.value)} />
                    </div>
                    <Button type="submit" size="sm" disabled={gradeSubmissionMutation.isPending}>Оценить</Button>
                  </form>
                )}
                {sub.feedback && <p className="text-xs text-ink-soft mt-1">Комментарий: {sub.feedback}</p>}
              </div>
            ))}
          </div>
        </DialogContent>
      </Dialog>
    </div>
  )
}

function CourseSkeleton() { return <div className="animate-pulse space-y-8"><div className="h-64 rounded bg-muted" /></div> }