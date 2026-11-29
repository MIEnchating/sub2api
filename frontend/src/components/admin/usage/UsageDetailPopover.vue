<template>
  <BaseDialog v-if="isMobile" :show="show" :title="title" width="narrow" body-class="overscroll-contain" close-on-click-outside @close="$emit('close')">
    <slot />
  </BaseDialog>
  <Teleport v-else to="body">
    <div
      v-if="show"
      ref="panel"
      role="tooltip"
      class="fixed z-[9999] max-w-[min(320px,calc(100vw-1rem))] max-h-[calc(100dvh-1rem)] overflow-auto overscroll-contain"
      :style="{ left: position.x + 'px', top: position.y + 'px' }"
      @mouseenter="$emit('mouseenter')"
      @mouseleave="$emit('mouseleave')"
    ><slot /></div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useResizeObserver, useWindowSize } from '@vueuse/core'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { getTooltipPosition } from '@/utils/floatingPanel'

const props = defineProps<{ show: boolean; title: string; anchor: DOMRect | null }>()
defineEmits<{ close: []; mouseenter: []; mouseleave: [] }>()
const { width, height } = useWindowSize()
const isMobile = computed(() => width.value < 768)
const panel = ref<HTMLElement | null>(null)
const position = ref({ x: 8, y: 8 })
function reposition() {
  if (!panel.value || !props.anchor) return
  // Measure the rendered content, including localized labels, not guessed widths.
  const bounds = panel.value.getBoundingClientRect()
  const viewportWidth = document.documentElement.clientWidth || width.value
  const { left, top } = getTooltipPosition(props.anchor, bounds, viewportWidth, height.value, 'right')
  if (position.value.x !== left || position.value.y !== top) position.value = { x: left, y: top }
}
watch(
  [panel, () => props.anchor, width, height],
  reposition,
  { flush: 'post' }
)
useResizeObserver(panel, reposition)
</script>
