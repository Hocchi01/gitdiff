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
	ExternalLink,
	FileCode2,
	FileText,
	FoldVertical,
	FolderGit2,
	FolderOpen,
	GitBranch,
	GitCommitHorizontal,
	History,
	ChevronRight,
	ListTree,
	LoaderCircle,
	PanelLeft,
	Plus,
	RefreshCw,
	Rows2,
	X,
} from '@lucide/vue'
import { Events } from '@wailsio/runtime'
import { Picker } from '../bindings/github.com/Hocchi01/gitdiff'
import { Service as Updater } from '../bindings/github.com/Hocchi01/gitdiff/internal/appupdate'
import {
	Reader,
	type Change,
	type Commit,
	type Content,
	type Entry,
	type PushInfo,
	type PullInfo,
	type TabStatus,
} from '../bindings/github.com/Hocchi01/gitdiff/internal/gitreader'
import './style.css'
import GlobalSettings from './GlobalSettings.vue'
import ProjectTabs from './ProjectTabs.vue'
import { readTags } from './projectTags'

const DiffView = defineAsyncComponent(() => import('./DiffView.vue'))
const FileView = defineAsyncComponent(() => import('./FileView.vue'))
const ImageView = defineAsyncComponent(() => import('./ImageView.vue'))
const diff = ref<InstanceType<typeof DiffView>>()
const storageKey = 'gitdiff.repos.v1'
const repos = ref<string[]>(JSON.parse(localStorage.getItem(storageKey) ?? '[]'))
const dir = ref(repos.value[0] ?? '')
const version = ref('')
const tabStatus = reactive(new Map<string, TabStatus | 'folder' | null>())
const isRepo = computed(() => tabStatus.has(dir.value) && tabStatus.get(dir.value) !== 'folder')
const queued = new Set<string>()
const running = new Map<string, symbol>()

function queueStatus(repo: string) {
	if (repo === dir.value || !repos.value.includes(repo)) return
	queued.add(repo)
	runQueue()
}

async function readTabStatus(repo: string) {
	if (!await Reader.IsRepository(repo)) return 'folder' as const
	return Reader.RepoStatus(repo)
}

function runQueue() {
	for (const repo of queued) {
		if (running.size >= 3) return
		if (running.has(repo)) continue
		queued.delete(repo)
		const token = Symbol()
		running.set(repo, token)
		const current = () => running.get(repo) === token && !queued.has(repo) && repo !== dir.value
		readTabStatus(repo).then(status => {
			if (current()) tabStatus.set(repo, status)
		}).catch(() => {
			if (current()) tabStatus.set(repo, null)
		}).finally(() => {
			running.delete(repo)
			runQueue()
		})
	}
}

function invalidateStatus(repo: string) {
	queued.delete(repo)
	// Keep the slot occupied until the previous request finishes.
	if (running.has(repo)) running.set(repo, Symbol())
}

