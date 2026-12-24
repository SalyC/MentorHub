import { useState } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { apiClient } from "@/lib/apiClient"
import { useAuth } from "@/hooks/useAuth"
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/Card"
import { Button } from "@/components/ui/Button"
import { Send } from "lucide-react"

export function ProfilePage() {
  const { user } = useAuth()
  const [telegramLink, setTelegramLink] = useState<{ code: string; bot_url: string } | null>(null)

  const profileQuery = useQuery({
    queryKey: ["auth", "me"],
    queryFn: () => apiClient.get<{ telegram_linked: boolean }>("/auth/me"),
    enabled: !!user,
    refetchInterval: (query) =>
      telegramLink && !query.state.data?.telegram_linked ? 5000 : false,
  })
  const requestTelegramCodeMutation = useMutation({
    mutationFn: () => apiClient.get<{ code: string; bot_url: string }>("/auth/telegram/link"),
    onSuccess: (data) => setTelegramLink(data),
  })

  if (!user) return null

  return (
    <div className="flex max-w-2xl flex-col gap-6">
      <h1 className="font-display text-2xl text-ink">Профиль</h1>

      <Card>
        <CardHeader>
          <CardTitle>Личные данные</CardTitle>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <span className="text-sm font-medium text-ink">Email</span>
            <p className="text-sm text-ink-faint">{user.email}</p>
          </div>
          <div className="flex flex-col gap-1.5">
            <span className="text-sm font-medium text-ink">Роль</span>
            <p className="text-sm text-ink-faint">{user.role}</p>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Telegram</CardTitle>
        </CardHeader>
        <CardContent className="flex flex-col gap-3">
          {(profileQuery.data?.telegram_linked ?? user.telegramLinked) ? (
            <p className="text-sm text-pine">Telegram уже привязан к аккаунту.</p>
          ) : (
            <>
              <p className="text-sm text-ink-soft">
                Привяжите Telegram, чтобы получать уведомления о проверке заданий и
                сообщениях в чате.
              </p>
              {telegramLink ? (
                <p className="text-sm text-ink">
                  Отправьте боту код{" "}
                  <span className="font-medium">{telegramLink.code}</span>.{" "}
                  <a className="font-medium text-pine underline" href={telegramLink.bot_url} target="_blank" rel="noreferrer">
                    Открыть бота
                  </a>
                </p>
              ) : (
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => requestTelegramCodeMutation.mutate()}
                  disabled={requestTelegramCodeMutation.isPending}
                >
                  <Send className="h-4 w-4" />
                  Получить код привязки
                </Button>
              )}
              {requestTelegramCodeMutation.isError && (
                <p className="text-sm text-danger" role="alert">
                  Не удалось получить код. Попробуйте ещё раз.
                </p>
              )}
              {profileQuery.isError && (
                <p className="text-sm text-danger" role="alert">
                  Не удалось проверить статус привязки Telegram.
                </p>
              )}
            </>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
