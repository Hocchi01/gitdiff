<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { Check, ChevronDown, FolderGit2, FolderOpen, Settings, Tag, X } from '@lucide/vue'
import type { TabStatus } from '../bindings/github.com/Hocchi01/gitdiff/internal/gitreader'
import { assignTag, groupProjects, type ProjectTag } from './projectTags'
import ProjectStatus from './ProjectStatus.vue'

const props = defineProps<{ repos: string[]; statuses: Map<string, TabStatus | 'folder' | null> }>()
const dir = defineModel<string>({ required: true })
const tags = defineModel<ProjectTag[]>('tags', { required: true })
const emit = defineEmits<{ close: [path: string]; manageTags: [] }>()
const tabs = ref<HTMLElement>()
const popup = ref<HTMLElement>()
const groups = computed(() => groupProjects(props.repos, tags.value))
const menu = ref<{ group: string; repo: string; left: number; top: number }>()
let menuScrollLeft = 0
const members = computed(() => groups.value.get(menu.value?.group ?? '')?.paths ?? [])
const currentTag = computed(() => tags.value.find(tag => tag.paths.includes(menu.value?.repo ?? '')))
const basename = (path: string) => path.split(/[\\/]/).pop() || path

function title(repo: string) {
	const status = props.statuses.get(repo)
	if (status === 'folder') return repo
	let description = status === null ? '无法读取仓库状态' : '正在读取状态…'
	if (status) {
		const worktree = status.Dirty ? '有未提交的改动' : '没有未提交的改动'
		const push = status.Reason || (status.Ahead ? '有未推送的提交' : '没有未推送的提交')
		description = worktree + ' · ' + push
	}
	return repo + '\n' + description
}

function dismiss() { menu.value = undefined }
function onScroll() {
	if (tabs.value?.scrollLeft !== menuScrollLeft) dismiss()
}
function select(repo: string) {
	dismiss()
	dir.value = repo
}
function openGroup(event: MouseEvent, key: string) {
	if (menu.value?.group === key) return dismiss()
	const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
	menu.value = { group: key, repo: '', left: rect.left, top: rect.bottom + 4 }
}
function openTags(event: MouseEvent, repo: string) {
	const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
	const left = event.clientX || rect.left
	const top = event.clientY || rect.bottom
	menu.value = { group: '', repo, left, top }
}
function setTag(name: string) {
	if (!menu.value?.repo) return
	tags.value = assignTag(tags.value, menu.value.repo, name)
	dismiss()
}
function outside(event: Event) {
	const target = event.target as Node
	if (!popup.value?.contains(target) && !tabs.value?.contains(target)) dismiss()
}
function keydown(event: KeyboardEvent) {
	if (event.key === 'Escape') dismiss()
}
watch([dir, groups, tabs], () => {
	dismiss()
	tabs.value?.querySelector('.active')?.scrollIntoView({ inline: 'nearest', block: 'nearest' })
}, { flush: 'post' })
watch(menu, value => {
	if (!value || !popup.value) return
	menuScrollLeft = tabs.value?.scrollLeft ?? 0
	value.left = Math.max(8, Math.min(value.left, window.innerWidth - popup.value.offsetWidth - 8))
	value.top = Math.max(8, Math.min(value.top, window.innerHeight - popup.value.offsetHeight - 8))
	popup.value.scrollTop = 0
}, { flush: 'post' })
onMounted(() => {
	document.addEventListener('pointerdown', outside, true)
	document.addEventListener('keydown', keydown)
	window.addEventListener('blur', dismiss)
	window.addEventListener('resize', dismiss)
})
onUnmounted(() => {
	document.removeEventListener('pointerdown', outside, true)
	document.removeEventListener('keydown', keydown)
	window.removeEventListener('blur', dismiss)
	window.removeEventListener('resize', dismiss)
})
</script>

