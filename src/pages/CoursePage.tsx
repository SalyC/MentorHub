import { Link, useParams, useSearchParams } from "react-router-dom"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { Plus, Clock, CheckCircle2, MessageCircle } from "lucide-react"
import { Button } from "@/components/ui/Button"
import { Card, CardContent } from "@/components/ui/Card"
import { Input } from "@/components/ui/Input"
import { ApiError, apiClient } from "@/lib/apiClient"
import type { Course, Module, Assignment, Submission, Announcement, CourseMaterial } from "@/types"
import { useEffect, useRef, useState } from "react"
import { toast } from "sonner"
import { useAuthStore } from "@/store/authStore"
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/Dialog"

export function CoursePage() {
  const { id = "" } = useParams<{ id: string }>()
  const [searchParams, setSearchParams] = useSearchParams()
  const user = useAuthStore((state) => state.user)
  const isStudent = user?.role === "student"
  const queryClient = useQueryClient()

  // --- Стейты для Модулей ---
  const [isModuleOpen, setIsModuleOpen] = useState(false)
  const [modTitle, setModTitle] = useState("")
  const [modContent, setModContent] = useState("")
  const [modOrder, setModOrder] = useState("")
  const [editingModule, setEditingModule] = useState<Module | null>(null)
  const [editingModuleTitle, setEditingModuleTitle] = useState("")
  const [editingModuleContent, setEditingModuleContent] = useState("")
  const [editingModuleOrder, setEditingModuleOrder] = useState("")
  const [isCourseEditOpen, setIsCourseEditOpen] = useState(false)
  const [editCourseTitle, setEditCourseTitle] = useState("")
  const [editCourseDescription, setEditCourseDescription] = useState("")
  const [editCourseCover, setEditCourseCover] = useState("")
  const [announcementBody, setAnnouncementBody] = useState("")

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
  const reviewAssignmentID = searchParams.get("review")
  useEffect(() => {
    if (!reviewAssignmentID || !assignmentsQuery.data?.some((assignment) => assignment.id === reviewAssignmentID)) return
    setActiveAssignmentId(reviewAssignmentID)
    setIsGradeOpen(true)
    setSearchParams((current) => {
      const next = new URLSearchParams(current)
      next.delete("review")
      return next
    }, { replace: true })
  }, [assignmentsQuery.data, reviewAssignmentID, setSearchParams])
  const enrollmentsQuery = useQuery({
    queryKey: ["course-enrollments", "mine"],
    queryFn: () => apiClient.get<string[]>("/courses/enrollments/mine"),
    enabled: isStudent,
  })
  const isEnrolled = enrollmentsQuery.data?.includes(id) ?? false
  const mySubmissionsQuery = useQuery({
    queryKey: ["submissions", "mine"],
    queryFn: () => apiClient.get<Submission[]>("/submissions/mine"),
    enabled: user?.role === "student",
  })
  const announcementsQuery = useQuery({
    queryKey: ["announcements", id],
    queryFn: () => apiClient.get<Announcement[]>(`/courses/${id}/announcements`),
    enabled: !!user && (!isStudent || isEnrolled),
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
  const updateModuleMutation = useMutation({
    mutationFn: (payload: { module_id: string; title: string; content: string; order_index: number }) =>
      apiClient.put(`/courses/${id}/modules/${payload.module_id}`, {
        title: payload.title, content: payload.content, order_index: payload.order_index,
      }),
    onSuccess: () => {
      setEditingModule(null)
      queryClient.invalidateQueries({ queryKey: ["modules", id] })
      toast.success("Модуль обновлён")
    },
    onError: () => toast.error("Не удалось обновить модуль"),
  })
  const deleteModuleMutation = useMutation({
    mutationFn: (moduleID: string) => apiClient.delete(`/courses/${id}/modules/${moduleID}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["modules", id] })
      toast.success("Модуль удалён")
    },
    onError: () => toast.error("Не удалось удалить модуль"),
  })
  const updateCourseMutation = useMutation({
    mutationFn: () => apiClient.put(`/courses/${id}`, {
      title: editCourseTitle,
      description: editCourseDescription,
      cover_url: editCourseCover,
    }),
    onSuccess: () => {
      setIsCourseEditOpen(false)
      queryClient.invalidateQueries({ queryKey: ["course", id] })
      queryClient.invalidateQueries({ queryKey: ["courses"] })
      toast.success("Курс обновлён")
    },
    onError: () => toast.error("Не удалось обновить курс"),
  })
  const createAnnouncementMutation = useMutation({
    mutationFn: () => apiClient.post(`/courses/${id}/announcements`, { body: announcementBody }),
    onSuccess: () => {
      setAnnouncementBody("")
      queryClient.invalidateQueries({ queryKey: ["announcements", id] })
      toast.success("Объявление опубликовано")
    },
    onError: () => toast.error("Не удалось опубликовать объявление"),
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
    onSuccess: () => {
      setSubmitContent("")
      setIsSubmitOpen(false)
      queryClient.invalidateQueries({ queryKey: ["submissions", "mine"] })
      toast.success("Работа успешно сдана!")
    },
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
    onSuccess: () => { setGradeScore(""); setGradeFeedback(""); queryClient.invalidateQueries({ queryKey: ["submissions", activeAssignmentId] }); queryClient.invalidateQueries({ queryKey: ["submissions", "pending"] }); toast.success("Оценка выставлена!") },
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
  const isCourseManager = user?.role === "admin" || (user?.role === "mentor" && course.mentor_id === user.id)
  const canAccessChat = !!user && (
    user.role === "admin" ||
    (user.role === "mentor" && course.mentor_id === user.id) ||
    (isStudent && isEnrolled)
  )

  return (
    <div className="flex flex-col gap-8">
      {/* Шапка курса */}
      <section className="grid gap-6 md:grid-cols-[minmax(0,1.15fr)_minmax(280px,0.85fr)] md:items-center">
        <img src={course.cover_url || "https://images.unsplash.com/photo-1516321318423-f06f85e504b3?q=80&w=1000"} alt={course.title} className="aspect-[16/9] w-full rounded-md object-cover" />
        <div className="flex flex-col items-start gap-4">
          <h1 className="mt-2 font-display text-3xl text-ink">{course.title}</h1>
          <p className="leading-7 text-ink-soft">{course.description}</p>
          {isCourseManager && (
            <Dialog open={isCourseEditOpen} onOpenChange={(open) => {
              setIsCourseEditOpen(open)
              if (open) {
                setEditCourseTitle(course.title)
                setEditCourseDescription(course.description)
                setEditCourseCover(course.cover_url)
              }
            }}>
              <DialogTrigger asChild><Button type="button" variant="outline">Редактировать курс</Button></DialogTrigger>
              <DialogContent>
                <DialogHeader><DialogTitle>Редактирование курса</DialogTitle></DialogHeader>
                <form onSubmit={(event) => { event.preventDefault(); updateCourseMutation.mutate() }} className="mt-4 flex flex-col gap-4">
                  <Input aria-label="Название курса" value={editCourseTitle} onChange={(event) => setEditCourseTitle(event.target.value)} required />
                  <textarea aria-label="Описание курса" className="rounded border border-line p-3 text-sm" rows={4} value={editCourseDescription} onChange={(event) => setEditCourseDescription(event.target.value)} required />
                  <Input aria-label="Ссылка на обложку" value={editCourseCover} onChange={(event) => setEditCourseCover(event.target.value)} />
                  <Button type="submit" disabled={updateCourseMutation.isPending}>Сохранить</Button>
                </form>
              </DialogContent>
            </Dialog>
          )}
          {isStudent && (
            <div className="flex flex-col items-start gap-2">
              <Button
                type="button"
                variant={isEnrolled ? "outline" : "primary"}
                disabled={!user?.is_verified || isEnrolled || enrollMutation.isPending || enrollmentsQuery.isLoading}
                onClick={() => enrollMutation.mutate()}
              >
                {isEnrolled ? "Вы записаны на курс" : !user?.is_verified ? "Привяжите Telegram для записи" : enrollMutation.isPending ? "Записываем..." : "Записаться на курс"}
              </Button>
              {enrollmentsQuery.isError && (
                <p className="text-sm text-danger" role="alert">Не удалось проверить запись на курс. Обновите страницу.</p>
              )}
            </div>
          )}
          {canAccessChat && (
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
          {isCourseManager && (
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
            <CourseModuleCard
              key={module.id}
              courseID={id}
              module={module}
              number={module.order_index || index + 1}
              canManage={isCourseManager}
              canViewMaterials={canAccessChat}
              isDeleting={deleteModuleMutation.isPending}
              onEdit={() => {
                setEditingModule(module)
                setEditingModuleTitle(module.title)
                setEditingModuleContent(module.content)
                setEditingModuleOrder(String(module.order_index))
              }}
              onDelete={() => {
                if (window.confirm("Удалить модуль?")) deleteModuleMutation.mutate(module.id)
              }}
            />
          ))}
        </div>
      </section>

      {user && (
        <section className="flex flex-col gap-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <h2 className="font-display text-2xl text-ink">Объявления курса</h2>
            {isCourseManager && (
              <form className="flex w-full gap-2 sm:max-w-xl" onSubmit={(event) => {
                event.preventDefault()
                createAnnouncementMutation.mutate()
              }}>
                <Input aria-label="Новое объявление" placeholder="Написать объявление участникам..." value={announcementBody} onChange={(event) => setAnnouncementBody(event.target.value)} required maxLength={10000} />
                <Button type="submit" disabled={createAnnouncementMutation.isPending}>Опубликовать</Button>
              </form>
            )}
          </div>
          {announcementsQuery.isLoading && <p className="text-sm text-ink-faint">Загрузка объявлений...</p>}
          {announcementsQuery.isError && <p className="text-sm text-danger" role="alert">Не удалось загрузить объявления.</p>}
          {isStudent && !enrollmentsQuery.isLoading && !enrollmentsQuery.isError && !isEnrolled && (
            <p className="text-sm text-ink-faint">Запишитесь на курс, чтобы видеть объявления.</p>
          )}
          {announcementsQuery.data?.length === 0 && <p className="text-sm text-ink-faint">Объявлений пока нет.</p>}
          {announcementsQuery.data?.map((announcement) => (
            <Card key={announcement.id}>
              <CardContent className="p-5">
                <p className="whitespace-pre-wrap text-sm leading-6 text-ink">{announcement.body}</p>
                <time className="mt-3 block text-xs text-ink-faint" dateTime={announcement.created_at}>
                  {new Date(announcement.created_at).toLocaleString("ru-RU")}
                </time>
              </CardContent>
            </Card>
          ))}
        </section>
      )}

      {/* Секция Заданий */}
      <section className="flex flex-col gap-4">
        <div className="flex items-center justify-between">
          <h2 className="font-display text-2xl text-ink">Задания</h2>
          {isCourseManager && (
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
          {assignmentsQuery.data?.map((assignment) => {
            const submissions = mySubmissionsQuery.data?.filter((item) => item.assignment_id === assignment.id) ?? []
            const isPastDeadline = Date.now() > new Date(assignment.deadline).getTime()
            return (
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
                  {isStudent && isEnrolled && submissions.length === 0 && !isPastDeadline ? (
                    <Button variant="primary" onClick={() => { setActiveAssignmentId(assignment.id); setIsSubmitOpen(true); }}>Сдать работу</Button>
                  ) : isStudent && isEnrolled && submissions.length === 0 ? (
                    <span className="text-sm text-danger">Срок сдачи истёк</span>
                  ) : isStudent && submissions.length > 0 ? (
                    <span className="text-sm text-pine">Работа отправлена</span>
                  ) : isStudent ? (
                    <span className="text-sm text-ink-faint">Запишитесь на курс, чтобы сдавать задания</span>
                  ) : isCourseManager ? (
                    <Button variant="outline" onClick={() => { setActiveAssignmentId(assignment.id); setIsGradeOpen(true); }}>Проверить работы</Button>
                  ) : (
                    <Link className="text-sm font-medium text-pine underline" to="/login">Войдите, чтобы продолжить</Link>
                  )}
                </div>
              </CardContent>
              {isStudent && submissions.length > 0 && (
                <CardContent className="border-t border-line pt-4">
                  <h4 className="text-sm font-medium text-ink">Мои отправки</h4>
                  {submissions.map((submission) => (
                    <div key={submission.id} className="mt-3 rounded bg-muted p-3 text-sm">
                      <p className="text-ink-soft">{submission.content}</p>
                      {submission.score === null ? (
                        <p className="mt-2 text-ink-faint">Ожидает проверки</p>
                      ) : (
                        <p className="mt-2 font-medium text-pine">Оценка: {submission.score} / {assignment.max_score}</p>
                      )}
                      {submission.feedback && <p className="mt-1 text-ink-soft">Комментарий: {submission.feedback}</p>}
                    </div>
                  ))}
                </CardContent>
              )}
            </Card>
            )
          })}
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

      <Dialog open={!!editingModule} onOpenChange={(open) => { if (!open) setEditingModule(null) }}>
        <DialogContent>
          <DialogHeader><DialogTitle>Редактирование модуля</DialogTitle></DialogHeader>
          <form onSubmit={(event) => {
            event.preventDefault()
            if (!editingModule) return
            updateModuleMutation.mutate({
              module_id: editingModule.id,
              title: editingModuleTitle,
              content: editingModuleContent,
              order_index: Number(editingModuleOrder),
            })
          }} className="mt-4 flex flex-col gap-4">
            <Input aria-label="Название модуля" value={editingModuleTitle} onChange={(event) => setEditingModuleTitle(event.target.value)} required />
            <textarea aria-label="Содержание модуля" className="rounded border border-line p-3 text-sm" rows={6} value={editingModuleContent} onChange={(event) => setEditingModuleContent(event.target.value)} required />
            <Input aria-label="Порядок модуля" type="number" min={0} value={editingModuleOrder} onChange={(event) => setEditingModuleOrder(event.target.value)} required />
            <Button type="submit" disabled={updateModuleMutation.isPending}>Сохранить модуль</Button>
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

function CourseModuleCard({
  courseID,
  module,
  number,
  canManage,
  canViewMaterials,
  isDeleting,
  onEdit,
  onDelete,
}: {
  courseID: string
  module: Module
  number: number
  canManage: boolean
  canViewMaterials: boolean
  isDeleting: boolean
  onEdit: () => void
  onDelete: () => void
}) {
  const queryClient = useQueryClient()
  const fileInput = useRef<HTMLInputElement>(null)
  const materialsQuery = useQuery({
    queryKey: ["materials", courseID, module.id],
    queryFn: () => apiClient.get<CourseMaterial[]>(`/courses/${courseID}/modules/${module.id}/materials`),
    enabled: canViewMaterials,
  })
  const uploadMutation = useMutation({
    mutationFn: (file: File) => {
      const payload = new FormData()
      payload.append("file", file)
      return apiClient.upload<CourseMaterial>(`/courses/${courseID}/modules/${module.id}/materials`, payload)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["materials", courseID, module.id] })
      if (fileInput.current) fileInput.current.value = ""
      toast.success("Материал добавлен")
    },
    onError: (error) => {
      if (error instanceof ApiError) {
        const body = error.body
        if (typeof body === "object" && body !== null && "error" in body && typeof body.error === "string") {
          toast.error(`Не удалось загрузить материал: ${body.error}`)
          return
        }
        toast.error(`Не удалось загрузить материал (HTTP ${error.status})`)
        return
      }
      toast.error("Не удалось загрузить материал. Проверьте формат и размер (до 10 МБ).")
    },
  })

  async function downloadMaterial(material: CourseMaterial) {
    try {
      const file = await apiClient.download(`/courses/${courseID}/modules/${module.id}/materials/${material.id}`)
      const url = URL.createObjectURL(file)
      const link = document.createElement("a")
      link.href = url
      link.download = material.file_name
      link.click()
      window.setTimeout(() => URL.revokeObjectURL(url), 1000)
    } catch {
      toast.error("Не удалось скачать материал")
    }
  }

  return (
    <Card>
      <CardContent className="flex gap-4 p-5">
        <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded bg-pine-50 text-sm font-medium text-pine">{number}</span>
        <div className="min-w-0 flex-1">
          <h3 className="font-display text-lg text-ink">{module.title}</h3>
          {/^https?:\/\//i.test(module.content) ? (
            <a className="mt-1 block break-all text-sm text-pine underline" href={module.content} target="_blank" rel="noreferrer">Открыть материал по ссылке</a>
          ) : (
            <p className="mt-1 whitespace-pre-wrap text-sm leading-6 text-ink-soft">{module.content}</p>
          )}
          <div className="mt-3 flex flex-col gap-2">
            {materialsQuery.data?.map((material) => (
              <button key={material.id} type="button" className="text-left text-sm text-pine underline" onClick={() => downloadMaterial(material)}>
                {material.file_name} ({Math.ceil(material.file_size / 1024)} КБ)
              </button>
            ))}
            {materialsQuery.isError && <p className="text-xs text-danger">Не удалось загрузить список файлов.</p>}
            {canManage && (
              <>
                <input ref={fileInput} type="file" accept=".pdf,.png,.jpg,.jpeg,.webp,.txt" className="hidden" onChange={(event) => {
                  const file = event.target.files?.[0]
                  if (file) uploadMutation.mutate(file)
                }} />
                <Button type="button" variant="outline" size="sm" className="w-fit" disabled={uploadMutation.isPending} onClick={() => fileInput.current?.click()}>
                  {uploadMutation.isPending ? "Загрузка файла..." : "Добавить файл"}
                </Button>
              </>
            )}
          </div>
        </div>
        {canManage && (
          <div className="flex shrink-0 flex-col gap-2">
            <Button type="button" variant="outline" size="sm" onClick={onEdit}>Изменить</Button>
            <Button type="button" variant="destructive" size="sm" disabled={isDeleting} onClick={onDelete}>Удалить</Button>
          </div>
        )}
      </CardContent>
    </Card>
  )
}