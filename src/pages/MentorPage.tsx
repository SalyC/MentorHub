import { useState } from "react"
import { Link } from "react-router-dom"
import { Card, CardContent } from "@/components/ui/Card"
import { ClipboardList, BookOpen, Plus, Trash2, Clock, ArrowUpRight } from "lucide-react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/lib/apiClient"
import { useAuthStore } from "@/store/authStore"
import { Input } from "@/components/ui/Input"
import { Button } from "@/components/ui/Button"
import { toast } from "sonner"
import type { Course, Submission } from "@/types"
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/Dialog"

export function MentorPage() {
  const user = useAuthStore((state) => state.user)
  const queryClient = useQueryClient()

  const [title, setTitle] = useState("")
  const [description, setDescription] = useState("")
  const [coverUrl, setCoverUrl] = useState("")
  const [isOpen, setIsOpen] = useState(false)

  const myCoursesQuery = useQuery({
    queryKey: ["my-courses", user?.id],
    queryFn: () => apiClient.get<Course[]>(`/courses?mentor_id=${user?.id}`),
    enabled: !!user?.id,
  })

  const pendingSubmissionsQuery = useQuery({
    queryKey: ["submissions", "pending", user?.id],
    queryFn: () => apiClient.get<Submission[]>("/submissions/pending"),
    enabled: user?.role === "mentor",
  })

  const createCourseMutation = useMutation({
    mutationFn: (payload: { title: string; description: string; cover_url: string }) =>
      apiClient.post("/courses", payload),
    onSuccess: () => {
      setTitle("")
      setDescription("")
      setCoverUrl("")
      setIsOpen(false)
      
      queryClient.invalidateQueries({ queryKey: ["courses"] })
      queryClient.invalidateQueries({ queryKey: ["my-courses"] }) 
      
      toast.success("Курс успешно создан!")
    },
    onError: () => {
      toast.error("Ошибка при создании курса. Проверьте права.")
    },
  })

  const deleteCourseMutation = useMutation({
    mutationFn: (courseID: string) => apiClient.delete(`/courses/${courseID}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["courses"] })
      queryClient.invalidateQueries({ queryKey: ["my-courses"] })
      toast.success("Курс удалён")
    },
    onError: () => toast.error("Не удалось удалить курс"),
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    createCourseMutation.mutate({ title, description, cover_url: coverUrl })
  }

  if (user?.role !== "mentor" && user?.role !== "admin") {
    return <p className="text-danger">У вас нет прав для доступа к кабинету ментора.</p>
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between">
        <h1 className="font-display text-2xl text-ink">Кабинет ментора</h1>

        <Dialog open={isOpen} onOpenChange={setIsOpen}>
          <DialogTrigger asChild>
            <Button className="gap-2">
              <Plus className="h-4 w-4" /> Создать курс
            </Button>
          </DialogTrigger>
          <DialogContent className="sm:max-w-[425px]">
            <DialogHeader>
              <DialogTitle>Новый курс</DialogTitle>
            </DialogHeader>
            <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-4">
              <Input
                placeholder="Название курса"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                required
              />
              <Input
                placeholder="Описание курса"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                required
              />
              <Input
                placeholder="Ссылка на обложку (URL)"
                value={coverUrl}
                onChange={(e) => setCoverUrl(e.target.value)}
              />
              <Button
                type="submit"
                disabled={createCourseMutation.isPending}
                className="mt-2"
              >
                {createCourseMutation.isPending ? "Создание..." : "Создать"}
              </Button>
            </form>
          </DialogContent>
        </Dialog>
      </div>

      {/* СЕКЦИЯ: Мои курсы */}
      <section className="flex flex-col gap-3">
        <h2 className="font-display text-lg text-ink">Мои курсы</h2>
        
        {myCoursesQuery.isLoading && (
          <p className="text-sm text-ink-faint">Загрузка курсов...</p>
        )}

        {myCoursesQuery.isSuccess && myCoursesQuery.data?.length === 0 && (
          <Card>
            <CardContent className="flex items-center gap-3 p-6 text-sm text-ink-faint">
              <BookOpen className="h-5 w-5" />
              У вас пока нет курсов. Создайте первый!
            </CardContent>
          </Card>
        )}

        {myCoursesQuery.isSuccess && myCoursesQuery.data && myCoursesQuery.data.length > 0 && (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {myCoursesQuery.data.map((course) => (
              <Card key={course.id} className="group h-full overflow-hidden transition-shadow hover:shadow-md">
                <Link to={`/courses/${course.id}`}>
                  <img
                    src={course.cover_url || "https://images.unsplash.com/photo-1516321318423-f06f85e504b3?q=80&w=1000&auto=format&fit=crop"}
                    alt={course.title}
                    className="aspect-[16/9] w-full object-cover"
                  />
                  <CardContent className="p-4">
                    <h3 className="font-display text-lg text-ink group-hover:text-pine">
                      {course.title}
                    </h3>
                    <p className="mt-1 line-clamp-2 text-sm text-ink-soft">
                      {course.description}
                    </p>
                  </CardContent>
                </Link>
                <div className="px-4 pb-4">
                  <Button
                    type="button"
                    variant="destructive"
                    size="sm"
                    className="gap-2"
                    disabled={deleteCourseMutation.isPending}
                    onClick={() => {
                      if (window.confirm("Удалить этот курс?")) deleteCourseMutation.mutate(course.id)
                    }}
                  >
                    <Trash2 className="h-4 w-4" /> Удалить курс
                  </Button>
                </div>
              </Card>
            ))}
          </div>
        )}
      </section>

      {/* СЕКЦИЯ: Решения на проверке */}
      <section className="flex flex-col gap-3 mt-4">
        <div className="flex items-center justify-between gap-3">
          <h2 className="font-display text-lg text-ink">Решения на проверке</h2>
          {pendingSubmissionsQuery.data && pendingSubmissionsQuery.data.length > 0 && (
            <span className="rounded-full bg-ochre-50 px-2.5 py-1 text-xs font-semibold text-ochre-700">
              {pendingSubmissionsQuery.data.length}
            </span>
          )}
        </div>

        {pendingSubmissionsQuery.isLoading && (
          <p className="text-sm text-ink-faint" role="status">Загружаем очередь проверки...</p>
        )}
        {pendingSubmissionsQuery.isError && (
          <div className="flex flex-wrap items-center gap-3 text-sm text-danger" role="alert">
            <span>Не удалось загрузить очередь проверки.</span>
            <Button type="button" variant="outline" size="sm" onClick={() => pendingSubmissionsQuery.refetch()}>
              Повторить
            </Button>
          </div>
        )}
        {pendingSubmissionsQuery.isSuccess && pendingSubmissionsQuery.data.length === 0 && (
          <Card>
            <CardContent className="flex items-center gap-3 p-6 text-sm text-ink-faint">
              <ClipboardList className="h-5 w-5" />
              Сейчас нет работ, ожидающих оценки.
            </CardContent>
          </Card>
        )}
        {pendingSubmissionsQuery.data?.map((submission) => (
          <Card key={submission.id}>
            <CardContent className="flex flex-col gap-3 p-5 sm:flex-row sm:items-start sm:justify-between">
              <div className="min-w-0">
                <p className="font-display text-base text-ink">
                  {submission.assignment_title || "Работа"}{submission.course_title ? ` · ${submission.course_title}` : ""}
                </p>
                <p className="mt-1 text-xs text-ink-faint">Студент: {submission.student_id}</p>
                <p className="mt-2 flex items-center gap-1 text-xs text-ink-faint">
                  <Clock className="h-3 w-3" />
                  Отправлено: {new Date(submission.submitted_at).toLocaleString("ru-RU")}
                </p>
                <p className="mt-3 whitespace-pre-wrap break-words rounded bg-muted p-3 text-sm text-ink-soft">
                  {submission.content}
                </p>
              </div>
              {submission.course_id && (
                <Button asChild variant="outline" size="sm" className="shrink-0">
                  <Link to={`/courses/${submission.course_id}?review=${submission.assignment_id}`}>
                    Перейти к проверке <ArrowUpRight className="h-4 w-4" />
                  </Link>
                </Button>
              )}
            </CardContent>
          </Card>
        ))}
      </section>
    </div>
  )
}