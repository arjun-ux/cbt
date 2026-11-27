import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { guestOnly: true }
  },
  {
    path: '/dashboard',
    name: 'dashboard',
    component: () => import('@/views/DashboardView.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/admin',
    name: 'admin-dashboard',
    component: () => import('@/views/admin/AdminDashboardView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/users',
    name: 'admin-users',
    component: () => import('@/views/admin/UsersView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/academic',
    name: 'admin-academic',
    component: () => import('@/views/admin/AcademicView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/courses',
    name: 'admin-courses',
    component: () => import('@/views/admin/CoursesView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/courses/:id',
    name: 'admin-course-detail',
    component: () => import('@/views/admin/CourseDetailView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/courses/:id/lessons/create',
    name: 'admin-lesson-create',
    component: () => import('@/views/admin/LessonEditorView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/courses/:id/lessons/:lessonId/edit',
    name: 'admin-lesson-edit',
    component: () => import('@/views/admin/LessonEditorView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/question-banks',
    name: 'admin-question-banks',
    component: () => import('@/views/admin/QuestionBanksView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/question-banks/:id',
    name: 'admin-question-bank-detail',
    component: () => import('@/views/admin/QuestionBankDetailView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/exam-center',
    name: 'admin-exam-center',
    component: () => import('@/views/admin/ExamCenterView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/exam-center/:id',
    name: 'admin-exam-center-detail',
    component: () => import('@/views/admin/ExamCenterDetailView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/exam-print',
    name: 'admin-exam-print',
    component: () => import('@/views/admin/ExamCenterPrintView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/exam-center/:id/print',
    name: 'admin-exam-center-print',
    redirect: to => ({
      path: '/admin/exam-print',
      query: { event_id: to.params.id, ...to.query }
    })
  },
  {
    path: '/admin/exam-grading',
    name: 'admin-exam-grading',
    component: () => import('@/views/admin/ExamGradingView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/exam-monitoring',
    name: 'admin-exam-monitoring',
    component: () => import('@/views/admin/ExamMonitoringView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/gradebook',
    name: 'admin-gradebook',
    component: () => import('@/views/admin/GradebookView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/settings',
    name: 'admin-settings',
    component: () => import('@/views/admin/SettingsView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/teacher',
    name: 'teacher-dashboard',
    component: () => import('@/views/teacher/TeacherDashboardView.vue'),
    meta: { requiresAuth: true, roles: ['teacher', 'super_admin'] }
  },
  {
    path: '/teacher/courses',
    name: 'teacher-courses',
    component: () => import('@/views/admin/CoursesView.vue'),
    meta: { requiresAuth: true, roles: ['teacher', 'super_admin'] }
  },
  {
    path: '/teacher/courses/:id',
    name: 'teacher-course-detail',
    component: () => import('@/views/admin/CourseDetailView.vue'),
    meta: { requiresAuth: true, roles: ['teacher', 'super_admin'] }
  },
  {
    path: '/teacher/courses/:id/lessons/create',
    name: 'teacher-lesson-create',
    component: () => import('@/views/admin/LessonEditorView.vue'),
    meta: { requiresAuth: true, roles: ['teacher', 'super_admin'] }
  },
  {
    path: '/teacher/courses/:id/lessons/:lessonId/edit',
    name: 'teacher-lesson-edit',
    component: () => import('@/views/admin/LessonEditorView.vue'),
    meta: { requiresAuth: true, roles: ['teacher', 'super_admin'] }
  },
  {
    path: '/teacher/question-banks',
    name: 'teacher-question-banks',
    component: () => import('@/views/admin/QuestionBanksView.vue'),
    meta: { requiresAuth: true, roles: ['teacher', 'super_admin'] }
  },
  {
    path: '/teacher/question-banks/:id',
    name: 'teacher-question-bank-detail',
    component: () => import('@/views/admin/QuestionBankDetailView.vue'),
    meta: { requiresAuth: true, roles: ['teacher', 'super_admin'] }
  },
  {
    path: '/teacher/gradebook',
    name: 'teacher-gradebook',
    component: () => import('@/views/admin/GradebookView.vue'),
    meta: { requiresAuth: true, roles: ['teacher', 'super_admin'] }
  },
  {
    path: '/teacher/proctoring',
    name: 'teacher-proctoring',
    component: () => import('@/views/teacher/ProctorConsoleView.vue'),
    meta: { requiresAuth: true, roles: ['teacher', 'super_admin'] }
  },
  {
    path: '/student',
    name: 'student-dashboard',
    component: () => import('@/views/student/StudentDashboardView.vue'),
    meta: { requiresAuth: true, roles: ['student', 'super_admin'] }
  },
  {
    path: '/student/exams/:attemptId/workspace',
    name: 'student-exam-workspace',
    component: () => import('@/views/student/StudentExamWorkspaceView.vue'),
    meta: { requiresAuth: true, roles: ['student', 'super_admin'] }
  },
  {
    path: '/guide',
    name: 'system-guide',
    component: () => import('@/views/SystemGuideView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin', 'teacher'] }
  },
  {
    path: '/admin/guide',
    redirect: '/guide'
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/dashboard'
  }
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes
})

router.beforeEach(async (to) => {
  const authStore = useAuthStore()

  // Attempt to restore user profile if token exists but user is null
  if (authStore.token && !authStore.user) {
    await authStore.fetchUser()
  }

  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }

  if (to.meta.guestOnly && authStore.isAuthenticated) {
    return { name: 'dashboard' }
  }

  if (to.meta.roles && !authStore.hasAnyRole(to.meta.roles)) {
    if (to.name === 'dashboard') {
      return true
    }
    return { name: 'dashboard' }
  }

  return true
})

export default router
