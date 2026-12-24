import { useEffect, useRef, useState } from "react"
import { useParams, Link } from "react-router-dom"
import { useAuthStore } from "@/store/authStore"
import { Button } from "@/components/ui/Button"
import { Input } from "@/components/ui/Input"
import { Card } from "@/components/ui/Card"
import { ArrowLeft } from "lucide-react"
import { useQuery } from "@tanstack/react-query"
import { apiClient, API_BASE_URL } from "@/lib/apiClient"
import type { ChatMessage } from "@/types"
import { toast } from "sonner"

interface ChatSocketEvent {
  type: "message" | "error"
  message?: ChatMessage
  error?: string
}

export function ChatPage() {
  const { courseId = "" } = useParams<{ courseId: string }>()
  const user = useAuthStore((state) => state.user)
  const accessToken = useAuthStore((state) => state.accessToken)

  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [input, setInput] = useState("")
  const [connectionState, setConnectionState] = useState<"connecting" | "connected" | "disconnected">("connecting")
  const [isSending, setIsSending] = useState(false)
  const ws = useRef<WebSocket | null>(null)
  const bottomRef = useRef<HTMLDivElement>(null)
  const pendingMessage = useRef<string | null>(null)

  // Загружаем историю
  const historyQuery = useQuery({
    queryKey: ["chat-history", courseId],
    queryFn: () => apiClient.get<ChatMessage[]>(`/ws/chat/${courseId}/history`), // <-- Используем ChatMessage
    enabled: !!courseId,
  })

  useEffect(() => {
    if (historyQuery.data) {
      setMessages((currentMessages) => {
        const messagesById = new Map(
          [...historyQuery.data, ...currentMessages].map((message) => [message.id, message]),
        )
        return [...messagesById.values()].sort(
          (first, second) => first.created_at.localeCompare(second.created_at),
        )
      })
    }
  }, [historyQuery.data])

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" })
  }, [messages])

  useEffect(() => {
    if (!accessToken || !courseId) return
    setConnectionState("connecting")
    const wsUrl = new URL(
      `${API_BASE_URL.replace(/\/+$/, "")}/ws/chat/${encodeURIComponent(courseId)}`,
    )
    wsUrl.protocol = wsUrl.protocol === "https:" ? "wss:" : "ws:"
    wsUrl.searchParams.set("token", accessToken)
    const socket = new WebSocket(wsUrl)
    ws.current = socket

    socket.onopen = () => setConnectionState("connected")
    socket.onmessage = (event) => {
      try {
        const socketEvent = JSON.parse(event.data) as ChatSocketEvent
        if (socketEvent.type === "error") {
          pendingMessage.current = null
          setIsSending(false)
          toast.error(socketEvent.error ?? "Не удалось отправить сообщение.")
          return
        }
        if (!socketEvent.message) return

        const newMessage = socketEvent.message
        setMessages((prev) =>
          prev.some((message) => message.id === newMessage.id)
            ? prev
            : [...prev, newMessage],
        )
        if (
          newMessage.sender_id === user?.id &&
          newMessage.content === pendingMessage.current
        ) {
          pendingMessage.current = null
          setInput("")
          setIsSending(false)
        }
      } catch {
        toast.error("Получено сообщение в неизвестном формате.")
      }
    }
    socket.onclose = () => {
      setConnectionState("disconnected")
      pendingMessage.current = null
      setIsSending(false)
    }
    socket.onerror = () => setConnectionState("disconnected")

    return () => {
      socket.close()
      ws.current = null
      pendingMessage.current = null
      setIsSending(false)
    }
  }, [courseId, accessToken, user?.id])

  const sendMessage = (e: React.FormEvent) => {
    e.preventDefault()
    const content = input.trim()
    if (!content || isSending || !ws.current || ws.current.readyState !== WebSocket.OPEN) return
    pendingMessage.current = content
    setIsSending(true)
    ws.current.send(JSON.stringify({ content }))
  }

  if (!user) return <p className="text-danger">Войдите, чтобы общаться в чате.</p>

  return (
    <div className="mx-auto flex h-[80vh] max-w-3xl flex-col gap-4">
      <div className="flex items-center gap-3">
        <Link to={`/courses/${courseId}`}>
          <Button variant="outline" size="sm" className="gap-2">
            <ArrowLeft className="h-4 w-4" /> Назад к курсу
          </Button>
        </Link>
        <h1 className="font-display text-2xl text-ink">Чат курса</h1>
        <span
          className={`ml-auto flex items-center gap-2 text-xs font-medium ${
            connectionState === "connected" ? "text-green-600" :
              connectionState === "connecting" ? "text-ink-faint" : "text-red-500"
          }`}
          role="status"
          aria-live="polite"
        >
          <span className={`h-2 w-2 rounded-full ${
            connectionState === "connected" ? "bg-green-500" :
              connectionState === "connecting" ? "bg-ink-faint" : "bg-red-500"
          }`} />
          {connectionState === "connected" ? "В сети" :
            connectionState === "connecting" ? "Подключаемся..." : "Нет соединения"}
        </span>
      </div>

      <Card className="flex-1 overflow-y-auto p-4 flex flex-col gap-4 bg-gray-50">
        {historyQuery.isLoading && (
          <p className="mt-10 text-center text-sm text-ink-faint" role="status">Загружаем историю чата...</p>
        )}
        {historyQuery.isError && (
          <div className="mt-10 flex flex-col items-center gap-3 text-center text-sm text-danger" role="alert">
            <p>Не удалось загрузить историю чата.</p>
            <Button type="button" variant="outline" size="sm" onClick={() => historyQuery.refetch()}>
              Попробовать снова
            </Button>
          </div>
        )}
        {historyQuery.isSuccess && messages.length === 0 && (
          <p className="text-center text-sm text-ink-faint mt-10">Сообщений пока нет. Начните общение!</p>
        )}
        {messages.map((msg) => {
          const isOwn = msg.sender_id === user.id
          return (
            <div key={msg.id} className={`flex flex-col max-w-[75%] ${isOwn ? "self-end items-end" : "self-start items-start"}`}>
              <span className="text-xs text-ink-faint mb-1">
                {/* ИСПРАВЛЕНА СТРОКА 116 */}
                {isOwn ? "Вы" : msg.sender_email || "Студент"} • {new Date(msg.created_at).toLocaleTimeString("ru-RU", { hour: '2-digit', minute: '2-digit' })}
              </span>
              <div className={`rounded-lg px-4 py-2 text-sm ${isOwn ? "bg-pine text-white" : "bg-white border text-ink"}`}>
                {msg.content}
              </div>
            </div>
          )
        })}
        <div ref={bottomRef} />
      </Card>

      <form onSubmit={sendMessage} className="flex gap-2">
        <Input 
          placeholder="Написать сообщение..." 
          value={input} 
          onChange={(e) => setInput(e.target.value)}
          maxLength={4000}
          disabled={connectionState !== "connected" || isSending}
        />
        <Button type="submit" disabled={connectionState !== "connected" || !input.trim() || isSending}>
          {isSending ? "Отправляем..." : "Отправить"}
        </Button>
      </form>
    </div>
  )
}