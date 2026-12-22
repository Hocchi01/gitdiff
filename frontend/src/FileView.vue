<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { editor, languages } from 'monaco-editor/editor/editor.api.js'
import EditorWorker from 'monaco-editor/editor/editor.worker.js?worker'
import 'monaco-editor/editor/contrib/tokenization/browser/tokenization.js'
import 'monaco-editor/editor/browser/coreCommands.js'
import 'monaco-editor/features/codicon/register.js'
import 'monaco-editor/languages/definitions/go/register.js'
import 'monaco-editor/languages/definitions/typescript/register.js'
import 'monaco-editor/languages/definitions/javascript/register.js'
import 'monaco-editor/languages/definitions/html/register.js'
import 'monaco-editor/languages/definitions/css/register.js'
import 'monaco-editor/languages/definitions/php/register.js'
import 'monaco-editor/languages/definitions/python/register.js'
import 'monaco-editor/languages/definitions/java/register.js'
import 'monaco-editor/languages/definitions/rust/register.js'
import 'monaco-editor/languages/definitions/sql/register.js'
import 'monaco-editor/languages/definitions/shell/register.js'
import 'monaco-editor/languages/definitions/yaml/register.js'
import 'monaco-editor/languages/definitions/markdown/register.js'

const props = defineProps<{ path: string; value: string; fontFamily: string; fontSize: number; wordWrap: boolean }>()
const host = ref<HTMLDivElement>()
let view: editor.IStandaloneCodeEditor
let model: editor.ITextModel | undefined

function render() {
	model?.dispose()
	const ext = props.path.match(/\.[^.\/]+$/)?.[0].toLowerCase() ?? ''
	const alias: Record<string, string> = { '.vue': 'html', '.json': 'javascript', '.tsx': 'typescript' }
	const lang = alias[ext] ?? languages.getLanguages().find((item) => item.extensions?.includes(ext))?.id ?? 'plaintext'
	model = editor.createModel(props.value, lang)
	view.setModel(model)
}

onMounted(() => {
	self.MonacoEnvironment = { getWorker: () => new EditorWorker() }
	editor.defineTheme('gitdiff', {
		base: 'vs-dark', inherit: true, rules: [], colors: {
			'editor.background': '#14171d', 'editorGutter.background': '#14171d',
			'editorLineNumber.foreground': '#687586', 'editor.foreground': '#d9e0ea',
		},
	})
	view = editor.create(host.value!, {
		theme: 'gitdiff', readOnly: true, automaticLayout: true, minimap: { enabled: false },
		scrollBeyondLastLine: false, fontFamily: props.fontFamily, fontSize: props.fontSize,
		wordWrap: props.wordWrap ? 'on' : 'off', wrappingStrategy: 'advanced', lineHeight: 22,
		lineNumbersMinChars: 3, padding: { top: 12 }, links: false, stickyScroll: { enabled: false },
	})
	render()
})
watch(() => [props.path, props.value], ([path], [previous]) => {
	const state = path === previous ? view.saveViewState() : null
	render()
	if (state) view.restoreViewState(state)
})
watch(() => [props.fontFamily, props.fontSize, props.wordWrap], () => view.updateOptions({
	fontFamily: props.fontFamily, fontSize: props.fontSize, wordWrap: props.wordWrap ? 'on' : 'off',
}))
onBeforeUnmount(() => { model?.dispose(); view.dispose() })
</script>

<template><div class="editor" ref="host"></div></template>
