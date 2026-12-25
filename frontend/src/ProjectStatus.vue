<script setup lang="ts">
import { computed } from 'vue'
import { ArrowUp, CircleQuestionMark } from '@lucide/vue'
import type { TabStatus } from '../bindings/github.com/Hocchi01/gitdiff/internal/gitreader'

const props = defineProps<{ paths: string[]; statuses: Map<string, TabStatus | 'folder' | null> }>()
const status = computed(() => {
	let dirty = false, ahead = false, unknown = false
	for (const path of props.paths) {
		const value = props.statuses.get(path)
		if (value === 'folder') continue
		dirty ||= !!value?.Dirty
		ahead ||= !!value?.Ahead
		unknown ||= value === null || !!value?.Reason
	}
	return { dirty, ahead, unknown }
})
</script>

<template>
	<span v-if="status.dirty || status.ahead || status.unknown" class="tab-status" aria-hidden="true">
		<i v-if="status.dirty" class="dirty"></i>
		<ArrowUp v-if="status.ahead" class="ahead" :size="14" />
		<CircleQuestionMark v-else-if="status.unknown" class="unknown" :size="14" />
	</span>
</template>