function refreshAll() {
	window.clearTimeout(refreshTimer)
	void refresh()
	repos.value.forEach(queueStatus)
}
const saved = new Map<string, { hash: string; path: string }>()
const historyCache = new Map<string, { commits: Commit[]; more: boolean }>()
const branch = ref('')
const pushInfo = ref<PushInfo>()
const pullInfo = ref<PullInfo>()
const pushError = ref('')
const pullError = ref('')
const pushing = reactive(new Set<string>())
const pulling = reactive(new Set<string>())
const isPushing = computed(() => pushing.has(dir.value))
const isPulling = computed(() => pulling.has(dir.value))
const isSyncing = computed(() => isPushing.value || isPulling.value)
const canPush = computed(() => !isSyncing.value && !pushError.value && !pushInfo.value?.Reason && (pushInfo.value?.Ahead ?? 0) > 0)
const canPull = computed(() => !isSyncing.value && !!pullInfo.value && !pullError.value && !pullInfo.value.Reason)
const pushTitle = computed(() => {
	const info = pushInfo.value
	if (isPushing.value) return '正在推送…'
	if (pushError.value) return pushError.value
	if (!info) return '正在读取上游状态…'
	if (info.Reason) return info.Reason
	const target = info.Remote + '/' + info.Target.replace(/^refs\/heads\//, '')
	return info.Ahead ? `将 ${info.Ahead} 个提交推送到 ${target}` : `没有待推送到 ${target} 的提交`
})
const message = ref<{ text: string; success: boolean }>()
let messageTimer: number | undefined
function notify(text: string, success = false) {
	window.clearTimeout(messageTimer)
	message.value = { text, success }
	if (success) messageTimer = window.setTimeout(() => { message.value = undefined }, 3500)
}
async function push() {
	const repo = dir.value
	const info = pushInfo.value
	if (!repo || !info || !canPush.value) return
	pushing.add(repo)
	message.value = undefined
	try {
		await Reader.Push(repo, info, settings.value.useSystemProxy ? '' : settings.value.proxyAddress)
		notify(`${basename(repo)} · ${info.Branch} 推送成功`, true)
	} catch (e) {
		notify(`${basename(repo)} · ${info.Branch} 推送失败：${readable(e)}`)
	} finally {
		pushing.delete(repo)
		if (repo === dir.value) {
			pushInfo.value = undefined
			void refresh()
		} else queueStatus(repo)
	}
}
const pullTitle = computed(() => {
	const info = pullInfo.value
	if (isPulling.value) return '正在拉取…'
	if (pullError.value) return pullError.value
	if (!info) return '正在读取上游状态…'
	if (info.Reason) return info.Reason
	const target = info.Remote + '/' + info.Target.replace(/^refs\/heads\//, '')
	return info.Behind ? `将从 ${target} 拉取 ${info.Behind} 个提交` : `从 ${target} 拉取最新提交`
})
async function pull() {
	const repo = dir.value
	const info = pullInfo.value
	if (!repo || !info || !canPull.value) return
	pulling.add(repo)
	message.value = undefined
	try {
		await Reader.Pull(repo, info, settings.value.useSystemProxy ? '' : settings.value.proxyAddress)
		notify(`${basename(repo)} · ${info.Branch} 拉取成功`, true)
	} catch (e) {
		notify(`${basename(repo)} · ${info.Branch} 拉取失败：${readable(e)}`)
	} finally {
		pulling.delete(repo)
		if (repo === dir.value) {
			pullInfo.value = undefined
			pushInfo.value = undefined
			void refresh()
		} else queueStatus(repo)
	}
}
const commits = ref<Commit[]>([])
const files = ref<Change[]>([])
const selected = ref<Commit>()
const file = ref<Change>()
const content = ref<Content>()
const worktreeFiles = ref<Change[]>([])
const viewMode = ref<'tree' | 'worktree' | 'commit'>('worktree')
const listMode = ref<'worktree' | 'commit'>('worktree')
const treeCache = reactive<Record<string, Entry[]>>({})
const treeBusy = reactive<Record<string, boolean>>({})
let treeRequestID = 0
const more = ref(false)
const busy = reactive({ log: false, files: false, diff: false, picker: false })
const error = ref('')
const pickerError = ref('')
const sidebar = ref(true)
type PanelState = { tree: boolean; history: boolean; files: boolean; expanded: string[] }
const panelStorageKey = 'gitdiff.sidebar.v1'
const panelStates = reactive<Record<string, PanelState>>((() => {
	try { return JSON.parse(localStorage.getItem(panelStorageKey) ?? '{}') } catch { return {} }
})())
function panelState(path = dir.value): PanelState {
	if (!panelStates[path]) panelStates[path] = { tree: true, history: true, files: true, expanded: [] }
	return panelStates[path]
}
function savePanelState() { localStorage.setItem(panelStorageKey, JSON.stringify(panelStates)) }
function togglePanel(name: 'tree' | 'history' | 'files') {
	const state = panelState()
	state[name] = !state[name]
	savePanelState()
}
type DisplayMode = 'split' | 'inline' | 'full'
const displayMode = ref<DisplayMode>('split')
const hasChange = computed(() => !!file.value?.Status)
const showDiff = computed(() => hasChange.value && displayMode.value !== 'full')
const fold = ref(true)
const settingsKey = 'gitdiff.settings.v1'
const fallbackFontChoices = [
	{ label: 'Menlo', value: 'Menlo' },
	{ label: 'Consolas', value: 'Consolas' },
	{ label: '系统等宽字体', value: 'monospace' },
]
const fontChoices = ref(fallbackFontChoices)
function readSettings() {
	try {
		const value = JSON.parse(localStorage.getItem(settingsKey) ?? '{}')
		return {
			tags: readTags(value.tags),
			fontFamilies: Array.isArray(value.fontFamilies)
				? value.fontFamilies
						.filter((font: unknown): font is string =>
							typeof font === 'string' && font.length > 0 && font.length < 256,
						)
						.slice(0, 12)
				: typeof value.fontFamily === 'string' && value.fontFamily.length < 256
					? [value.fontFamily]
					: fallbackFontChoices.map(font => font.value),
			fontSize: [11, 12, 13, 14, 15, 16, 18, 20].includes(value.fontSize)
				? value.fontSize
				: 13,
			wordWrap: value.wordWrap === true,
			useSystemProxy: value.useSystemProxy !== false || !value.proxyAddress,
			proxyAddress: typeof value.proxyAddress === 'string' ? value.proxyAddress : '',
		}
	} catch {
		return { tags: [], fontFamilies: fallbackFontChoices.map(font => font.value), fontSize: 13, wordWrap: false, useSystemProxy: true, proxyAddress: '' }
	}
}
const settings = ref(readSettings())
const fontFamily = computed(() => {
	const families = settings.value.fontFamilies.length ? [...settings.value.fontFamilies] : fallbackFontChoices.map(font => font.value)
	if (!families.includes('monospace')) families.push('monospace')
	return families.join(', ')
})
watch(settings, (value) => localStorage.setItem(settingsKey, JSON.stringify(value)), { deep: true })
const logList = ref<HTMLElement>()
const fileList = ref<HTMLElement>()
const globalSettings = ref<InstanceType<typeof GlobalSettings>>()
const shortcut = navigator.platform.includes('Mac') ? '⌘ O' : 'Ctrl O'
const basename = (path: string) => path.split(/[\\/]/).pop() || path
const folder = (path: string) => path.slice(0, -basename(path).length)
const visibleTree = computed(() => {
	const result: Array<{ entry: Entry; depth: number }> = []
	const expanded = panelState().expanded
	function visit(parent: string, depth: number) {
		for (const entry of treeCache[parent] ?? []) {
			result.push({ entry, depth })
			if (entry.IsDir && expanded.includes(entry.Path)) visit(entry.Path, depth + 1)
		}
	}
	visit('', 0)
	return result
})
const treeStatus = computed(() => {
	const priority: Record<string, number> = { M: 3, T: 3, D: 2, A: 1, '?': 1, R: 1, C: 1 }
	const labels: Record<string, string> = { M: '已修改', T: '类型已修改', D: '已删除', A: '新增', '?': '未跟踪', R: '已重命名', C: '已复制' }
	const result: Record<string, { status: string; label: string; priority: number }> = {}
	function mark(path: string, status: string) {
		const value = { status, label: labels[status] ?? '有未提交变更', priority: priority[status] ?? 0 }
		const previous = result[path]
		if (!previous || value.priority > previous.priority) result[path] = value
	}
	for (const change of worktreeFiles.value) {
		mark(change.Path, change.Status)
		if (change.OldPath) mark(change.OldPath, 'D')
		const path = change.Path.includes('/') ? change.Path.slice(0, change.Path.lastIndexOf('/')) : ''
		let parent = path
		while (parent) {
			mark(parent, change.Status)
			parent = parent.includes('/') ? parent.slice(0, parent.lastIndexOf('/')) : ''
		}
		if (change.OldPath) {
			let oldParent = change.OldPath.includes('/') ? change.OldPath.slice(0, change.OldPath.lastIndexOf('/')) : ''
			while (oldParent) {
				mark(oldParent, 'D')
				oldParent = oldParent.includes('/') ? oldParent.slice(0, oldParent.lastIndexOf('/')) : ''
			}
		}
	}
	return result
})
async function loadTree(path: string, force = false) {
	if (treeBusy[path] || (!force && treeCache[path])) return
	const requestID = treeRequestID
	const repo = dir.value
	treeBusy[path] = true
	try {
		const entries = await Reader.Tree(repo, path)
		if (requestID === treeRequestID) treeCache[path] = entries ?? []
	} catch (e) {
		if (requestID === treeRequestID && (!force || !path)) notify(readable(e))
	}
	finally { if (requestID === treeRequestID) treeBusy[path] = false }
}
function refreshTree() {
	const expanded = new Set(['', ...panelState().expanded])
	for (const path of Object.keys(treeCache)) {
		if (!expanded.has(path)) delete treeCache[path]
	}
	for (const path of expanded) void loadTree(path, true)
}
async function toggleTree(entry: Entry) {
	const expanded = panelState().expanded
	const index = expanded.indexOf(entry.Path)
	if (index >= 0) expanded.splice(index, 1)
	else {
		expanded.push(entry.Path)
		await loadTree(entry.Path)
	}
	savePanelState()
}
const readable = (e: unknown) => (e instanceof Error ? e.message : String(e))
const fileMenu = ref<{ path: string; left: number; top: number }>()
const filePopup = ref<HTMLElement>()
function showFileMenu(event: MouseEvent, path: string) {
	const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
	fileMenu.value = { path, left: event.clientX || rect.left, top: event.clientY || rect.bottom }
}
function dismissFileMenu() {
	fileMenu.value = undefined
}
watch(fileMenu, (menu, _, onCleanup) => {
	const popup = filePopup.value
	if (!menu || !popup) return
	menu.left = Math.max(8, Math.min(menu.left, window.innerWidth - popup.offsetWidth - 8))
	menu.top = Math.max(8, Math.min(menu.top, window.innerHeight - popup.offsetHeight - 8))
	popup.querySelector('button')?.focus({ preventScroll: true })
	const outside = (event: Event) => {
		if (!popup.contains(event.target as Node)) dismissFileMenu()
	}
	document.addEventListener('pointerdown', outside, true)
	window.addEventListener('blur', dismissFileMenu)
	window.addEventListener('resize', dismissFileMenu)
	onCleanup(() => {
		document.removeEventListener('pointerdown', outside, true)
		window.removeEventListener('blur', dismissFileMenu)
		window.removeEventListener('resize', dismissFileMenu)
	})
}, { flush: 'post' })
async function openLocalFile(path: string) {
	dismissFileMenu()
	try {
		await Picker.OpenFile(dir.value, path)
	} catch (e) {
		notify(`无法打开 ${path}：${readable(e)}`)
	}
}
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
	if ((busy.log && !commits.value.length) || (busy.files && viewMode.value === 'commit') || busy.diff) return '正在读取…'
	if (!file.value && !isRepo.value) return '选择文件查看内容'
	if (!file.value) return selected.value ? '此次提交没有文件变更' : '选择目录文件或变更记录查看内容'
	if (content.value?.Notice && !content.value.ImageData && !content.value.OriginalImage && !content.value.ModifiedImage) return content.value.Notice
	return undefined
})

