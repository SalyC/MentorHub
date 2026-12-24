import { useState } from "react"
import { Navigate } from "react-router-dom"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ShieldCheck, Users, Trash2 } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/Button"
import { Card, CardContent } from "@/components/ui/Card"
import { cn } from "@/lib/utils"
import { apiClient } from "@/lib/apiClient"
import { useAuthStore } from "@/store/authStore"
import type { UserRole } from "@/types"

interface AdminUser {
  id: string
  email: string
  role: UserRole
  is_blocked: boolean
  created_at: string
  telegram_linked: boolean
}

interface AdminStats {
  users_count: number
  courses_count: number
  assignments_count: number
  submissions_count: number
  chat_messages_count: number
}

interface AdminCourse {
  id: string
  mentor_id: string
  title: string
  description: string
  cover_url: string
}

const usersQueryKey = ["admin", "users"] as const
const statsQueryKey = ["admin", "stats"] as const

const ROLE_LABELS: Record<UserRole, string> = {
  student: "Студент",
  mentor: "Ментор",
  admin: "Администратор",
}

const STAT_LABELS: { key: keyof AdminStats; label: string }[] = [
  { key: "users_count", label: "Пользователи" },
  { key: "courses_count", label: "Курсы" },
  { key: "assignments_count", label: "Задания" },
  { key: "submissions_count", label: "Работы" },
  { key: "chat_messages_count", label: "Сообщения" },
]

