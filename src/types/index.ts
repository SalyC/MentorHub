export type UserRole = "student" | "mentor" | "admin"

export interface User {
  id: string
  email: string
  name: string
  role: UserRole
  avatarUrl?: string
  telegramLinked: boolean
  first_name?: string
  last_name?: string
  avatar_url?: string
  is_verified?: boolean
  status?: "active" | "blocked"
  profile_stats?: {
    enrolled_courses_count: number
    completed_courses_count: number
    mentor_courses_count: number
  }
}

export interface Course {
  id: string
  mentor_id: string
  title: string
  description: string
  cover_url: string
  created_at: string
  updated_at: string
}

export interface Module {
  id: string
  course_id: string
  title: string
  content: string
  order_index: number
  created_at: string
  updated_at: string
}

export interface Announcement {
  id: string
  course_id: string
  author_id: string
  body: string
  created_at: string
}

export interface CourseMaterial {
  id: string
  module_id: string
  file_name: string
  mime_type: string
  file_size: number
  created_at: string
}

export interface AuthTokens {
  accessToken: string
}

export interface CourseModule {
  id: string
  courseId: string
  title: string
  materials: Material[]
}

export type MaterialType = "text" | "file" | "link"

export interface Material {
  id: string
  type: MaterialType
  title: string
  content: string
}

export type AssignmentStatus = "not_submitted" | "submitted" | "graded"

export interface Assignment {
  id: string
  course_id: string
  title: string
  description: string
  max_score: number
  deadline: string
  created_at: string
  updated_at: string
}

export interface Submission {
  id: string
  assignment_id: string
  course_id?: string
  student_id: string
  content: string
  assignment_title?: string
  course_title?: string
  max_score?: number
  score: number | null
  feedback: string | null
  submitted_at: string
  graded_at: string | null
}

export interface Notification {
  id: string
  type: string
  title: string
  body: string
  link: string
  created_at: string
  read_at: string | null
}

export interface ChatMessage {
  id: string
  course_id: string
  sender_id: string
  sender_email: string
  content: string
  created_at: string
}