// Each navigation invalidates requests for the previous repository or selection.
let logID = 0,
	filesID = 0,
	diffID = 0
let refreshTimer: number | undefined
let refreshPending = false
function scheduleRefresh() {
	if (!dir.value || busy.picker) return
	window.clearTimeout(refreshTimer)
	refreshTimer = window.setTimeout(refreshAll, 300)
}
function onVisible() {
	// Native restore/focus can precede the WebView's visibility update.
	if (!document.hidden) scheduleRefresh()
}

function clearSelection() {
	++filesID
	++diffID
	busy.files = busy.diff = false
	viewMode.value = listMode.value = 'worktree'
	selected.value = file.value = content.value = undefined
	branch.value = error.value = pushError.value = pullError.value = ''
	pushInfo.value = undefined
	pullInfo.value = undefined
	files.value = []
	commits.value = []
	more.value = false
	worktreeFiles.value = []
}

async function refresh(append = false) {
	const repo = dir.value
	if (!repo) return
	if (busy.log) {
		if (!append) refreshPending = true
		return
	}
	const id = ++logID
	busy.log = true
	try {
		if (!append) refreshTree()
		const repository = await Reader.IsRepository(repo)
		if (id !== logID) return
		if (!repository) {
			const path = viewMode.value === 'tree' ? file.value?.Path : undefined
			if (isRepo.value) {
				clearSelection()
				historyCache.delete(repo)
				saved.delete(repo)
			}
			tabStatus.set(repo, 'folder')
			if (path) {
				viewMode.value = 'tree'
				void loadContent(treeFile(path))
			}
			return
		}
		if (append) {
			const page = await Reader.History(repo, commits.value.length)
			if (id !== logID) return
			commits.value.push(...(page.Commits ?? []))
			more.value = page.More
			historyCache.set(repo, { commits: commits.value, more: more.value })
			return
		}
		const [page, pending, status, incomingStatus] = await Promise.all([
			Reader.History(repo, 0),
			Reader.WorktreeStatus(repo),
			Reader.PushStatus(repo).catch(e => readable(e)),
			Reader.PullStatus(repo).catch(e => readable(e)),
		])
		if (id !== logID) return
		const incoming = page.Commits ?? []
		const cached = historyCache.get(repo)
		const overlap = cached?.commits.length ? incoming.findIndex(c => c.Hash === cached.commits[0].Hash) : -1
		commits.value = cached && overlap >= 0
			? (overlap === 0 ? cached.commits : [...incoming.slice(0, overlap), ...cached.commits])
			: incoming
		more.value = cached && overlap >= 0 ? cached.more : page.More
		historyCache.set(repo, { commits: commits.value, more: more.value })
		branch.value = page.Branch
		worktreeFiles.value = pending.Changes ?? []
		pushInfo.value = undefined
		if (typeof status === 'string') pushError.value = status
		else if (status.Branch !== page.Branch || status.Head !== (incoming[0]?.Hash ?? '')) {
			pushError.value = '分支已变化，请刷新后重试'
		} else {
			pushError.value = ''
			pushInfo.value = status
		}
		pullInfo.value = undefined
		if (typeof incomingStatus === 'string') pullError.value = incomingStatus
		else if (incomingStatus.Branch !== page.Branch || incomingStatus.Head !== (incoming[0]?.Hash ?? '')) {
			pullError.value = '分支已变化，请刷新后重试'
		} else {
			pullError.value = ''
			pullInfo.value = incomingStatus
		}
		tabStatus.set(repo, {
			Dirty: pending.Dirty,
			Ahead: pushInfo.value?.Ahead ?? 0,
			Reason: pushError.value || (pushInfo.value?.AheadKnown ? '' : pushInfo.value?.Reason ?? ''),
		})

		// A new HEAD does not invalidate the historical diff being read.
		if (viewMode.value === 'commit' && selected.value) return
		if (file.value) {
			const path = file.value.Path
			const updated = worktreeFiles.value.find(f => f.Path === path)
			if (!updated) viewMode.value = 'tree'
			void loadContent(updated ?? treeFile(path))
		} else if (worktreeFiles.value.length) selectWorktree()
		else if (commits.value.length) {
			const last = saved.get(repo)
			void selectCommit(commits.value.find(c => c.Hash === last?.hash) ?? commits.value[0], last?.path)
			await nextTick()
			if (id === logID) logList.value?.querySelector('.active')?.scrollIntoView({ block: 'nearest' })
		}
	} catch (e) {
		if (id === logID) {
			if (!append) {
				pushError.value = readable(e)
				tabStatus.set(repo, null)
			}
			notify(readable(e))
		}
	} finally {
		if (id === logID) {
			busy.log = false
			if (refreshPending) {
				refreshPending = false
				void refresh()
			}
		}
	}
}

