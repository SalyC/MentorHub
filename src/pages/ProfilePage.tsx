import { useEffect, useRef, useState } from "react"
import { Link } from "react-router-dom"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Bell, Send, ShieldCheck, UserRound } from "lucide-react"
import { toast } from "sonner"
import { apiClient } from "@/lib/apiClient"
import { useAuthStore } from "@/store/authStore"
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/Card"
import { Button } from "@/components/ui/Button"
import { Input } from "@/components/ui/Input"
import type { Course, Notification, User } from "@/types"

type ProfileResponse = User & {
  telegram_linked: boolean
  first_name: string
  last_name: string
  avatar_url: string
  is_verified: boolean
  profile_stats: {
    enrolled_courses_count: number
    completed_courses_count: number
    mentor_courses_count: number
  }
}

export function ProfilePage() {
  const setSession = useAuthStore((state) => state.setSession)
  const accessToken = useAuthStore((state) => state.accessToken)
  const sessionUser = useAuthStore((state) => state.user)
  const queryClient = useQueryClient()
  const fileRef = useRef<HTMLInputElement>(null)
  const [telegramLink, setTelegramLink] = useState<{ code: string; bot_url: string } | null>(null)

  const profileQuery = useQuery({
    queryKey: ["auth", "me"],
    queryFn: () => apiClient.get<ProfileResponse>("/auth/me"),
    enabled: !!sessionUser,
    refetchInterval: (query) =>
      telegramLink && !query.state.data?.is_verified ? 5000 : false,
  })

  const profile = profileQuery.data
  const [firstName, setFirstName] = useState<string | null>(null)
  const [lastName, setLastName] = useState<string | null>(null)

  const profileMutation = useMutation({
    mutationFn: (payload: { first_name: string; last_name: string; avatar_url: string }) =>
      apiClient.put<ProfileResponse>("/auth/me", payload),
    onSuccess: (data) => {
      queryClient.setQueryData(["auth", "me"], data)
      queryClient.invalidateQueries({ queryKey: ["auth", "me"] })
      toast.success("Профиль сохранён")
    },
    onError: () => toast.error("Не удалось сохранить профиль"),
  })

  const telegramMutation = useMutation({
    mutationFn: () => apiClient.get<{ code: string; bot_url: string }>("/auth/telegram/link"),
    onSuccess: (data) => setTelegramLink(data),
  })

  const enrollmentsQuery = useQuery({
    queryKey: ["course-enrollments", "mine"],
    queryFn: () => apiClient.get<string[]>("/courses/enrollments/mine"),
    enabled: sessionUser?.role === "student",
  })
  const coursesQuery = useQuery({
    queryKey: ["courses"],
    queryFn: () => apiClient.get<Course[]>("/courses"),
  })
  const notificationsQuery = useQuery({
    queryKey: ["auth", "notifications"],
    queryFn: () => apiClient.get<Notification[]>("/auth/notifications"),
    enabled: !!sessionUser,
  })
  const markNotificationReadMutation = useMutation({
    mutationFn: (id: string) => apiClient.put(`/auth/notifications/${id}/read`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["auth", "notifications"] }),
    onError: () => toast.error("Не удалось отметить уведомление прочитанным"),
  })

  useEffect(() => {
    if (!profile || !accessToken || !sessionUser) return
    const profileName = [profile.first_name, profile.last_name].filter(Boolean).join(" ")
    const nextUser: User = {
      ...sessionUser,
      ...profile,
      name: profileName || sessionUser.name,
      avatarUrl: profile.avatar_url,
      telegramLinked: profile.telegram_linked,
    }
    if (
      sessionUser.is_verified !== nextUser.is_verified ||
      sessionUser.telegramLinked !== nextUser.telegramLinked ||
      sessionUser.first_name !== nextUser.first_name ||
      sessionUser.last_name !== nextUser.last_name ||
      sessionUser.avatar_url !== nextUser.avatar_url
    ) {
      setSession(nextUser, accessToken)
    }
  }, [accessToken, profile, sessionUser, setSession])

  if (!sessionUser) return null

  const displayProfile = profile ?? sessionUser
  const effectiveFirstName = firstName ?? displayProfile.first_name ?? ""
  const effectiveLastName = lastName ?? displayProfile.last_name ?? ""
  const enrolledCourses = coursesQuery.data?.filter((course) =>
    enrollmentsQuery.data?.includes(course.id),
  ) ?? []
  const mentorCourses = coursesQuery.data?.filter((course) =>
    course.mentor_id === sessionUser.id,
  ) ?? []

  async function handleAvatar(file?: File) {
    if (!file) return
    if (!file.type.startsWith("image/")) {
      toast.error("Выберите файл изображения")
      return
    }
    if (file.size > 5_000_000) {
      toast.error("Исходный файл должен быть меньше 5 МБ")
      return
    }
    try {
      const image = await createImageBitmap(file)
      const canvas = document.createElement("canvas")
      const scale = Math.min(1, 256 / Math.max(image.width, image.height))
      canvas.width = Math.max(1, Math.round(image.width * scale))
      canvas.height = Math.max(1, Math.round(image.height * scale))
      const context = canvas.getContext("2d")
      if (!context) throw new Error("Canvas context is unavailable")
      context.drawImage(image, 0, 0, canvas.width, canvas.height)
      image.close()
      const avatarUrl = canvas.toDataURL("image/jpeg", 0.8)
      if (avatarUrl.length > 400_000) {
        toast.error("Не удалось сжать изображение до допустимого размера")
        return
      }
      profileMutation.mutate({
        first_name: effectiveFirstName,
        last_name: effectiveLastName,
        avatar_url: avatarUrl,
      })
    } catch {
      toast.error("Не удалось обработать изображение")
    }
  }

  function saveNames() {
    profileMutation.mutate({
      first_name: effectiveFirstName,
      last_name: effectiveLastName,
      avatar_url: displayProfile.avatar_url ?? "",
    })
  }

  const stats = displayProfile.profile_stats
  const isVerified = displayProfile.is_verified ?? false

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6">
      <div className="flex items-center gap-4">
        <div className="relative h-24 w-24 shrink-0 overflow-hidden rounded-full border border-line bg-muted">
          {displayProfile.avatar_url ? (
            <img src={displayProfile.avatar_url} alt="Аватар пользователя" className="h-full w-full object-cover" />
          ) : (
            <UserRound className="m-auto h-12 w-12 translate-y-6 text-ink-faint" aria-hidden="true" />
          )}
        </div>
        <div>
          <h1 className="font-display text-3xl text-ink">
            {[effectiveFirstName, effectiveLastName].filter(Boolean).join(" ") || sessionUser.email}
          </h1>
          <div className="mt-2 flex flex-wrap gap-2">
            <span className="rounded bg-pine-50 px-2 py-1 text-xs font-medium text-pine">
              {sessionUser.role === "student" ? "Студент" : sessionUser.role === "mentor" ? "Ментор" : "Администратор"}
            </span>
            <span className={`rounded px-2 py-1 text-xs font-medium ${isVerified ? "bg-pine-50 text-pine" : "bg-ochre-50 text-ochre-700"}`}>
              {isVerified ? "Аккаунт верифицирован" : "Аккаунт не верифицирован"}
            </span>
          </div>
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <StatCard label="Записано курсов" value={stats?.enrolled_courses_count ?? enrolledCourses.length} />
        <StatCard label="Пройдено курсов" value={stats?.completed_courses_count ?? 0} />
        <StatCard
          label={sessionUser.role === "mentor" ? "Создано курсов" : "Статус"}
          value={sessionUser.role === "mentor" ? (stats?.mentor_courses_count ?? mentorCourses.length) : "Активен"}
        />
      </div>

      <Card>
        <CardHeader><CardTitle>Личные данные</CardTitle></CardHeader>
        <CardContent className="grid gap-4 sm:grid-cols-2">
          <div className="flex flex-col gap-1.5">
            <label className="text-sm font-medium text-ink" htmlFor="first-name">Имя</label>
            <Input id="first-name" value={effectiveFirstName} onChange={(event) => setFirstName(event.target.value)} />
          </div>
          <div className="flex flex-col gap-1.5">
            <label className="text-sm font-medium text-ink" htmlFor="last-name">Фамилия</label>
            <Input id="last-name" value={effectiveLastName} onChange={(event) => setLastName(event.target.value)} />
          </div>
          <div className="sm:col-span-2 flex flex-wrap gap-3">
            <input ref={fileRef} type="file" accept="image/png,image/jpeg,image/webp" className="hidden" onChange={(event) => handleAvatar(event.target.files?.[0])} />
            <Button type="button" variant="outline" onClick={() => fileRef.current?.click()} disabled={profileMutation.isPending}>
              Изменить аватарку
            </Button>
            <Button type="button" onClick={saveNames} disabled={profileMutation.isPending}>
              Сохранить данные
            </Button>
          </div>
          <p className="sm:col-span-2 text-sm text-ink-faint">Email: {sessionUser.email}</p>
        </CardContent>
      </Card>

      <Card>
        <CardHeader><CardTitle>Telegram</CardTitle></CardHeader>
        <CardContent className="flex flex-col gap-3">
          {isVerified ? (
            <p className="flex items-center gap-2 text-sm text-pine"><ShieldCheck className="h-4 w-4" /> Telegram привязан. Аккаунт подтверждён.</p>
          ) : (
            <>
              <p className="text-sm text-ink-soft">Привяжите Telegram для верификации и записи на курсы.</p>
              {telegramLink ? (
                <p className="text-sm text-ink">
                  Код: <strong>{telegramLink.code}</strong>{" "}
                  <a className="font-medium text-pine underline" href={telegramLink.bot_url} target="_blank" rel="noreferrer">Открыть Telegram</a>
                </p>
              ) : (
                <Button type="button" size="sm" variant="outline" onClick={() => telegramMutation.mutate()} disabled={telegramMutation.isPending}>
                  <Send className="h-4 w-4" /> Привязать Telegram
                </Button>
              )}
            </>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader><CardTitle className="flex items-center gap-2"><Bell className="h-4 w-4" /> Уведомления</CardTitle></CardHeader>
        <CardContent className="flex flex-col gap-3">
          {notificationsQuery.isLoading && <p className="text-sm text-ink-faint">Загрузка уведомлений...</p>}
          {notificationsQuery.isError && <p className="text-sm text-danger" role="alert">Не удалось загрузить уведомления.</p>}
          {notificationsQuery.data?.length === 0 && <p className="text-sm text-ink-faint">Новых уведомлений пока нет.</p>}
          {notificationsQuery.data?.map((notification) => (
            <div key={notification.id} className={`rounded border p-4 ${notification.read_at ? "border-line" : "border-pine bg-pine-50/40"}`}>
              <div className="flex items-start justify-between gap-3">
                <div>
                  <p className="font-medium text-ink">{notification.title}</p>
                  <p className="mt-1 whitespace-pre-wrap text-sm text-ink-soft">{notification.body}</p>
                  <time className="mt-2 block text-xs text-ink-faint" dateTime={notification.created_at}>
                    {new Date(notification.created_at).toLocaleString("ru-RU")}
                  </time>
                  {notification.link && <Link className="mt-2 inline-block text-sm text-pine underline" to={notification.link}>Открыть</Link>}
                </div>
                {!notification.read_at && (
                  <Button type="button" size="sm" variant="outline" disabled={markNotificationReadMutation.isPending} onClick={() => markNotificationReadMutation.mutate(notification.id)}>
                    Прочитано
                  </Button>
                )}
              </div>
            </div>
          ))}
        </CardContent>
      </Card>

      {sessionUser.role === "student" && (
        <Card>
          <CardHeader><CardTitle>Мои курсы</CardTitle></CardHeader>
          <CardContent className="grid gap-3 sm:grid-cols-2">
            {enrolledCourses.length === 0 ? (
              <p className="text-sm text-ink-faint">Вы ещё не записаны ни на один курс.</p>
            ) : enrolledCourses.map((course) => (
              <Link key={course.id} to={`/courses/${course.id}`} className="rounded border border-line p-4 hover:border-pine">
                <p className="font-medium text-ink">{course.title}</p>
                <p className="mt-1 line-clamp-2 text-sm text-ink-soft">{course.description}</p>
              </Link>
            ))}
          </CardContent>
        </Card>
      )}

      {sessionUser.role === "mentor" && (
        <Card>
          <CardHeader><CardTitle>Мои курсы</CardTitle></CardHeader>
          <CardContent className="grid gap-3 sm:grid-cols-2">
            {mentorCourses.length === 0 ? (
              <p className="text-sm text-ink-faint">У вас пока нет курсов.</p>
            ) : mentorCourses.map((course) => (
              <Link key={course.id} to={`/courses/${course.id}`} className="rounded border border-line p-4 hover:border-pine">
                <p className="font-medium text-ink">{course.title}</p>
                <p className="mt-1 line-clamp-2 text-sm text-ink-soft">{course.description}</p>
              </Link>
            ))}
          </CardContent>
        </Card>
      )}
    </div>
  )
}

function StatCard({ label, value }: { label: string; value: number | string }) {
  return (
    <Card><CardContent className="p-5"><p className="text-sm text-ink-faint">{label}</p><p className="mt-1 font-display text-2xl text-ink">{value}</p></CardContent></Card>
  )
}
