export type ProjectTag = { name: string; color: string; paths: string[] }

export const tagColors = [
	'#69e0c9', '#ffb86b', '#91baff', '#f994bd', '#c4a1ff', '#a5dd78',
	'#ff9187', '#78d6ff', '#f3d26b', '#e799f2', '#72df98', '#a4a8ff',
]

export function nextTagColor(tags: ProjectTag[]) {
	const used = new Set(tags.map(tag => tag.color))
	return tagColors.find(color => !used.has(color)) ?? tagColors[tags.length % tagColors.length]
}

export function readTags(value: unknown): ProjectTag[] {
	if (!Array.isArray(value)) return []
	const tags: ProjectTag[] = []
	const assigned = new Set<string>()
	for (const item of value) {
		const name = typeof item?.name === 'string' ? item.name.trim() : ''
		if (!name || tags.some(tag => tag.name === name)) continue
		const paths: string[] = []
		for (const path of Array.isArray(item.paths) ? item.paths : []) {
			if (typeof path !== 'string' || !path || assigned.has(path)) continue
			assigned.add(path)
			paths.push(path)
		}
		const color = tagColors.includes(item.color) ? item.color : nextTagColor(tags)
		tags.push({ name, color, paths })
	}
	return tags
}

export function assignTag(tags: ProjectTag[], repo: string, name: string) {
	return tags.map(tag => {
		const paths = tag.paths.filter(path => path !== repo)
		if (tag.name === name) paths.push(repo)
		return { ...tag, paths }
	})
}

export function groupProjects(repos: string[], tags: ProjectTag[]) {
	const groups = new Map<string, ProjectTag>()
	const byPath = new Map<string, ProjectTag>()
	for (const tag of tags) {
		const group: ProjectTag = { ...tag, paths: [] }
		groups.set('tag:' + tag.name, group)
		for (const path of tag.paths) byPath.set(path, group)
	}
	for (const repo of repos) {
		const group = byPath.get(repo)
		if (group) group.paths.push(repo)
		else groups.set('path:' + repo, { name: '', color: '', paths: [repo] })
	}
	for (const [key, group] of groups) {
		if (!group.paths.length) groups.delete(key)
	}
	return groups
}
