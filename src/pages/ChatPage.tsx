import { useEffect, useRef, useState } from "react"
import { useParams, Link } from "react-router-dom"
import { useAuthStore } from "@/store/authStore"
import { Button } from "@/components/ui/Button"
import { Input } from "@/components/ui/Input"
import { Card } from "@/components/ui/Card"
import { ArrowLeft } from "lucide-react"
import { useQuery } from "@tanstack/react-query"
import { apiClient } from "@/lib/apiClient"
import type { ChatMessage } from "@/types"

export function ChatPage() {
  const { courseId = "" } = useParams<{ courseId: string }>()
  const user = useAuthStore((state) => state.user)
  const accessToken = useAuthStore((state) => state.accessToken)

  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [input, setInput] = useState("")
  const [isConnected, setIsConnected] = useState(false)
  const ws = useRef<WebSocket | null>(null)
  const bottomRef = useRef<HTMLDivElement>(null)

  // Загружаем историю
  const historyQuery = useQuery({
    queryKey: ["chat-history", courseId],
    queryFn: () => apiClient.get<ChatMessage[]>(`/ws/chat/${courseId}/history`), // <-- Используем ChatMessage
    enabled: !!courseId,
  })

  useEffect(() => {
    if (historyQuery.data) {
      setMessages(historyQuery.data)
    }
  }, [historyQuery.data])

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" })
  }, [messages])

  useEffect(() => {
    if (!accessToken || !courseId) return
    const wsUrl = `ws://localhost:8080/api/ws/chat/${courseId}?token=${accessToken}`
    const socket = new WebSocket(wsUrl)
    ws.current = socket

    socket.onopen = () => setIsConnected(true)
    socket.onmessage = (event) => {
      try {
        const newMessage = JSON.parse(event.data) as ChatMessage // <-- Используем ChatMessage
        setMessages((prev) => [...prev, newMessage])
      } catch (e) {
        console.error("Failed to parse message:", e)
      }
    }
    socket.onclose = () => setIsConnected(false)

    return () => { socket.close() }
  }, [courseId, accessToken])

  const sendMessage = (e: React.FormEvent) => {
    e.preventDefault()
    if (!input.trim() || !ws.current || ws.current.readyState !== WebSocket.OPEN) return
    ws.current.send(JSON.stringify({ content: input }))
    setInput("")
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
        <span className={`ml-auto flex items-center gap-2 text-xs font-medium ${isConnected ? "text-green-600" : "text-red-500"}`}>
          <span className={`h-2 w-2 rounded-full ${isConnected ? "bg-green-500" : "bg-red-500"}`} />
          {isConnected ? "В сети" : "Подключение..."}
        </span>
      </div>

      <Card className="flex-1 overflow-y-auto p-4 flex flex-col gap-4 bg-gray-50">
        {messages.length === 0 && (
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
          disabled={!isConnected}
        />
        <Button type="submit" disabled={!isConnected || !input.trim()}>
          Отправить
        </Button>
      </form>
    </div>
  )
}