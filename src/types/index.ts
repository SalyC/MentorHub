export type UserRole = "student" | "mentor" | "admin"

export interface User {
  id: string
  email: string
  name: string
  role: UserRole
  avatarUrl?: string
  telegramLinked: boolean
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
  student_id: string
  content: string
  score: number | null
  feedback: string | null
  submitted_at: string
  graded_at: string | null
}

export interface Notification {
  id: string
  title: string
  body: string
  read: boolean
  createdAt: string
}

export interface ChatMessage {
  id: string
  course_id: string
  sender_id: string
  sender_email: string
  content: string
  created_at: string
}