async function loadContent(refreshFile?: Change) {
	const id = ++diffID
	const change = refreshFile ?? file.value
	busy.diff = !!change && !refreshFile
	if (!refreshFile) content.value = undefined
	error.value = ''
	if (!change) return
	try {
		let result: Content
		if (!change.Status || displayMode.value === 'full') result = await Reader.ReadFile(dir.value, change.Path)
		else if (viewMode.value === 'commit') result = await Reader.Compare(dir.value, change)
		else result = await Reader.CompareWorktree(dir.value, change)
		if (id === diffID) {
			if (refreshFile) file.value = refreshFile
			content.value = result
		}
	} catch (e) {
		if (id === diffID) {
			if (refreshFile && content.value) notify(readable(e))
			else error.value = readable(e)
		}
	}
	finally { if (id === diffID) busy.diff = false }
}

function changeMode(mode: DisplayMode) {
	const wasDiff = showDiff.value
	displayMode.value = mode
	if (wasDiff !== showDiff.value) void loadContent()
}

function selectWorktree(change = worktreeFiles.value[0]) {
	++filesID
	busy.files = false
	viewMode.value = listMode.value = 'worktree'
	selected.value = undefined
	file.value = change
	void loadContent()
}

function showCommitChanges() {
	listMode.value = 'commit'
	const commit = selected.value ?? commits.value[0]
	if (commit) void selectCommit(commit)
	else { viewMode.value = 'commit'; file.value = content.value = undefined }
}

