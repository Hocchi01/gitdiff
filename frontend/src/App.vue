<script setup lang="ts">
import {
	computed,
	defineAsyncComponent,
	nextTick,
	onMounted,
	onUnmounted,
	reactive,
	ref,
	watch,
} from 'vue'
import {
	ArrowDown,
	ArrowUp,
	BookOpen,
	ChevronDown,
	Columns2,
	FileCode2,
	FoldVertical,
	FolderGit2,
	FolderOpen,
	GitBranch,
	GitCommitHorizontal,
	History,
	ListTree,
	LockKeyhole,
	PanelLeft,
	Plus,
	RefreshCw,
	Rows2,
	Settings,
	X,
} from '@lucide/vue'
import { Picker } from '../bindings/github.com/Hocchi01/gitdiff'
import {
	Reader,
	type Change,
	type Commit,
	type Content,
} from '../bindings/github.com/Hocchi01/gitdiff/internal/gitreader'
import './style.css'

const DiffView = defineAsyncComponent(() => import('./DiffView.vue'))
const diff = ref<InstanceType<typeof DiffView>>()
const storageKey = 'gitdiff.repos.v1'
const repos = ref<string[]>(JSON.parse(localStorage.getItem(storageKey) ?? '[]'))
const dir = ref(repos.value[0] ?? '')
const saved = new Map<string, { hash: string; path: string }>()
const historyCache = new Map<string, { commits: Commit[]; more: boolean }>()
const branch = ref('')
const commits = ref<Commit[]>([])
const files = ref<Change[]>([])
const selected = ref<Commit>()
const file = ref<Change>()
const content = ref<Content>()
const more = ref(false)
const busy = reactive({ log: false, files: false, diff: false, picker: false })
const error = ref('')
const pickerError = ref('')
const sidebar = ref(true)
const split = ref(true)
const fold = ref(true)
const settingsKey = 'gitdiff.settings.v1'
const fallbackFontChoices = [
	{ label: 'Menlo / Consolas', value: 'Menlo, Consolas, monospace' },
	{ label: '系统等宽字体', value: 'monospace' },
]
const fontChoices = ref(fallbackFontChoices)
function readSettings() {
	try {
		const value = JSON.parse(localStorage.getItem(settingsKey) ?? '{}')
		return {
			fontFamily:
				typeof value.fontFamily === 'string' && value.fontFamily.length < 256
					? value.fontFamily
					: fallbackFontChoices[0].value,
			fontSize: [11, 12, 13, 14, 15, 16, 18, 20].includes(value.fontSize)
				? value.fontSize
				: 13,
			wordWrap: value.wordWrap === true,
		}
	} catch {
		return { fontFamily: fallbackFontChoices[0].value, fontSize: 13, wordWrap: false }
	}
}
const settings = ref(readSettings())
const settingsOpen = ref(false)
watch(settings, (value) => localStorage.setItem(settingsKey, JSON.stringify(value)), { deep: true })
const logList = ref<HTMLElement>()
const fileList = ref<HTMLElement>()
const tabs = ref<HTMLElement>()
const shortcut = navigator.platform.includes('Mac') ? '⌘ O' : 'Ctrl O'
const basename = (path: string) => path.split(/[\\/]/).pop() || path
const folder = (path: string) => path.slice(0, -basename(path).length)
const readable = (e: unknown) => (e instanceof Error ? e.message : String(e))
const date = (iso: string) =>
	new Date(iso).toLocaleString('zh-CN', {
		month: '2-digit',
		day: '2-digit',
		hour: '2-digit',
		minute: '2-digit',
		hour12: false,
	})
const statusLabel: Record<string, string> = {
	A: '新增',
	M: '修改',
	D: '删除',
	R: '重命名',
	C: '复制',
	T: '类型变化',
}
const notice = computed(() => {
	if (error.value) return error.value
	if ((busy.log && !commits.value.length) || busy.files || busy.diff) return '正在读取…'
	if (!selected.value) return '这个仓库还没有提交'
	if (!file.value) return '此次提交没有文件变更'
	return content.value?.Notice
})

// Each navigation invalidates requests for the previous repository or selection.
let logID = 0,
	filesID = 0,
	diffID = 0
