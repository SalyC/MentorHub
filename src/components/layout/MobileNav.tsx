import { NavLink } from "react-router-dom"
import { BookOpen, LogIn, LogOut, Shield, UserRound, UserPlus, GraduationCap } from "lucide-react"
import { useAuth } from "@/hooks/useAuth"
import { cn } from "@/lib/utils"

interface MobileNavProps {
  open: boolean
  onNavigate: () => void
}

const linkClasses = ({ isActive }: { isActive: boolean }) =>
  cn(
    "flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors",
    isActive ? "bg-pine-50 text-pine" : "text-ink-soft hover:bg-muted hover:text-ink",
  )

export function MobileNav({ open, onNavigate }: MobileNavProps) {
  const { isAuthenticated, hasRole, logout, user } = useAuth()

  if (!open) return null

  return (
    <nav
      id="primary-menu"
      className="fixed inset-x-0 top-16 z-50 border-b border-line bg-paper shadow-lg md:inset-x-auto md:right-4 md:top-[4.5rem] md:w-72 md:rounded-xl md:border"
      aria-label="Главное меню"
    >
      <div className="container flex flex-col gap-1 py-3 md:p-3">
        {isAuthenticated && (
          <div className="mb-1 border-b border-line px-3 pb-3 pt-1">
            <p className="truncate text-sm font-semibold text-ink">{user?.name || user?.email}</p>
            <p className="mt-0.5 text-xs capitalize text-ink-faint">
              {user?.role === "admin" ? "Администратор" : user?.role === "mentor" ? "Ментор" : "Студент"}
            </p>
          </div>
        )}
        <NavLink to="/" className={linkClasses} onClick={onNavigate} end>
          <BookOpen className="h-4 w-4" aria-hidden="true" />
          Все курсы
        </NavLink>

        {isAuthenticated ? (
          <>
            <NavLink to="/profile" className={linkClasses} onClick={onNavigate}>
              <UserRound className="h-4 w-4" aria-hidden="true" />
              Профиль
            </NavLink>
            {hasRole("mentor") && (
              <NavLink to="/mentor" className={linkClasses} onClick={onNavigate}>
                <GraduationCap className="h-4 w-4" aria-hidden="true" />
                Кабинет ментора
              </NavLink>
            )}
            {hasRole("admin") && (
              <NavLink to="/admin" className={linkClasses} onClick={onNavigate}>
                <Shield className="h-4 w-4" aria-hidden="true" />
                Админ-панель
              </NavLink>
            )}
            <button
              type="button"
              className="mt-1 flex items-center gap-3 rounded-lg px-3 py-2.5 text-left text-sm font-medium text-danger transition-colors hover:bg-danger-50"
              onClick={() => {
                logout()
                onNavigate()
              }}
            >
              <LogOut className="h-4 w-4" aria-hidden="true" />
              Выйти
            </button>
          </>
        ) : (
          <>
            <NavLink to="/login" className={linkClasses} onClick={onNavigate}>
              <LogIn className="h-4 w-4" aria-hidden="true" />
              Вход
            </NavLink>
            <NavLink to="/register" className={linkClasses} onClick={onNavigate}>
              <UserPlus className="h-4 w-4" aria-hidden="true" />
              Регистрация
            </NavLink>
          </>
        )}
      </div>
    </nav>
  )
}