function treeFile(path: string) {
	return worktreeFiles.value.find(f => f.Path === path && f.Status !== 'D') ??
		{ Path: path, OldPath: '', Status: '', Before: '', After: '', OldMode: '', Mode: '' }
}

function selectTreeFile(path: string) {
	viewMode.value = 'tree'
	file.value = treeFile(path)
	void loadContent()
}

async function selectCommit(commit: Commit, path?: string) {
	const id = ++filesID
	++diffID
	busy.diff = false
	busy.files = true
	selected.value = commit
	viewMode.value = 'commit'
	listMode.value = 'commit'
	file.value = content.value = undefined
	files.value = []
	error.value = ''
	saved.set(dir.value, { hash: commit.Hash, path: '' })
	try {
		const result = await Reader.Changes(dir.value, commit.Hash)
		if (id !== filesID) return
		files.value = result ?? []
		if (viewMode.value === 'commit' && files.value.length)
			selectFile(files.value.find((f) => f.Path === path) ?? files.value[0])
		await nextTick()
		fileList.value?.querySelector('.active')?.scrollIntoView({ block: 'nearest' })
	} catch (e) {
		if (id === filesID && viewMode.value === 'commit') error.value = readable(e)
	} finally {
		if (id === filesID) busy.files = false
	}
}

