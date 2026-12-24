import { useEffect, useState } from "react"
import { Outlet, useLocation } from "react-router-dom"
import { useQuery } from "@tanstack/react-query"
import { Header } from "./Header"
import { MobileNav } from "./MobileNav"
import { apiClient } from "@/lib/apiClient"
import { useAuthStore } from "@/store/authStore"
import type { User } from "@/types"

interface CurrentUserProfile extends User {
  telegram_linked: boolean
  first_name: string
  last_name: string
  avatar_url: string
  is_verified: boolean
}

export function AppLayout() {
  const [mobileNavOpen, setMobileNavOpen] = useState(false)
  const { pathname } = useLocation()
  const user = useAuthStore((state) => state.user)
  const accessToken = useAuthStore((state) => state.accessToken)
  const setSession = useAuthStore((state) => state.setSession)

  useEffect(() => {
    setMobileNavOpen(false)
  }, [pathname])

  const profileQuery = useQuery({
    queryKey: ["auth", "me"],
    queryFn: () => apiClient.get<CurrentUserProfile>("/auth/me"),
    enabled: !!user && !!accessToken,
    staleTime: 30_000,
  })

  useEffect(() => {
    const profile = profileQuery.data
    if (!profile || !user || !accessToken) return
    const name = [profile.first_name, profile.last_name].filter(Boolean).join(" ")
    const updatedUser: User = {
      ...user,
      ...profile,
      name: name || user.name || user.email,
      avatarUrl: profile.avatar_url,
      telegramLinked: profile.telegram_linked,
    }
    if (
      user.is_verified !== updatedUser.is_verified ||
      user.telegramLinked !== updatedUser.telegramLinked ||
      user.first_name !== updatedUser.first_name ||
      user.last_name !== updatedUser.last_name ||
      user.avatar_url !== updatedUser.avatar_url
    ) {
      setSession(updatedUser, accessToken)
    }
  }, [accessToken, profileQuery.data, setSession, user])

  return (
    <div className="flex min-h-screen flex-col bg-background">
      <Header
        mobileNavOpen={mobileNavOpen}
        onToggleMobileNav={() => setMobileNavOpen((open) => !open)}
      />
      <MobileNav open={mobileNavOpen} onNavigate={() => setMobileNavOpen(false)} />

      <main className="container flex-1 py-8">
        <Outlet />
      </main>

      <footer className="border-t border-line py-6">
        <div className="container text-sm text-ink-faint">
          MentorHub — платформа наставничества
        </div>
      </footer>

    </div>
  )
}