<template>
	<nav ref="tabs" aria-label="项目" @scroll="onScroll">
		<div v-for="[key, { name, color, paths }] in groups" :key="key" class="tab"
			:style="{ '--tag-color': color }"
			:class="{ active: paths.includes(dir) }"
			@contextmenu.prevent="name ? openGroup($event, key) : openTags($event, paths[0])">
			<button v-if="name" class="tag-group" :aria-expanded="menu?.group === key"
				:title="name + ' · ' + paths.length + ' 个项目' + (paths.includes(dir) ? '\n' + title(dir) : '')"
				@click="openGroup($event, key)">
				<Tag :size="15" /><span>{{ name }}</span>
				<span v-if="paths.includes(dir)" class="current">{{ basename(dir) }}</span>
				<ProjectStatus :statuses="statuses" :paths="paths" />
				<ChevronDown :size="14" />
			</button>
			<template v-else>
				<button :title="title(paths[0])" :aria-label="title(paths[0])" @click="select(paths[0])">
					<component :is="statuses.get(paths[0]) === 'folder' ? FolderOpen : FolderGit2" :size="15" />
					<span>{{ basename(paths[0]) }}</span>
					<ProjectStatus :statuses="statuses" :paths="paths" />
				</button>
				<button class="icon" :title="'关闭 ' + paths[0]" @click="dismiss(); emit('close', paths[0])"><X :size="14" /></button>
			</template>
		</div>
	</nav>
	<div v-if="menu" ref="popup" class="project-popup" :class="{ tagging: menu.repo }"
		:style="{ left: menu.left + 'px', top: menu.top + 'px' }" @contextmenu.prevent>
		<template v-if="menu.repo">
			<div class="caption" :title="menu.repo">{{ basename(menu.repo) }}</div>
			<button v-for="tag in tags" :key="tag.name" :title="tag.name" :aria-pressed="tag.paths.includes(menu.repo)"
				:style="{ color: tag.color, backgroundColor: currentTag === tag ? tag.color + '18' : '' }" @click="setTag(tag.name)">
				<Tag :size="14" /><span>{{ tag.name }}</span><Check v-if="tag.paths.includes(menu.repo)" :size="14" />
			</button>
			<button v-if="currentTag" @click="setTag('')"><X :size="14" />移除标签</button>
			<button class="manage" @click="dismiss(); emit('manageTags')"><Settings :size="14" />标签设置</button>
		</template>
		<template v-else>
			<div v-for="path in members" :key="path" class="member" :class="{ selected: path === dir }"
				@contextmenu.prevent="openTags($event, path)">
				<button :title="title(path)" @click="select(path)">
					<component :is="statuses.get(path) === 'folder' ? FolderOpen : FolderGit2" :size="15" />
					<span>{{ basename(path) }}<small>{{ path }}</small></span>
					<ProjectStatus :statuses="statuses" :paths="[path]" />
				</button>
				<button class="icon" :title="'更改标签 ' + path" @click="openTags($event, path)"><Tag :size="14" /></button>
				<button class="icon" :title="'关闭 ' + path" @click="dismiss(); emit('close', path)"><X :size="14" /></button>
			</div>
		</template>
	</div>
</template>

<style scoped>
.tab.active { box-shadow: inset 0 -2px var(--tag-color, var(--accent)); }
.tag-group { color: var(--tag-color); }
.tag-group:hover, .tag-group[aria-expanded=true] { filter: brightness(1.15); }
.current { padding-left: 9px; border-left: 1px solid #414a59; color: #edf3fa; }
.project-popup {
	position: fixed;
	z-index: 30;
	box-sizing: border-box;
	width: min(320px, calc(100vw - 16px));
	max-height: min(420px, calc(100vh - 76px));
	padding: 5px;
	background: var(--panel);
	border: 1px solid #394352;
	border-radius: 7px;
	box-shadow: 0 8px 28px #0008;
	overflow: auto;
}
.tagging { width: min(220px, calc(100vw - 16px)); }
.caption, .member small { color: var(--muted); font-size: 11px; }
.caption { padding: 6px 9px; }
.member { display: flex; align-items: center; padding-right: 4px; border-radius: 4px; }
.member button:first-child, .tagging button {
	width: 100%;
	min-width: 0;
	text-align: left;
	padding: 8px 9px;
	border-radius: 4px;
}
.member small { display: block; margin-top: 3px; }
.project-popup button > span:first-of-type { flex: 1; min-width: 0; }
.caption, .member small, .project-popup button > span:first-of-type {
	overflow: hidden;
	white-space: nowrap;
	text-overflow: ellipsis;
}
.member:hover, .tagging button:hover { background: #29303a; }
.member.selected { background: #203938; color: var(--accent); }
.tagging .manage { border-top: 1px solid var(--line); margin-top: 4px; color: var(--muted); }
</style>
