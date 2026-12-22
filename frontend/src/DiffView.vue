<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { editor, languages } from 'monaco-editor/editor/editor.api.js'
import EditorWorker from 'monaco-editor/editor/editor.worker.js?worker'
import 'monaco-editor/editor/browser/widget/diffEditor/diffEditor.contribution.js'
import 'monaco-editor/editor/contrib/find/browser/findController.js'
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

const props = defineProps<{
	path: string
	original: string
	modified: string
	split: boolean
	fold: boolean
	fontFamily: string
	fontSize: number
	wordWrap: boolean
}>()
const host = ref<HTMLDivElement>()
let view: editor.IStandaloneDiffEditor
let models: editor.IDiffEditorModel | null

function release() {
	view.setModel(null)
	models?.original.dispose()
	models?.modified.dispose()
	models = null
}

function render() {
	release()
	const ext = props.path.match(/\.[^.\/]+$/)?.[0].toLowerCase() ?? ''
	const alias: Record<string, string> = { '.vue': 'html', '.json': 'javascript', '.tsx': 'typescript' }
	const lang =
		alias[ext] ??
		languages.getLanguages().find((l) => l.extensions?.includes(ext))?.id ??
		'plaintext'
	models = {
		original: editor.createModel(props.original, lang),
		modified: editor.createModel(props.modified, lang),
	}
	view.setModel(models)
}

onMounted(() => {
	self.MonacoEnvironment = { getWorker: () => new EditorWorker() }
	editor.defineTheme('gitdiff', {
		base: 'vs-dark',
		inherit: true,
		rules: [],
		colors: {
			'editor.background': '#14171d',
			'editorGutter.background': '#14171d',
			'editorLineNumber.foreground': '#687586',
			'editor.foreground': '#d9e0ea',
			'diffEditor.insertedLineBackground': '#39ce941c',
			'diffEditor.removedLineBackground': '#fa64701f',
			'diffEditor.insertedTextBackground': '#39ce9433',
			'diffEditor.removedTextBackground': '#fa647038',
		},
	})
	view = editor.createDiffEditor(host.value!, {
		theme: 'gitdiff',
		readOnly: true,
		originalEditable: false,
		automaticLayout: true,
		renderSideBySide: props.split,
		useInlineViewWhenSpaceIsLimited: false,
		hideUnchangedRegions: { enabled: props.fold, contextLineCount: 4 },
		ignoreTrimWhitespace: false,
		minimap: { enabled: false },
		scrollBeyondLastLine: false,
		fontFamily: props.fontFamily,
		fontSize: props.fontSize,
		wordWrap: props.wordWrap ? 'on' : 'off',
		wrappingStrategy: 'advanced',
		lineHeight: 22,
		lineNumbersMinChars: 3,
		padding: { top: 12 },
		links: false,
		stickyScroll: { enabled: false },
	})
	render()
})
watch(() => [props.path, props.original, props.modified], ([path], [previous]) => {
	const state = path === previous ? view.saveViewState() : null
	render()
	if (state) view.restoreViewState(state)
})
watch(
	() => [props.split, props.fold],
	() =>
		view.updateOptions({
			renderSideBySide: props.split,
			hideUnchangedRegions: { enabled: props.fold, contextLineCount: 4 },
		})
)
watch(
	() => [props.fontFamily, props.fontSize, props.wordWrap],
	() =>
		view.updateOptions({
			fontFamily: props.fontFamily,
			fontSize: props.fontSize,
			wordWrap: props.wordWrap ? 'on' : 'off',
		})
)
onBeforeUnmount(() => {
	release()
	view.dispose()
})
defineExpose({ jump: (direction: 'next' | 'previous') => view.goToDiff(direction) })
</script>

<template>
	<div
		class="editor"
		ref="host"
	></div>
</template>