async function history(append = false) {
	if (append && busy.log) return
	const id = ++logID
	if (!append) {
		++filesID
		++diffID
		busy.files = busy.diff = false
		selected.value = file.value = content.value = undefined
		branch.value = error.value = ''
		files.value = []
		commits.value = []
		more.value = false
	}
	busy.log = !!dir.value
	if (!dir.value) return
	try {
		const page = await Reader.History(dir.value, commits.value.length)
		if (id !== logID) return
		branch.value = page.Branch
		const cached = historyCache.get(dir.value)
		if (!append && cached && cached.commits[0]?.Hash === page.Commits?.[0]?.Hash) {
			commits.value = cached.commits
			more.value = cached.more
		} else {
			commits.value.push(...(page.Commits ?? []))
			more.value = page.More
		}
		historyCache.set(dir.value, { commits: commits.value, more: more.value })
		if (!append && commits.value.length) {
			const last = saved.get(dir.value)
			void selectCommit(
				commits.value.find((c) => c.Hash === last?.hash) ?? commits.value[0],
				last?.path
			)
			await nextTick()
			logList.value?.querySelector('.active')?.scrollIntoView({ block: 'nearest' })
		}
	} catch (e) {
		if (id === logID) error.value = readable(e)
	} finally {
		if (id === logID) busy.log = false
	}
}

async function selectCommit(commit: Commit, path?: string) {
	const id = ++filesID
	++diffID
	busy.diff = false
	busy.files = true
	selected.value = commit
	file.value = content.value = undefined
	files.value = []
	error.value = ''
	saved.set(dir.value, { hash: commit.Hash, path: '' })
	try {
		const result = await Reader.Changes(dir.value, commit.Hash)
		if (id !== filesID) return
		files.value = result ?? []
		if (files.value.length)
			void selectFile(files.value.find((f) => f.Path === path) ?? files.value[0])
		await nextTick()
		fileList.value?.querySelector('.active')?.scrollIntoView({ block: 'nearest' })
	} catch (e) {
		if (id === filesID) error.value = readable(e)
	} finally {
		if (id === filesID) busy.files = false
	}
}

async function selectFile(change: Change) {
	const id = ++diffID
	busy.diff = true
	file.value = change
	saved.set(dir.value, { hash: selected.value!.Hash, path: change.Path })
	error.value = ''
	content.value = undefined
	try {
		const result = await Reader.Compare(dir.value, change)
		if (id === diffID) content.value = result
	} catch (e) {
		if (id === diffID) error.value = readable(e)
	} finally {
		if (id === diffID) busy.diff = false
	}
}

async function open() {
	if (busy.picker) return
	busy.picker = true
	pickerError.value = ''
	try {
		const path = await Picker.Choose()
		if (!path) return
		if (!repos.value.includes(path)) repos.value.push(path)
		if (dir.value === path) void history()
		dir.value = path
	} catch (e) {
		pickerError.value = readable(e)
	} finally {
		busy.picker = false
	}
}

function close(path: string) {
	const index = repos.value.indexOf(path)
	repos.value.splice(index, 1)
	saved.delete(path)
	historyCache.delete(path)
	if (dir.value === path) dir.value = repos.value[index] ?? repos.value[index - 1] ?? ''
	else saveTabs()
}

function saveTabs() {
	const paths = repos.value.filter((path) => path !== dir.value)
	if (dir.value) paths.unshift(dir.value)
	localStorage.setItem(storageKey, JSON.stringify(paths))
}

watch(
	dir,
	async () => {
		pickerError.value = ''
		saveTabs()
		void history()
		await nextTick()
		tabs.value?.querySelector('.active')?.scrollIntoView({ inline: 'nearest' })
	},
	{ immediate: true }
)

function keydown(e: KeyboardEvent) {
	if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'o') {
		e.preventDefault()
		void open()
	}
}
onMounted(() => window.addEventListener('keydown', keydown))
onMounted(async () => {
	try {
		const installed = await Picker.Fonts()
		const scanned = (installed ?? []).map((name) => ({
			label: name,
			value: JSON.stringify(name) + ', monospace',
		}))
		const choices = [...scanned, ...fallbackFontChoices]
		if (!choices.some((font) => font.value === settings.value.fontFamily)) {
			choices.unshift({ label: settings.value.fontFamily, value: settings.value.fontFamily })
		}
		fontChoices.value = choices
	} catch (e) {
		pickerError.value = readable(e)
	}
})
onUnmounted(() => window.removeEventListener('keydown', keydown))
</script>

