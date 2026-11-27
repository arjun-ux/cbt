import { defineStore } from 'pinia'

export const useConfirmStore = defineStore('confirm', {
  state: () => ({
    isOpen: false,
    title: 'Konfirmasi Tindakan',
    message: 'Apakah Anda yakin ingin melanjutkan tindakan ini?',
    type: 'danger', // 'danger' | 'warning' | 'info'
    confirmText: 'Konfirmasi',
    cancelText: 'Batal',
    _resolve: null
  }),

  actions: {
    ask({
      title = 'Konfirmasi Tindakan',
      message = 'Apakah Anda yakin ingin melanjutkan?',
      type = 'danger',
      confirmVariant,
      confirmText = 'Konfirmasi',
      cancelText = 'Batal'
    } = {}) {
      // Jika ada konfirmasi sebelumnya yang belum diselesaikan, tolak dengan false
      if (this._resolve) {
        this._resolve(false)
      }

      this.title = title
      this.message = message
      this.type = confirmVariant || type
      this.confirmText = confirmText
      this.cancelText = cancelText
      this.isOpen = true

      return new Promise((resolve) => {
        this._resolve = resolve
      })
    },

    showConfirm(options = {}) {
      return this.ask(options)
    },

    confirm() {
      if (this._resolve) {
        this._resolve(true)
        this._resolve = null
      }
      this.isOpen = false
    },

    cancel() {
      if (this._resolve) {
        this._resolve(false)
        this._resolve = null
      }
      this.isOpen = false
    }
  }
})
