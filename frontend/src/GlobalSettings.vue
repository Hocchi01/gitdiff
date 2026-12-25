<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { Settings, X, Globe, Type, Download, RefreshCw, ArrowUp, ArrowDown, Plus, Trash2, Tag } from '@lucide/vue'
import { nextTagColor, tagColors, type ProjectTag } from './projectTags'
import { Service as Updater, type Info } from '../bindings/github.com/Hocchi01/gitdiff/internal/appupdate'

type Preferences = {
	tags: ProjectTag[]
	fontFamilies: string[]
	fontSize: number
	wordWrap: boolean
	useSystemProxy: boolean
	proxyAddress: string
}
const settings = defineModel<Preferences>({ required: true })
const props = defineProps<{ fonts: Array<{ label: string; value: string }> }>()
const drawerOpen = ref(false)
const draft = ref({ ...settings.value })
const tagName = ref('')
const editingTag = ref<ProjectTag>()
const tagInput = ref<HTMLInputElement>()
const duplicateTag = computed(() => draft.value.tags.some(tag => tag.name === tagName.value.trim()))
const invalid = ref(false)
const update = ref<Info>()
const updateBusy = ref(false)
const updateError = ref('')
const updateReady = ref(false)
const updateActionLabel = computed(() => {
	if (updateReady.value) return '重启安装'
	if (update.value?.Available) return '下载更新'
	return '检查更新'
})

function openDrawer() {
	draft.value = { ...settings.value, fontFamilies: [...settings.value.fontFamilies], tags: settings.value.tags.map(tag => ({ ...tag })) }
	editingTag.value = undefined
	tagName.value = ''
	invalid.value = false
	update.value = undefined
	updateError.value = ''
	updateReady.value = false
	drawerOpen.value = true
}

async function openTags() {
	openDrawer()
	await nextTick()
	tagInput.value?.focus()
}
defineExpose({ openTags })

function addTag() {
	const name = tagName.value.trim()
	if (!name || duplicateTag.value) return
	draft.value.tags.push({ name, paths: [], color: nextTagColor(draft.value.tags) })
	editingTag.value = undefined
	tagName.value = ''
	tagInput.value?.focus()
}

function tagKeydown(event: KeyboardEvent) {
	if (event.isComposing) return
	event.preventDefault()
	addTag()
}

function addFont() {
	const next = props.fonts.find(font => !draft.value.fontFamilies.includes(font.value))
	if (next) draft.value.fontFamilies.push(next.value)
}

function removeFont(index: number) {
	draft.value.fontFamilies.splice(index, 1)
}

function moveFont(index: number, offset: number) {
	const target = index + offset
	if (target < 0 || target >= draft.value.fontFamilies.length) return
	const [font] = draft.value.fontFamilies.splice(index, 1)
	draft.value.fontFamilies.splice(target, 0, font)
}

function closeDrawer() {
	drawerOpen.value = false
}

function keydown(event: KeyboardEvent) {
	if (event.key === 'Escape') closeDrawer()
}