function selectFile(change: Change) {
	viewMode.value = 'commit'
	file.value = change
	saved.set(dir.value, { hash: selected.value!.Hash, path: change.Path })
	void loadContent()
}

async function open() {
	if (busy.picker) return
	busy.picker = true
	pickerError.value = ''
	try {
		const path = await Picker.Choose()
		if (!path) return
		if (!repos.value.includes(path)) repos.value.push(path)
		if (dir.value === path) void refresh()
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
	invalidateStatus(path)
	tabStatus.delete(path)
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
	(repo, previous) => {
		dismissFileMenu()
		invalidateStatus(repo)
		if (previous && busy.log) queueStatus(previous)
		pickerError.value = ''
		panelState()
		++logID
		refreshPending = busy.log = false
		clearSelection()
		treeRequestID++
		for (const path of Object.keys(treeCache)) delete treeCache[path]
		for (const path of Object.keys(treeBusy)) delete treeBusy[path]
		saveTabs()
		savePanelState()
		void refresh()
	},
	{ immediate: true }
)

function keydown(e: KeyboardEvent) {
	if (document.querySelector('[data-settings-drawer]')) return
	if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'o') {
		e.preventDefault()
		void open()
	}
}
const stopEvents: Array<() => void> = []
onMounted(() => {
	repos.value.forEach(queueStatus)
	void Updater.Version().then(value => { version.value = value }).catch(() => {})
	window.addEventListener('keydown', keydown)
	window.addEventListener('focus', scheduleRefresh)
	document.addEventListener('visibilitychange', onVisible)
	const { Common, Mac } = Events.Types
	for (const name of [Common.WindowFocus, Common.WindowRestore, Common.WindowShow,
		Common.WindowUnMinimise]) {
		stopEvents.push(Events.On(name, scheduleRefresh))
	}
	stopEvents.push(Events.On(Mac.WindowDidChangeOcclusionState, onVisible))
})
onMounted(async () => {
	try {
		const installed = await Picker.Fonts()
		const scanned = (installed ?? []).map((name) => ({
			label: name,
			value: JSON.stringify(name),
		}))
		const choices = [...scanned, ...fallbackFontChoices]
		for (const family of settings.value.fontFamilies) {
			if (!choices.some((font) => font.value === family)) choices.unshift({ label: family, value: family })
		}
		fontChoices.value = choices
	} catch (e) {
		pickerError.value = readable(e)
	}
})
onUnmounted(() => {
	window.removeEventListener('keydown', keydown)
	window.removeEventListener('focus', scheduleRefresh)
	document.removeEventListener('visibilitychange', onVisible)
	stopEvents.forEach(stop => stop())
	window.clearTimeout(refreshTimer)
	window.clearTimeout(messageTimer)
})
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
		<ProjectTabs v-model="dir" v-model:tags="settings.tags" :repos="repos" :statuses="tabStatus"
			@close="close" @manage-tags="globalSettings?.openTags()" />
		<button
			v-if="dir"
			class="icon add"
			:title="'打开目录  ' + shortcut"
			@click="open"
		>
			<Plus :size="18" />
		</button>
		<div class="spacer"></div>
		<GlobalSettings ref="globalSettings" v-model="settings" :fonts="fontChoices" />
	</header>
	<div v-if="message" class="notification" :class="{ success: message.success }" :role="message.success ? 'status' : 'alert'">
		<span>{{ message.text }}</span>
		<button class="icon" title="关闭提示" @click="message = undefined"><X :size="15" /></button>
	</div>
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
		<h1>打开本地目录</h1>
		<p>浏览目录文件，或打开 Git 仓库查看提交历史与代码差异。</p>
		<button
			class="primary"
			@click="open"
			:disabled="busy.picker"
		>
			<FolderOpen :size="18" />选择目录 <kbd>{{ shortcut }}</kbd>
		</button>
	</main>
	<main v-else>
		<aside v-if="sidebar" @scroll.capture="dismissFileMenu">
			<section class="sidebar-panel" :class="{ collapsed: !panelState().tree }">
				<div class="panel-title">
					<button class="panel-toggle" :aria-expanded="panelState().tree" @click="togglePanel('tree')">
						<ChevronRight :size="14" :class="{ rotated: panelState().tree }" /><component :is="isRepo ? FolderGit2 : FolderOpen" :size="15" />项目目录
					</button>
					<span class="spacer"></span><button class="icon" title="刷新项目目录" @click="refreshAll"><RefreshCw :size="14" /></button>
				</div>
				<div v-if="panelState().tree" class="scroll tree-list">
					<div v-if="treeBusy[''] && !treeCache['']" class="empty-list">正在读取目录…</div>
					<div v-else-if="treeCache['']?.length === 0" class="empty-list">目录为空</div>
					<button v-for="row in visibleTree" :key="row.entry.Path" class="tree-row"
						:class="[
							{ active: viewMode === 'tree' && file?.Path === row.entry.Path },
							treeStatus[row.entry.Path] ? 'tree-status-' + treeStatus[row.entry.Path].status : '',
						]"
						:style="{ paddingLeft: (9 + row.depth * 14) + 'px' }"
						:title="row.entry.Path + (treeStatus[row.entry.Path] ? ' · ' + treeStatus[row.entry.Path].label : '')"
						@contextmenu.prevent="!row.entry.IsDir && showFileMenu($event, row.entry.Path)"
						@click="row.entry.IsDir ? toggleTree(row.entry) : selectTreeFile(row.entry.Path)">
						<ChevronRight v-if="row.entry.IsDir" :size="13" :class="{ rotated: panelState().expanded.includes(row.entry.Path) }" />
						<span v-else class="tree-indent"></span>
						<FolderOpen v-if="row.entry.IsDir" :size="15" />
						<FileCode2 v-else :size="14" />
						<span>{{ row.entry.Name }}</span>
					</button>
				</div>
			</section>
			<section v-if="isRepo" class="sidebar-panel history-panel" :class="{ collapsed: !panelState().history }">
				<div class="panel-title">
					<button class="panel-toggle" :aria-expanded="panelState().history" @click="togglePanel('history')">
						<ChevronRight :size="14" :class="{ rotated: panelState().history }" /><History :size="15" />提交历史
					</button>
					<span class="spacer"></span>
					<button class="push" :disabled="!canPull" :title="pullTitle" :aria-busy="isPulling" @click="pull">
						<LoaderCircle v-if="isPulling" class="spin" :size="14" />
						<ArrowDown v-else :size="14" />
						{{ isPulling ? '拉取中' : '拉取 ' + (pullError || pullInfo?.Reason ? '–' : pullInfo?.Behind ?? '…') }}
					</button>
					<button class="push" :disabled="!canPush" :title="pushTitle" :aria-busy="isPushing" @click="push">
						<LoaderCircle v-if="isPushing" class="spin" :size="14" />
						<ArrowUp v-else :size="14" />
						{{ isPushing ? '推送中' : '推送 ' + (pushError || pushInfo?.Reason ? '–' : pushInfo?.Ahead ?? '…') }}
					</button>
					<button class="icon" title="刷新仓库" @click="refreshAll"><RefreshCw :size="14" /></button>
				</div>
				<div v-if="branch" class="branch" :title="branch"><GitBranch :size="14" /><span>{{ branch }}</span></div>
				<div v-if="panelState().history" class="scroll" ref="logList">
					<button v-for="c in commits" :key="c.Hash" class="commit" :class="{ active: selected?.Hash === c.Hash }"
						:title="c.Subject + '\n' + c.Hash + '\n' + c.Author + ' · ' + c.Date" @click="selectCommit(c)">
						<GitCommitHorizontal :size="16" /><span>{{ c.Subject || '（无提交信息）' }}</span>
						<small><code>{{ c.Hash.slice(0, 7) }}</code><span>{{ c.Author }}</span>{{ date(c.Date) }}</small>
					</button>
					<button class="more" v-if="more" :disabled="busy.log" @click="refresh(true)"><ChevronDown :size="14" />更早的提交</button>
				</div>
			</section>
			<section v-if="isRepo" class="sidebar-panel changes-panel" :class="{ collapsed: !panelState().files }">
				<div class="panel-title">
					<button class="panel-toggle" :aria-expanded="panelState().files" @click="togglePanel('files')">
						<ChevronRight :size="14" :class="{ rotated: panelState().files }" /><ListTree :size="15" />变更文件
					</button>
					<span class="spacer"></span>
					<button class="source-tab" :class="{ on: listMode === 'worktree' }" @click="selectWorktree()">未提交 {{ worktreeFiles.length }}</button>
					<button class="source-tab" :class="{ on: listMode === 'commit' }" @click="showCommitChanges()">提交</button>
				</div>
				<div v-if="panelState().files" class="scroll" ref="fileList">
					<template v-if="listMode === 'worktree'">
						<button class="file" v-for="f in worktreeFiles" :key="f.Path" :class="{ active: viewMode === 'worktree' && file?.Path === f.Path }"
							@contextmenu.prevent="showFileMenu($event, f.Path)"
							:title="(f.OldPath ? f.OldPath + ' → ' : '') + f.Path" @click="selectWorktree(f)">
							<b :class="f.Status" :title="statusLabel[f.Status] || (f.Status === '?' ? '未跟踪' : f.Status)">{{ f.Status }}</b>
							<span>{{ basename(f.Path) }}</span><small>{{ folder(f.Path) }}</small>
						</button>
					</template>
					<template v-else>
						<button class="file" v-for="f in files" :key="f.Path" :class="{ active: viewMode === 'commit' && file?.Path === f.Path }"
							@contextmenu.prevent="showFileMenu($event, f.Path)"
							:title="(f.OldPath ? f.OldPath + ' → ' : '') + f.Path" @click="selectFile(f)">
							<b :class="f.Status" :title="statusLabel[f.Status]">{{ f.Status }}</b>
							<span>{{ basename(f.Path) }}</span><small>{{ folder(f.Path) }}</small>
						</button>
					</template>
					<div v-if="!busy.files && !busy.log && !(listMode === 'worktree' ? worktreeFiles.length : files.length)" class="empty-list">没有文件变更</div>
				</div>
			</section>
			<div v-if="fileMenu" ref="filePopup" class="file-menu" role="menu" :aria-label="fileMenu.path"
				:style="{ left: fileMenu.left + 'px', top: fileMenu.top + 'px' }"
				@contextmenu.prevent @keydown.esc="dismissFileMenu" @keydown.tab="dismissFileMenu">
				<button role="menuitem" :title="fileMenu.path" @click="openLocalFile(fileMenu.path)">
					<ExternalLink :size="15" />用默认应用打开本地文件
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
					>{{ file?.Path || (isRepo ? '代码差异' : '文件预览') }}</span
				>
				<div class="spacer"></div>
				<template v-if="showDiff">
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
				</template>
				<div v-if="hasChange" class="modes" role="group" aria-label="查看模式">
					<button
						:class="{ on: displayMode === 'split' }"
						:aria-pressed="displayMode === 'split'"
						@click="changeMode('split')"
					>
						<Columns2 :size="14" />双栏
					</button>
					<button
						:class="{ on: displayMode === 'inline' }"
						:aria-pressed="displayMode === 'inline'"
						@click="changeMode('inline')"
					>
						<Rows2 :size="14" />行内
					</button>
					<button
						:class="{ on: displayMode === 'full' }"
						:aria-pressed="displayMode === 'full'"
						title="查看磁盘上的最新文件"
						@click="changeMode('full')"
					>
						<FileText :size="14" />全文
					</button>
				</div>
			</div>
			<div v-if="file && showDiff" class="versions">
				<span>{{ file.OldPath || '修改前' }}{{ file.OldMode ? ' · ' + file.OldMode : '' }}</span>
				<span>
					{{ file.OldPath ? file.Path : '修改后' }}{{ file.Mode ? ' · ' + file.Mode : '' }} ·
					{{ viewMode === 'commit' ? selected?.Hash.slice(0, 7) : '工作区' }}
				</span>
			</div>
			<div
				v-if="notice"
				class="notice"
			>
				<BookOpen :size="26" />{{ notice }}
			</div>
			<ImageView
				v-if="content && file && (content.ImageData || content.OriginalImage || content.ModifiedImage)"
				:original="content.OriginalImage"
				:modified="content.ModifiedImage || content.ImageData"
				:has-change="showDiff"
			/>
			<FileView
				v-else-if="content && file && !showDiff"
				:path="file.Path"
				:value="content.Modified"
				:font-family="fontFamily"
				:font-size="settings.fontSize"
				:word-wrap="settings.wordWrap"
			/>
			<DiffView
				v-else-if="content && file"
				ref="diff"
				:path="file.Path"
				:original="content.Original"
				:modified="content.Modified"
				:split="displayMode === 'split'"
				:fold="fold"
				:font-family="fontFamily"
				:font-size="settings.fontSize"
				:word-wrap="settings.wordWrap"
			/>
		</section>
	</main>
	<footer>
		<component :is="isRepo ? FolderGit2 : FolderOpen" :size="14" /><span>{{ dir || '本地目录' }}</span>
		<div class="spacer"></div>
		<span v-if="file && !showDiff">{{ isRepo ? '工作区 · 磁盘文件' : '磁盘文件' }}</span>
		<template v-else-if="selected && viewMode === 'commit'"
			><GitCommitHorizontal :size="15" /><code>{{ selected.Hash.slice(0, 7) }}</code
			><span>{{ selected.Subject }}</span></template
		>
		<template v-else>GitDiff{{ version ? ' · ' + version : '' }}</template>
	</footer>
</template>
