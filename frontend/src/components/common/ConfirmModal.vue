<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useConfirmStore } from '@/stores/confirm'
import { Trash2, AlertCircle, Info } from 'lucide-vue-next'

const confirmStore = useConfirmStore()

const handleKeydown = (e) => {
  if (e.key === 'Escape' && confirmStore.isOpen) {
    confirmStore.cancel()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div 
        v-if="confirmStore.isOpen" 
        class="fixed inset-0 z-[99990] flex items-center justify-center p-4 bg-brand-dark/50"
        @click="confirmStore.cancel"
        role="dialog"
        aria-modal="true"
      >
        <Transition
          enter-active-class="transition duration-200 ease-out"
          enter-from-class="opacity-0 scale-95"
          enter-to-class="opacity-100 scale-100"
          leave-active-class="transition duration-150 ease-in"
          leave-from-class="opacity-100 scale-100"
          leave-to-class="opacity-0 scale-95"
        >
          <div 
            v-if="confirmStore.isOpen"
            @click.stop
            class="bg-brand-surface rounded-xl border border-brand-border max-w-sm w-full p-6 text-center flex flex-col items-center shadow-xl"
          >
            <!-- Badge Ikon -->
            <div 
              class="w-12 h-12 rounded-full border flex items-center justify-center mb-3"
              :class="[
                confirmStore.type === 'danger' ? 'bg-red-50 border-red-200 text-red-600' : '',
                confirmStore.type === 'warning' ? 'bg-amber-50 border-amber-200 text-amber-600' : '',
                (confirmStore.type === 'info' || confirmStore.type === 'primary') ? 'bg-brand-sand/60 border-brand-border text-brand-primary' : ''
              ]"
            >
              <Trash2 v-if="confirmStore.type === 'danger'" class="w-5 h-5" />
              <AlertCircle v-else-if="confirmStore.type === 'warning'" class="w-5 h-5" />
              <Info v-else class="w-5 h-5" />
            </div>

            <!-- Judul & Pesan -->
            <h3 class="text-base font-bold text-brand-dark leading-snug">{{ confirmStore.title }}</h3>
            <p class="text-xs text-brand-muted mt-2 leading-relaxed max-w-xs whitespace-pre-line">
              {{ confirmStore.message }}
            </p>

            <!-- Tombol Aksi -->
            <div class="grid grid-cols-2 gap-2.5 w-full mt-6">
              <button 
                type="button" 
                @click="confirmStore.cancel"
                class="w-full py-2 px-3 rounded-lg border border-brand-border bg-white text-xs font-semibold text-brand-dark hover:bg-brand-cream transition-colors text-center cursor-pointer shadow-xs"
              >
                {{ confirmStore.cancelText }}
              </button>
              <button 
                type="button" 
                @click="confirmStore.confirm"
                :class="[
                  'w-full py-2 px-3 rounded-lg text-xs font-semibold transition-colors text-center cursor-pointer shadow-xs text-white',
                  confirmStore.type === 'danger' ? 'bg-red-600 hover:bg-red-700' : '',
                  confirmStore.type === 'warning' ? 'bg-amber-600 hover:bg-amber-700' : '',
                  (confirmStore.type === 'info' || confirmStore.type === 'primary') ? 'bg-brand-primary hover:bg-brand-primaryDark' : ''
                ]"
              >
                {{ confirmStore.confirmText }}
              </button>
            </div>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>