<template>
	<header>
		<div class="brand">
			<img
				src="./logo.svg"
				width="26"
				alt=""
			/>GitDiff
		</div>
		<nav ref="tabs">
			<div
				class="tab"
				v-for="repo in repos"
				:key="repo"
				:class="{ active: repo === dir }"
			>
				<button
					:title="repo"
					@click="dir = repo"
				>
					<FolderGit2 :size="15" /><span>{{ basename(repo) }}</span>
				</button>
				<button
					class="icon"
					:title="'关闭 ' + repo"
					@click="close(repo)"
				>
					<X :size="14" />
				</button>
			</div>
		</nav>
		<button
			v-if="dir"
			class="icon add"
			:title="'打开仓库  ' + shortcut"
			@click="open"
		>
			<Plus :size="18" />
		</button>
		<div class="spacer"></div>
		<span class="safe"><LockKeyhole :size="13" />只读</span>
	</header>
	<div
		v-if="pickerError"
		role="alert"
	>
		{{ pickerError
		}}<button
			class="icon"
			title="关闭提示"
			@click="pickerError = ''"
		>
			<X :size="15" />
		</button>
	</div>
	<main
		v-if="!dir"
		class="welcome"
	>
		<div
			class="drawing"
			aria-hidden="true"
		>
			<svg
				viewBox="0 0 400 156"
				fill="none"
				stroke-linecap="round"
			>
				<path
					d="M23 79h354"
					stroke="#35414f"
					stroke-dasharray="3 6"
				/>
				<g
					v-for="(color, i) in ['#fb8995', '#59dfc3']"
					:key="i"
					:transform="'translate(' + (i ? 219 : 43) + ' 15)'"
				>
					<rect
						width="138"
						height="124"
						rx="10"
						fill="#1c222c"
						stroke="#3b4759"
					/>
					<path
						d="M0 26h138"
						stroke="#3b4759"
					/>
					<path
						d="M14 13h1m7 0h1m7 0h1"
						stroke-width="4"
						stroke="#647289"
					/>
					<path
						d="M18 43h54M32 56h23m9 0h31M32 94h39m10 0h20m-83 13h24"
						stroke-width="4"
						stroke="#46546b"
					/>
					<rect
						y="64"
						width="138"
						height="21"
						:fill="color"
						opacity=".12"
					/>
					<path
						d="M14 74h8m11 0h24m9 0h45"
						:stroke="color"
						stroke-width="3"
					/>
					<path
						v-if="i"
						d="M18 70v8"
						:stroke="color"
						stroke-width="3"
					/>
				</g>
				<path
					d="M181 88h37"
					stroke="#62d9c1"
					stroke-width="2"
				/>
				<circle
					cx="200"
					cy="88"
					r="6"
					fill="#14171d"
					stroke="#62d9c1"
					stroke-width="3"
				/>
			</svg>
		</div>
		<h1>打开 Git 仓库</h1>
		<p>在同一个窗口切换本地项目，查看提交历史与代码差异。</p>
		<button
			class="primary"
			@click="open"
			:disabled="busy.picker"
		>
			<FolderOpen :size="18" />选择仓库目录 <kbd>{{ shortcut }}</kbd>
		</button>
	</main>
	<main v-else>
		<aside v-if="sidebar">
			<div class="bar">
				<History :size="16" />提交历史
				<div class="spacer"></div>
				<span
					class="branch"
					:title="branch"
					><GitBranch :size="14" />{{ branch }}</span
				>
				<button
					class="icon"
					title="刷新仓库"
					@click="history()"
				>
					<RefreshCw :size="15" />
				</button>
			</div>
			<div
				class="scroll"
				ref="logList"
			>
				<button
					v-for="c in commits"
					:key="c.Hash"
					class="commit"
					:class="{ active: selected?.Hash === c.Hash }"
					:title="c.Subject + '\n' + c.Hash + '\n' + c.Author + ' · ' + c.Date"
					@click="selectCommit(c)"
				>
					<GitCommitHorizontal :size="16" />
					<span>{{ c.Subject || '（无提交信息）' }}</span>
					<small
						><code>{{ c.Hash.slice(0, 7) }}</code
						><span>{{ c.Author }}</span
						>{{ date(c.Date) }}</small
					>
				</button>
				<button
					class="more"
					v-if="more"
					:disabled="busy.log"
					@click="history(true)"
				>
					<ChevronDown :size="14" />{{ busy.log ? '正在加载' : '更早的提交' }}
				</button>
			</div>
			<div class="bar files">
				<ListTree :size="16" />变更文件 <small>{{ files.length }}</small>
			</div>
			<div
				class="scroll"
				ref="fileList"
			>
				<button
					class="file"
					v-for="f in files"
					:key="f.Path"
					:class="{ active: file?.Path === f.Path }"
					:title="(f.OldPath ? f.OldPath + ' → ' : '') + f.Path"
					@click="selectFile(f)"
				>
					<b
						:class="f.Status"
						:title="statusLabel[f.Status]"
						>{{ f.Status }}</b
					>
					<span>{{ basename(f.Path) }}</span
					><small>{{ folder(f.Path) }}</small>
				</button>
			</div>
		</aside>
		<section>
			<div class="bar">
				<button
					class="icon"
					title="切换侧栏"
					@click="sidebar = !sidebar"
				>
					<PanelLeft :size="16" />
				</button>
				<FileCode2
					v-if="file"
					:size="16"
				/><span
					class="path"
					:title="file?.Path"
					>{{ file?.Path || '代码差异' }}</span
				>
				<div class="spacer"></div>
				<button
					class="icon"
					:disabled="!diff"
					title="上一处变更"
					@click="diff?.jump('previous')"
				>
					<ArrowUp :size="16" />
				</button>
				<button
					class="icon"
					:disabled="!diff"
					title="下一处变更"
					@click="diff?.jump('next')"
				>
					<ArrowDown :size="16" />
				</button>
				<button
					class="icon"
					:class="{ on: fold }"
					title="折叠未修改区域"
					@click="fold = !fold"
				>
					<FoldVertical :size="16" />
				</button>
				<div class="modes">
					<button
						:class="{ on: split }"
						@click="split = true"
					>
						<Columns2 :size="14" />双栏
					</button>
					<button
						:class="{ on: !split }"
						@click="split = false"
					>
						<Rows2 :size="14" />行内
					</button>
				</div>
				<button
					class="icon"
					:class="{ on: settingsOpen }"
					title="代码显示设置"
					:aria-expanded="settingsOpen"
					@click="settingsOpen = !settingsOpen"
				>
					<Settings :size="16" />
				</button>
				<div v-if="settingsOpen" class="settings-panel">
					<label>
						<span>代码字体</span>
						<select v-model="settings.fontFamily">
							<option v-for="font in fontChoices" :key="font.value" :value="font.value">
								{{ font.label }}
							</option>
						</select>
					</label>
					<label>
						<span>字号</span>
						<select v-model.number="settings.fontSize">
							<option v-for="size in [11, 12, 13, 14, 15, 16, 18, 20]" :key="size" :value="size">
								{{ size }} px
							</option>
						</select>
					</label>
					<label class="settings-toggle">
						<span>自动换行</span>
						<input type="checkbox" v-model="settings.wordWrap" />
					</label>
				</div>
			</div>
			<div
				v-if="file"
				class="versions"
			>
				<span>{{ file.OldPath || '修改前' }} · {{ file.OldMode }}</span>
				<span
					>{{ file.OldPath ? file.Path : '修改后' }} · {{ file.Mode }} ·
					{{ selected?.Hash.slice(0, 7) }}</span
				>
			</div>
			<div
				v-if="notice"
				class="notice"
			>
				<BookOpen :size="26" />{{ notice }}
			</div>
			<DiffView
				v-else-if="content && file"
				ref="diff"
				:path="file.Path"
				:original="content.Original"
				:modified="content.Modified"
				:split="split"
				:fold="fold"
				:font-family="settings.fontFamily"
				:font-size="settings.fontSize"
				:word-wrap="settings.wordWrap"
			/>
		</section>
	</main>
	<footer>
		<FolderGit2 :size="14" /><span>{{ dir || '本地仓库' }}</span>
		<div class="spacer"></div>
		<template v-if="selected"
			><GitCommitHorizontal :size="15" /><code>{{ selected.Hash.slice(0, 7) }}</code
			><span>{{ selected.Subject }}</span></template
		>
		<template v-else>GitDiff · 0.1.0</template>
	</footer>
</template>
