import { defineStore } from 'pinia'

export const useToastStore = defineStore('toast', {
  state: () => ({
    toasts: []
  }),

  actions: {
    show(title, message, type = 'success', duration = 3500) {
      const id = Date.now() + Math.random().toString(36).substr(2, 9)
      const toast = { id, title, message, type }
      this.toasts.push(toast)

      if (duration > 0) {
        setTimeout(() => {
          this.remove(id)
        }, duration)
      }

      return id
    },

    success(title, message) {
      return this.show(title, message, 'success')
    },

    error(title, message) {
      return this.show(title, message, 'error', 4500)
    },

    info(title, message) {
      return this.show(title, message, 'info')
    },

    warning(title, message) {
      return this.show(title, message, 'warning', 4500)
    },

    showToast(message, type = 'info', duration = 3500) {
      const titleMap = {
        success: 'Berhasil',
        error: 'Terjadi Kesalahan',
        info: 'Informasi',
        warning: 'Peringatan'
      }
      const title = titleMap[type] || 'Pemberitahuan'
      return this.show(title, message, type, duration)
    },

    remove(id) {
      this.toasts = this.toasts.filter(t => t.id !== id)
    }
  }
})
