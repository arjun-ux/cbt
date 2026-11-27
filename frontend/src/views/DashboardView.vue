<script setup>
import { onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const redirectByRole = () => {
  if (authStore.isSuperAdmin) {
    router.replace({ name: 'admin-dashboard' })
  } else if (authStore.isTeacher) {
    router.replace({ name: 'teacher-dashboard' })
  } else if (authStore.isStudent) {
    router.replace({ name: 'student-dashboard' })
  } else if (!authStore.isAuthenticated) {
    router.replace({ name: 'login' })
  }
}

onMounted(() => {
  redirectByRole()
})

watch(
  () => [authStore.user, authStore.token],
  () => {
    redirectByRole()
  },
  { deep: true }
)
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-brand-cream">
    <div class="text-center p-6 bg-brand-surface rounded-xl border border-brand-border shadow-xs max-w-sm w-full mx-4">
      <div class="loader-pine mx-auto"></div>
      <p class="mt-4 text-xs font-bold text-brand-dark">Mengarahkan ke dashboard...</p>
      <p class="text-[11px] text-brand-muted mt-1">Sesuai hak akses peran akun Anda</p>
    </div>
  </div>
</template>
