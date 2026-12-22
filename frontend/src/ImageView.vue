<script setup lang="ts">
defineProps<{ original: string; modified: string; hasChange: boolean }>()
</script>

<template>
	<div class="image-view" :class="{ 'image-view-diff': hasChange }">
		<figure v-if="hasChange">
			<figcaption>修改前</figcaption>
			<img v-if="original" :src="original" alt="修改前的图片预览" />
			<p v-else class="image-empty">没有原始图片</p>
		</figure>
		<figure>
			<figcaption>{{ hasChange ? '修改后' : '图片预览' }}</figcaption>
			<img v-if="modified" :src="modified" alt="图片预览" />
			<p v-else class="image-empty">没有图片内容</p>
		</figure>
	</div>
</template>