export function AdminPage() {
  const user = useAuthStore((state) => state.user)
  const queryClient = useQueryClient()
  const [search, setSearch] = useState("")

  const usersQuery = useQuery({
    queryKey: usersQueryKey,
    queryFn: () => apiClient.get<AdminUser[]>("/auth/admin/users"),
  })
  const statsQuery = useQuery({
    queryKey: statsQueryKey,
    queryFn: () => apiClient.get<AdminStats>("/auth/admin/stats"),
  })
  const coursesQuery = useQuery({
    queryKey: ["admin", "courses"],
    queryFn: () => apiClient.get<AdminCourse[]>("/courses"),
  })

  const roleMutation = useMutation({
    mutationFn: ({ id, role }: { id: string; role: UserRole }) =>
      apiClient.put(`/auth/admin/users/${id}/role`, { role }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: usersQueryKey })
      toast.success("Роль пользователя обновлена")
    },
    onError: () => toast.error("Не удалось обновить роль"),
  })
  const blockMutation = useMutation({
    mutationFn: ({ id, blocked }: { id: string; blocked: boolean }) =>
      apiClient.put(`/auth/admin/users/${id}/block`, { blocked }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: usersQueryKey })
      toast.success("Статус пользователя обновлён")
    },
    onError: () => toast.error("Не удалось изменить статус"),
  })
  const deleteCourseMutation = useMutation({
    mutationFn: (courseID: string) => apiClient.delete(`/courses/${courseID}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["admin", "courses"] })
      queryClient.invalidateQueries({ queryKey: ["courses"] })
      toast.success("Курс удалён")
    },
    onError: () => toast.error("Не удалось удалить курс"),
  })
  const assignMentorMutation = useMutation({
    mutationFn: ({ courseID, mentorID }: { courseID: string; mentorID: string }) =>
      apiClient.put(`/courses/${courseID}/mentor`, { mentor_id: mentorID }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["admin", "courses"] })
      toast.success("Ментор курса назначен")
    },
    onError: () => toast.error("Не удалось назначить ментора"),
  })

  if (user?.role !== "admin") {
    return <Navigate to="/" replace />
  }

  const filteredUsers = usersQuery.data?.filter((item) =>
    item.email.toLocaleLowerCase().includes(search.toLocaleLowerCase()),
  )

  return (
    <div className="flex flex-col gap-6">
      <header>
        <div className="flex items-center gap-2">
          <ShieldCheck className="h-6 w-6 text-pine" aria-hidden="true" />
          <h1 className="font-display text-3xl text-ink">Админ-панель</h1>
        </div>
        <p className="mt-2 text-sm text-ink-soft">Управление реальными аккаунтами MentorHub.</p>
      </header>

      <section aria-label="Статистика платформы" className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
        {STAT_LABELS.map(({ key, label }) => (
          <Card key={key}>
            <CardContent className="p-4">
              <p className="text-sm text-ink-faint">{label}</p>
              {statsQuery.isLoading ? (
                <p className="mt-2 h-7 animate-pulse rounded bg-muted" aria-label="Загрузка" />
              ) : (
                <p className="mt-1 font-display text-2xl text-ink">{statsQuery.data?.[key] ?? "—"}</p>
              )}
            </CardContent>
          </Card>
        ))}
        {statsQuery.isError && (
          <div className="col-span-full flex items-center gap-3 text-sm text-danger" role="alert">
            <span>Не удалось загрузить статистику.</span>
            <Button type="button" variant="outline" size="sm" onClick={() => statsQuery.refetch()}>
              Повторить
            </Button>
          </div>
        )}
      </section>

      <section className="flex flex-col gap-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="flex items-center gap-2 font-display text-xl text-ink">
            <Users className="h-5 w-5 text-pine" aria-hidden="true" />
            Пользователи
          </h2>
          <input
            type="search"
            aria-label="Поиск пользователей по email"
            placeholder="Найти по email"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            className="h-10 w-full rounded border border-line bg-card px-3 text-sm sm:w-72"
          />
        </div>

        {usersQuery.isLoading && <p className="text-sm text-ink-faint" role="status">Загружаем пользователей...</p>}
        {usersQuery.isError && (
          <div className="flex flex-wrap items-center gap-3 rounded border border-danger-50 bg-danger-50 p-4 text-sm text-danger" role="alert">
            <span>Не удалось загрузить пользователей.</span>
            <Button type="button" variant="outline" size="sm" onClick={() => usersQuery.refetch()}>
              Попробовать снова
            </Button>
          </div>
        )}
        {usersQuery.isSuccess && (
          <Card>
            <CardContent className="p-0">
              {filteredUsers?.length === 0 ? (
                <p className="p-6 text-center text-sm text-ink-soft">Пользователи не найдены.</p>
              ) : (
                <>
                  <div className="hidden overflow-x-auto md:block">
                    <table className="w-full text-left text-sm">
                      <thead className="border-b border-line bg-muted text-xs uppercase tracking-wide text-ink-faint">
                        <tr>
                          <th className="px-5 py-3 font-medium">Email</th>
                          <th className="px-5 py-3 font-medium">Роль</th>
                          <th className="px-5 py-3 font-medium">Статус</th>
                          <th className="px-5 py-3 font-medium">Telegram</th>
                          <th className="px-5 py-3 text-right font-medium">Действие</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-line">
                        {filteredUsers?.map((item) => (
                          <UserRow
                            key={item.id}
                            item={item}
                            isSelf={item.id === user.id}
                            isPending={roleMutation.isPending || blockMutation.isPending}
                            onRoleChange={(role) => roleMutation.mutate({ id: item.id, role })}
                            onBlockToggle={() => blockMutation.mutate({ id: item.id, blocked: !item.is_blocked })}
                          />
                        ))}
                      </tbody>
                    </table>
                  </div>
                  <div className="divide-y divide-line md:hidden">
                    {filteredUsers?.map((item) => (
                      <div key={item.id} className="flex flex-col gap-4 p-5">
                        <div>
                          <p className="break-all font-medium text-ink">{item.email}</p>
                          <p className="mt-1 text-xs text-ink-faint">
                            {item.telegram_linked ? "Telegram привязан" : "Telegram не привязан"}
                          </p>
                        </div>
                        <UserControls
                          item={item}
                          isSelf={item.id === user.id}
                          isPending={roleMutation.isPending || blockMutation.isPending}
                          onRoleChange={(role) => roleMutation.mutate({ id: item.id, role })}
                          onBlockToggle={() => blockMutation.mutate({ id: item.id, blocked: !item.is_blocked })}
                        />
                      </div>
                    ))}
                  </div>
                </>
              )}
            </CardContent>
          </Card>
        )}
      </section>

      <section className="flex flex-col gap-4">
        <h2 className="font-display text-xl text-ink">Курсы платформы</h2>
        {coursesQuery.isLoading && <p className="text-sm text-ink-faint">Загружаем курсы...</p>}
        {coursesQuery.isSuccess && (
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {coursesQuery.data.map((course) => (
              <CourseAdminCard
                key={course.id}
                course={course}
                mentors={(usersQuery.data ?? []).filter((item) => item.role === "mentor" && !item.is_blocked)}
                isPending={deleteCourseMutation.isPending || assignMentorMutation.isPending}
                onDelete={() => deleteCourseMutation.mutate(course.id)}
                onAssign={(mentorID) => assignMentorMutation.mutate({ courseID: course.id, mentorID })}
              />
            ))}
          </div>
        )}
      </section>
    </div>
  )
}

function CourseAdminCard({
  course,
  mentors,
  isPending,
  onDelete,
  onAssign,
}: {
  course: AdminCourse
  mentors: AdminUser[]
  isPending: boolean
  onDelete: () => void
  onAssign: (mentorID: string) => void
}) {
  const [mentorID, setMentorID] = useState(course.mentor_id)

  return (
    <Card>
      <CardContent className="flex h-full flex-col gap-3 p-4">
        <div>
          <p className="font-medium text-ink">{course.title}</p>
          <p className="mt-1 line-clamp-2 text-sm text-ink-soft">{course.description}</p>
        </div>
        <label className="text-xs font-medium text-ink-faint" htmlFor={`course-mentor-${course.id}`}>Ответственный ментор</label>
        <div className="flex gap-2">
          <select
            id={`course-mentor-${course.id}`}
            value={mentorID}
            onChange={(event) => setMentorID(event.target.value)}
            className="h-9 min-w-0 flex-1 rounded border border-line bg-card px-2 text-sm"
          >
            {mentors.map((mentor) => (
              <option key={mentor.id} value={mentor.id}>{mentor.email}</option>
            ))}
          </select>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={isPending || !mentorID || mentorID === course.mentor_id}
            onClick={() => onAssign(mentorID)}
          >
            Назначить
          </Button>
        </div>
        <Button
          type="button"
          variant="destructive"
          size="sm"
          className="mt-auto gap-2"
          disabled={isPending}
          onClick={() => {
            if (window.confirm("Удалить этот курс?")) onDelete()
          }}
        >
          <Trash2 className="h-4 w-4" /> Удалить
        </Button>
      </CardContent>
    </Card>
  )
}

function UserRow({
  item,
  isSelf,
  isPending,
  onRoleChange,
  onBlockToggle,
}: {
  item: AdminUser
  isSelf: boolean
  isPending: boolean
  onRoleChange: (role: UserRole) => void
  onBlockToggle: () => void
}) {
  return (
    <tr>
      <td className="px-5 py-4 font-medium text-ink">{item.email}</td>
      <td className="px-5 py-4"><UserControls item={item} isSelf={isSelf} isPending={isPending} onRoleChange={onRoleChange} onBlockToggle={onBlockToggle} roleOnly /></td>
      <td className="px-5 py-4"><StatusLabel blocked={item.is_blocked} /></td>
      <td className="px-5 py-4 text-ink-soft">{item.telegram_linked ? "Привязан" : "Не привязан"}</td>
      <td className="px-5 py-4 text-right">
        <BlockButton item={item} isSelf={isSelf} isPending={isPending} onClick={onBlockToggle} />
      </td>
    </tr>
  )
}

function UserControls({
  item,
  isSelf,
  isPending,
  onRoleChange,
  onBlockToggle,
  roleOnly = false,
}: {
  item: AdminUser
  isSelf: boolean
  isPending: boolean
  onRoleChange: (role: UserRole) => void
  onBlockToggle: () => void
  roleOnly?: boolean
}) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <label className="sr-only" htmlFor={`role-${item.id}`}>Роль пользователя {item.email}</label>
      <select
        id={`role-${item.id}`}
        value={item.role}
        disabled={isSelf || isPending}
        onChange={(event) => onRoleChange(event.target.value as UserRole)}
        className="h-9 rounded border border-line bg-card px-2 text-sm text-ink disabled:opacity-50"
      >
        {Object.entries(ROLE_LABELS).map(([value, label]) => (
          <option key={value} value={value}>{label}</option>
        ))}
      </select>
      {!roleOnly && (
        <>
          <StatusLabel blocked={item.is_blocked} />
          <BlockButton item={item} isSelf={isSelf} isPending={isPending} onClick={onBlockToggle} />
        </>
      )}
    </div>
  )
}

function StatusLabel({ blocked }: { blocked: boolean }) {
  return (
    <span className={cn(
      "inline-flex rounded px-2 py-1 text-xs font-medium",
      blocked ? "bg-danger-50 text-danger" : "bg-pine-50 text-pine",
    )}>
      {blocked ? "Заблокирован" : "Активен"}
    </span>
  )
}

function BlockButton({
  item,
  isSelf,
  isPending,
  onClick,
}: {
  item: AdminUser
  isSelf: boolean
  isPending: boolean
  onClick: () => void
}) {
  return (
    <Button
      type="button"
      variant="outline"
      size="sm"
      disabled={isSelf || isPending}
      onClick={onClick}
    >
      {item.is_blocked ? "Разблокировать" : "Заблокировать"}
    </Button>
  )
}
