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
    path: '/admin/classes',
    name: 'admin-classes',
    component: () => import('@/views/admin/ClassesView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/subjects',
    name: 'admin-subjects',
    component: () => import('@/views/admin/SubjectsView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/rooms',
    name: 'admin-rooms',
    component: () => import('@/views/admin/RoomsView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/sessions',
    name: 'admin-sessions',
    component: () => import('@/views/admin/SessionsView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/academic',
    redirect: '/admin/classes'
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
    path: '/admin/exam-schedules',
    name: 'admin-exam-schedules',
    component: () => import('@/views/admin/ExamSchedulesView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/student-allocations',
    name: 'admin-student-allocations',
    component: () => import('@/views/admin/StudentAllocationsView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/admin/proctor-assignments',
    name: 'admin-proctor-assignments',
    component: () => import('@/views/admin/ProctorAssignmentsView.vue'),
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
    path: '/admin/settings',
    name: 'admin-settings',
    component: () => import('@/views/admin/SettingsView.vue'),
    meta: { requiresAuth: true, roles: ['super_admin'] }
  },
  {
    path: '/teacher',
    name: 'teacher-dashboard',
    component: () => import('@/views/teacher/TeacherDashboardView.vue'),
    meta: { requiresAuth: true, roles: ['teacher'] }
  },
  {
    path: '/teacher/question-banks',
    name: 'teacher-question-banks',
    component: () => import('@/views/admin/QuestionBanksView.vue'),
    meta: { requiresAuth: true, roles: ['teacher'] }
  },
  {
    path: '/teacher/question-banks/:id',
    name: 'teacher-question-bank-detail',
    component: () => import('@/views/admin/QuestionBankDetailView.vue'),
    meta: { requiresAuth: true, roles: ['teacher'] }
  },
  {
    path: '/teacher/proctoring',
    name: 'teacher-proctoring',
    component: () => import('@/views/teacher/ProctorConsoleView.vue'),
    meta: { requiresAuth: true, roles: ['teacher'] }
  },
  {
    path: '/teacher/grading',
    name: 'teacher-exam-grading',
    component: () => import('@/views/admin/ExamGradingView.vue'),
    meta: { requiresAuth: true, roles: ['teacher'] }
  },
  {
    path: '/student',
    name: 'student-dashboard',
    component: () => import('@/views/student/StudentDashboardView.vue'),
    meta: { requiresAuth: true, roles: ['student'] }
  },
  {
    path: '/student/exams/:attemptId/workspace',
    name: 'student-exam-workspace',
    component: () => import('@/views/student/StudentExamWorkspaceView.vue'),
    meta: { requiresAuth: true, roles: ['student'] }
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
    path: '/admin/courses',
    redirect: '/admin/exam-center'
  },
  {
    path: '/teacher/courses',
    redirect: '/teacher/question-banks'
  },
  {
    path: '/admin/gradebook',
    redirect: '/admin/exam-grading'
  },
  {
    path: '/teacher/gradebook',
    redirect: '/teacher/grading'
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
    if (authStore.isSuperAdmin) {
      return { name: 'admin-dashboard' }
    }
    if (authStore.isTeacher) {
      return { name: 'teacher-dashboard' }
    }
    if (authStore.isStudent) {
      return { name: 'student-dashboard' }
    }
    return { name: 'dashboard' }
  }

  return true
})

export default router
