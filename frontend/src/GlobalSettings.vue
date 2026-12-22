<script setup lang="ts">
import { computed, ref } from 'vue'
import { Settings, X, Globe, Type, Download, RefreshCw } from '@lucide/vue'
import { Service as Updater, type Info } from '../bindings/github.com/Hocchi01/gitdiff/internal/appupdate'

type Preferences = {
	fontFamily: string
	fontSize: number
	wordWrap: boolean
	useSystemProxy: boolean
	proxyAddress: string
}
const settings = defineModel<Preferences>({ required: true })
defineProps<{ fonts: Array<{ label: string; value: string }> }>()
const dialog = ref<HTMLDialogElement>()
const draft = ref({ ...settings.value })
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

function open() {
	draft.value = { ...settings.value }
	invalid.value = false
	dialog.value?.showModal()
}

function validProxy(address: string) {
	const match = /^(https?|socks5h?):\/\/(\[[\da-f:]+\]|[^\s@/?#:\\]+):(\d{1,5})$/i.exec(address)
	if (!match || Number(match[3]) < 1 || Number(match[3]) > 65535) return false
	try { return !!new URL(address).hostname } catch { return false }
}

function save() {
	const value = draft.value
	const proxyAddress = value.useSystemProxy ? settings.value.proxyAddress : value.proxyAddress.trim()
	if (!value.useSystemProxy && !validProxy(proxyAddress)) {
		invalid.value = true
		return
	}
	settings.value = { ...value, proxyAddress }
	dialog.value?.close()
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
</script>

<template>
	<button class="icon" title="全局设置" aria-label="全局设置" aria-haspopup="dialog" @click="open">
		<Settings :size="18" />
	</button>
	<dialog ref="dialog" aria-labelledby="settings-title">
		<form @submit.prevent="save">
			<div class="title">
				<h2 id="settings-title">全局设置</h2>
				<button class="icon" type="button" title="关闭" @click="dialog?.close()"><X :size="17" /></button>
			</div>
			<div class="group">
				<h3><Type :size="15" />代码显示</h3>
				<label>代码字体
					<select v-model="draft.fontFamily">
						<option v-for="font in fonts" :key="font.value" :value="font.value">{{ font.label }}</option>
					</select>
				</label>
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
			<div class="actions">
				<button type="button" @click="dialog?.close()">取消</button>
				<button type="submit">保存</button>
			</div>
		</form>
	</dialog>
</template>

<style scoped>
dialog {
	width: min(400px, 90vw);
	padding: 0;
	border-radius: 8px;
	border: 1px solid #394352;
	background: var(--panel);
	color: inherit;
	box-shadow: 0 18px 50px #0008;
}
dialog::backdrop { background: #06080d99; }
.title, h3, .actions, label {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 8px;
}
.title { padding: 12px 14px 12px 20px; }
h2, h3 { margin: 0; font-size: 15px; font-weight: 600; }
h3 { justify-content: flex-start; font-size: 13px; color: var(--accent); }
.group, .actions { padding: 16px 20px; border-top: 1px solid var(--line); }
.group { display: grid; gap: 12px; }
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
.actions { justify-content: flex-end; }
.actions button { padding: 7px 17px; border-radius: 5px; background: #29303a; }
.actions button[type=submit] { color: #102624; background: var(--accent); font-weight: 600; }
.actions button:hover { filter: brightness(1.12); }
</style>
