import { NavLink } from "react-router-dom"
import { Menu, X, GraduationCap, UserRound } from "lucide-react"
import { useAuth } from "@/hooks/useAuth"

interface HeaderProps {
  mobileNavOpen: boolean
  onToggleMobileNav: () => void
}

export function Header({ mobileNavOpen, onToggleMobileNav }: HeaderProps) {
  const { isAuthenticated, user } = useAuth()
  const avatarUrl = user?.avatarUrl || user?.avatar_url

  return (
    <header className="sticky top-0 z-40 border-b border-line bg-paper/95 backdrop-blur">
      <div className="container flex h-16 items-center justify-between gap-4">
        <div className="flex min-w-0 items-center">
          <NavLink to="/" className="flex items-center gap-2 font-display text-lg text-ink">
            <GraduationCap className="h-5 w-5 text-pine" aria-hidden="true" />
            MentorHub
          </NavLink>
        </div>

        <div className="flex items-center gap-3">
          {isAuthenticated && (
            <NavLink
              to="/profile"
              aria-label="Открыть профиль"
              title="Профиль"
              className="flex min-w-0 items-center gap-2 rounded-full py-1 pl-1 pr-2 text-sm font-medium text-ink-soft transition-colors hover:bg-muted hover:text-pine"
            >
              <span className="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-full border border-line bg-muted">
                {avatarUrl ? (
                  <img src={avatarUrl} alt="" className="h-full w-full object-cover" />
                ) : (
                  <UserRound className="h-5 w-5 text-ink-faint" aria-hidden="true" />
                )}
              </span>
              <span className="hidden max-w-36 truncate sm:inline">{user?.name || user?.email}</span>
            </NavLink>
          )}

          <button
            type="button"
            className="inline-flex h-10 w-10 items-center justify-center rounded-full text-ink transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-pine"
            aria-label={mobileNavOpen ? "Закрыть меню" : "Открыть меню"}
            aria-controls="primary-menu"
            aria-expanded={mobileNavOpen}
            onClick={onToggleMobileNav}
          >
            {mobileNavOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
          </button>
        </div>
      </div>
    </header>
  )
}
