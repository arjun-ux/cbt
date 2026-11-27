<script setup>
import { computed, onMounted, onUnmounted, watch } from 'vue'
import { X } from 'lucide-vue-next'

const props = defineProps({
  show: {
    type: Boolean,
    default: undefined
  },
  isOpen: {
    type: Boolean,
    default: undefined
  },
  modelValue: {
    type: Boolean,
    default: undefined
  },
  title: {
    type: String,
    default: ''
  },
  subtitle: {
    type: String,
    default: ''
  },
  maxWidth: {
    type: String,
    default: 'max-w-lg' // 'max-w-md' | 'max-w-lg' | 'max-w-xl' | 'max-w-2xl' | 'md' | 'lg' | '2xl'
  },
  showCloseButton: {
    type: Boolean,
    default: true
  },
  closeOnEsc: {
    type: Boolean,
    default: true
  },
  closeOnClickOutside: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'update:modelValue'])

const isVisible = computed(() => {
  if (props.show !== undefined) return props.show
  if (props.modelValue !== undefined) return props.modelValue
  return !!props.isOpen
})

const computedMaxWidth = computed(() => {
  if (!props.maxWidth) return 'max-w-lg'
  if (props.maxWidth.startsWith('max-w-')) return props.maxWidth
  return `max-w-${props.maxWidth}`
})

const handleClose = () => {
  emit('close')
  emit('update:modelValue', false)
}

const handleBackdropClick = () => {
  if (props.closeOnClickOutside) {
    handleClose()
  }
}

const handleKeydown = (e) => {
  if (e.key === 'Escape' && isVisible.value && props.closeOnEsc) {
    handleClose()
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
        v-if="isVisible" 
        class="fixed inset-0 z-[9000] flex items-center justify-center p-4 bg-brand-dark/50"
        @click="handleBackdropClick"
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
            v-if="isVisible"
            @click.stop
            :class="[
              'bg-brand-surface rounded-xl border border-brand-border w-full flex flex-col shadow-2xl max-h-[90vh] overflow-hidden',
              computedMaxWidth
            ]"
          >
            <!-- Header Modal -->
            <slot name="header">
              <div class="px-5 py-4 border-b border-brand-border flex items-center justify-between shrink-0 bg-white">
                <div>
                  <h3 class="text-sm font-bold text-brand-dark leading-tight">{{ title }}</h3>
                  <p v-if="subtitle" class="text-xs text-brand-muted mt-0.5">{{ subtitle }}</p>
                </div>
                <button 
                  v-if="showCloseButton"
                  type="button" 
                  @click="handleClose"
                  aria-label="Tutup jendela modal"
                  class="p-1 rounded text-brand-muted hover:text-brand-dark hover:bg-brand-cream transition-colors cursor-pointer"
                >
                  <X class="w-4 h-4" />
                </button>
              </div>
            </slot>

            <!-- Body Modal (Scrollable) -->
            <div class="p-5 flex-1 overflow-y-auto">
              <slot />
            </div>

            <!-- Footer Modal (Opsional) -->
            <div v-if="$slots.footer" class="px-5 py-3.5 border-t border-brand-border bg-brand-cream/30 shrink-0 flex items-center justify-end gap-2.5">
              <slot name="footer" />
            </div>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>