function validProxy(address: string) {
	const match = /^(https?|socks5h?):\/\/(\[[\da-f:]+\]|[^\s@/?#:\\]+):(\d{1,5})$/i.exec(address)
	if (!match || Number(match[3]) < 1 || Number(match[3]) > 65535) return false
	try { return !!new URL(address).hostname } catch { return false }
}

function save() {
	if (duplicateTag.value) {
		tagInput.value?.focus()
		return
	}
	if (tagName.value.trim()) addTag()
	const value = draft.value
	const proxyAddress = value.useSystemProxy ? settings.value.proxyAddress : value.proxyAddress.trim()
	if (!value.useSystemProxy && !validProxy(proxyAddress)) {
		invalid.value = true
		return
	}
	settings.value = { ...value, fontFamilies: [...value.fontFamilies], tags: [...value.tags], proxyAddress }
	closeDrawer()
}

async function updateAction() {
	if (updateBusy.value) return
	updateBusy.value = true
	updateError.value = ''
	try {
		if (updateReady.value) {
			await Updater.Restart()
			return
		}
		if (update.value?.Available) {
			await Updater.DownloadAndInstall()
			updateReady.value = true
			return
		}
		update.value = await Updater.Check(draft.value.useSystemProxy ? '' : draft.value.proxyAddress.trim())
	} catch (e) {
		updateError.value = readableError(e)
	} finally {
		updateBusy.value = false
	}
}

function readableError(error: unknown) {
	if (error instanceof Error) return error.message
	return String(error)
}

watch(drawerOpen, (visible) => {
	if (visible) window.addEventListener('keydown', keydown)
	else window.removeEventListener('keydown', keydown)
})
onUnmounted(() => window.removeEventListener('keydown', keydown))
</script>

<template>
	<button class="icon" title="全局设置" aria-label="全局设置" aria-haspopup="dialog" :aria-expanded="drawerOpen" @click="openDrawer">
		<Settings :size="18" />
	</button>
	<div v-if="drawerOpen" class="settings-layer" data-settings-drawer @click.self="closeDrawer">
		<aside class="settings-drawer" role="dialog" aria-modal="true" aria-labelledby="settings-title">
			<form @submit.prevent="save">
			<div class="drawer-title">
				<h2 id="settings-title">全局设置</h2>
				<button class="icon" type="button" title="关闭" @click="closeDrawer"><X :size="17" /></button>
			</div>
			<div class="drawer-content">
			<div class="group">
				<h3><Tag :size="15" />标签设置</h3>
				<div class="tag-add">
					<input ref="tagInput" v-model="tagName" type="text" placeholder="标签名称" aria-label="标签名称"
						autocomplete="off" :aria-invalid="duplicateTag" @keydown.enter="tagKeydown" />
					<button type="button" class="font-add" :disabled="!tagName.trim() || duplicateTag" @click="addTag">
						<Plus :size="14" />添加标签
					</button>
				</div>
				<div v-if="duplicateTag" class="error" aria-live="polite">标签名称已存在</div>
				<div v-if="draft.tags.length" class="tag-list">
					<div v-for="(tag, index) in draft.tags" :key="tag.name" class="tag-item"
						:style="{ color: tag.color, backgroundColor: tag.color + '18' }">
						<button type="button" class="tag-color" :title="'更改颜色 ' + tag.name" :aria-expanded="editingTag === tag"
							@click="editingTag = editingTag === tag ? undefined : tag">
							<i></i><span>{{ tag.name }}</span>
						</button>
						<button type="button" class="icon" :title="'删除标签 ' + tag.name" @click="editingTag = undefined; draft.tags.splice(index, 1)">
							<X :size="13" />
						</button>
					</div>
				</div>
				<div v-if="editingTag" class="palette" role="group" :aria-label="editingTag.name + ' 的颜色'">
					<button v-for="color in tagColors" :key="color" type="button" :title="color" :style="{ backgroundColor: color }"
						:aria-pressed="editingTag.color === color" @click="editingTag.color = color" />
				</div>
			</div>
			<div class="group">
				<h3><Type :size="15" />代码显示</h3>
				<div class="font-settings">
					<div class="font-heading"><span>代码字体优先级</span><button class="font-add" type="button" :disabled="draft.fontFamilies.length >= 12 || draft.fontFamilies.length >= fonts.length" @click="addFont"><Plus :size="14" />添加字体</button></div>
					<div v-for="(family, index) in draft.fontFamilies" :key="index" class="font-row">
						<span class="font-index">{{ index + 1 }}</span>
						<select v-model="draft.fontFamilies[index]" :aria-label="`第 ${index + 1} 优先字体`">
							<option v-for="font in fonts" :key="font.value" :value="font.value">{{ font.label }}</option>
						</select>
						<button class="font-order" type="button" :disabled="index === 0" :aria-label="`第 ${index + 1} 项上移`" @click="moveFont(index, -1)"><ArrowUp :size="14" /></button>
						<button class="font-order" type="button" :disabled="index === draft.fontFamilies.length - 1" :aria-label="`第 ${index + 1} 项下移`" @click="moveFont(index, 1)"><ArrowDown :size="14" /></button>
						<button class="font-order" type="button" :disabled="draft.fontFamilies.length === 1" :aria-label="`移除第 ${index + 1} 项`" @click="removeFont(index)"><Trash2 :size="14" /></button>
					</div>
					<div class="font-preview" :style="{ fontFamily: [...draft.fontFamilies, 'monospace'].join(', ') }">Aa 0123 · 中文字体预览</div>
					<div class="font-help">字符按顺序使用可显示它的字体</div>
				</div>
				<label>字号
					<select v-model.number="draft.fontSize">
						<option v-for="size in [11, 12, 13, 14, 15, 16, 18, 20]" :key="size" :value="size">{{ size }} px</option>
					</select>
				</label>
				<label>自动换行<input type="checkbox" v-model="draft.wordWrap" /></label>
			</div>
			<div class="group">
				<h3><Globe :size="15" />网络</h3>
				<label>HTTP(S) 推送
					<select v-model="draft.useSystemProxy" @change="invalid = false">
						<option :value="true">跟随系统代理</option>
						<option :value="false">指定代理</option>
					</select>
				</label>
				<label v-if="!draft.useSystemProxy">代理地址
					<input v-model="draft.proxyAddress" type="text" placeholder="http://127.0.0.1:7890"
						autocomplete="off" spellcheck="false" :aria-invalid="invalid" @input="invalid = false" />
				</label>
				<div v-if="invalid" class="error" aria-live="polite">请输入有效的 HTTP、HTTPS、SOCKS5 或 SOCKS5H 地址和端口，不含账号密码。</div>
			</div>
			<div class="group update-group">
				<h3><RefreshCw :size="15" />软件更新</h3>
				<div class="update-version">当前版本 {{ update?.CurrentVersion || '读取中' }}</div>
				<div v-if="update?.Available" class="update-available">
					发现新版本 {{ update.Version }}{{ update.Name ? ` · ${update.Name}` : '' }}
				</div>
				<div v-else-if="update" class="update-version">已是最新版本</div>
				<div v-if="updateReady" class="update-available">更新已下载，重启后完成安装</div>
				<div v-if="updateError" class="error" aria-live="polite">{{ updateError }}</div>
				<button class="update-button" type="button" :disabled="updateBusy" @click="updateAction">
					<Download v-if="update?.Available && !updateReady" :size="14" />
					<RefreshCw v-else :size="14" :class="{ spinning: updateBusy }" />
					{{ updateBusy ? '处理中…' : updateActionLabel }}
				</button>
			</div>
			</div>
			<div class="actions">
				<button type="button" @click="closeDrawer">取消</button>
				<button type="submit">保存</button>
			</div>
			</form>
		</aside>
	</div>
</template>

<style scoped>
.settings-layer {
	position: fixed;
	inset: 0;
	z-index: 50;
	display: flex;
	justify-content: flex-end;
	background: #06080d99;
}
.settings-drawer {
	width: min(430px, 100vw);
	height: 100%;
	box-sizing: border-box;
	background: var(--panel);
	color: inherit;
	border-left: 1px solid #394352;
	box-shadow: -12px 0 36px #0008;
	animation: drawer-in 160ms ease-out;
}
.settings-drawer form {
	display: flex;
	flex-direction: column;
	height: 100%;
}
.drawer-title, h3, .actions, label {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 8px;
}
.drawer-title {
	padding: 16px 14px 16px 20px;
	border-bottom: 1px solid var(--line);
	flex: none;
}
h2, h3 { margin: 0; font-size: 15px; font-weight: 600; }
h3 { justify-content: flex-start; font-size: 13px; color: var(--accent); }
.drawer-content { flex: 1; min-height: 0; overflow: auto; }
.group, .actions { padding: 16px 20px; border-top: 1px solid var(--line); }
.group { display: grid; gap: 12px; }
.tag-add, .tag-list, .tag-item { display: flex; align-items: center; gap: 6px; min-width: 0; }
.tag-add input { flex: 1; }
.tag-list { flex-wrap: wrap; }
.tag-item { padding: 0 4px 0 0; border-radius: 4px; max-width: 100%; box-sizing: border-box; }
.tag-color { min-width: 0; padding: 5px 0 5px 8px; gap: 6px; }
.tag-color i { width: 9px; height: 9px; flex: none; border-radius: 50%; background: currentColor; }
.tag-color[aria-expanded=true] span { text-decoration: underline; text-underline-offset: 3px; }
.palette { display: flex; flex-wrap: wrap; gap: 10px; padding: 3px; }
.palette button { width: 21px; height: 21px; border-radius: 50%; }
.palette button:hover, .palette button:focus-visible, .palette button[aria-pressed=true] { outline: 2px solid white; outline-offset: 2px; }
.tag-item span { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.tag-item .icon { width: 19px; height: 19px; }
.font-settings { display: grid; gap: 8px; }
.font-heading, .font-row { display: flex; align-items: center; gap: 6px; }
.font-heading { justify-content: space-between; font-size: 13px; }
.font-index { width: 14px; color: var(--muted); text-align: center; font-size: 11px; }
.font-row select { flex: 1; width: 1px; }
.font-order, .font-add { display: inline-flex; align-items: center; justify-content: center; gap: 4px; height: 29px; padding: 0 7px; border: 1px solid #394352; border-radius: 4px; background: #202630; color: inherit; }
.font-order:disabled, .font-add:disabled { opacity: .4; }
.font-add { color: var(--accent); }
.font-preview { padding: 10px; border: 1px solid var(--line); border-radius: 4px; background: #14171d; font-size: 16px; }
.font-help { color: var(--muted); font-size: 11px; }
select, input[type=text] {
	box-sizing: border-box;
	width: 66%;
	min-width: 0;
	height: 31px;
	padding: 0 8px;
	font: inherit;
	color: inherit;
	border-radius: 4px;
	border: 1px solid #394352;
	background: #101319;
}
input[type=checkbox] { accent-color: var(--accent); width: 16px; height: 16px; margin: 0; }
input[aria-invalid=true] { border-color: #fa6470; }
.error { color: #ffc4cb; font-size: 12px; }
.update-group { gap: 9px; }
.update-version { color: var(--muted); font-size: 12px; }
.update-available { color: var(--accent); font-size: 12px; }
.update-button {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	gap: 6px;
	width: 100%;
	padding: 8px;
	border-radius: 5px;
	background: #203938;
	color: var(--accent);
}
.update-button:hover { filter: brightness(1.15); }
.spinning { animation: spin 1s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
.actions { justify-content: flex-end; flex: none; background: #151a22; }
.actions button { padding: 7px 17px; border-radius: 5px; background: #29303a; }
.actions button[type=submit] { color: #102624; background: var(--accent); font-weight: 600; }
.actions button:hover { filter: brightness(1.12); }
@keyframes drawer-in { from { transform: translateX(24px); opacity: .7; } to { transform: translateX(0); opacity: 1; } }
</style>
