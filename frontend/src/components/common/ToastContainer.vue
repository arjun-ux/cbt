<script setup>
import { useToastStore } from '@/stores/toast'
import { CheckCircle, AlertCircle, AlertTriangle, Info, X } from 'lucide-vue-next'

const toastStore = useToastStore()

const getToastClasses = (type) => {
  if (type === 'error') return 'border-red-300 shadow-red-100'
  if (type === 'warning') return 'border-amber-300 shadow-amber-50'
  if (type === 'info') return 'border-brand-primary/40'
  return 'border-emerald-300 shadow-emerald-50'
}
</script>

<template>
  <Teleport to="body">
    <div class="fixed top-5 right-5 z-[99999] flex flex-col gap-2 max-w-sm w-full pointer-events-none px-4 sm:px-0">
      <transition-group 
        enter-active-class="transition duration-300 ease-out"
        enter-from-class="transform translate-x-8 opacity-0"
        enter-to-class="transform translate-x-0 opacity-100"
        leave-active-class="transition duration-200 ease-in"
        leave-from-class="transform translate-x-0 opacity-100"
        leave-to-class="transform translate-x-8 opacity-0"
      >
        <div 
          v-for="t in toastStore.toasts" 
          :key="t.id"
          :class="[
            'pointer-events-auto flex items-start gap-3 p-3.5 rounded-lg border bg-white shadow-md',
            getToastClasses(t.type)
          ]"
        >
          <!-- Icon -->
          <CheckCircle v-if="t.type === 'success'" class="w-4 h-4 text-emerald-700 flex-shrink-0 mt-0.5" />
          <AlertCircle v-else-if="t.type === 'error'" class="w-4 h-4 text-red-600 flex-shrink-0 mt-0.5" />
          <AlertTriangle v-else-if="t.type === 'warning'" class="w-4 h-4 text-amber-600 flex-shrink-0 mt-0.5" />
          <Info v-else class="w-4 h-4 text-brand-primary flex-shrink-0 mt-0.5" />

          <!-- Content -->
          <div class="flex-1 min-w-0">
            <p class="text-xs font-bold text-brand-dark leading-tight">{{ t.title }}</p>
            <p class="text-[11px] text-brand-muted mt-0.5 leading-relaxed">{{ t.message }}</p>
          </div>

          <!-- Close Button -->
          <button 
            type="button" 
            @click="toastStore.remove(t.id)" 
            aria-label="Tutup notifikasi"
            class="p-1 rounded text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        </div>
      </transition-group>
    </div>
  </Teleport>
</template>
