<template>
  <NuxtLink :to="detailLink" class="block bg-gray-900 rounded-xl overflow-hidden border border-gray-800 hover:border-purple-600/50 transition-all duration-300 hover:shadow-lg hover:shadow-purple-600/5 group">
    <div class="relative aspect-video bg-gray-800 overflow-hidden">
      <img
        v-if="imageUrl"
        :src="imageUrl"
        :alt="item.name || 'Preview'"
        class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
      />
      <div v-else class="flex items-center justify-center h-full text-gray-600 text-4xl">
        🎨
      </div>
      <span class="absolute top-2 right-2 px-2 py-0.5 text-xs rounded-full bg-black/60 text-gray-300">
        {{ item.type || 'Unknown' }}
      </span>
    </div>

    <div class="p-4">
      <h3 class="font-semibold text-white truncate mb-1" :title="item.name">
        {{ item.name || 'Untitled' }}
      </h3>
      <p class="text-sm text-gray-400 line-clamp-2" v-html="item.description || 'No description'"></p>
    </div>
  </NuxtLink>
</template>

<script setup lang="ts">
const props = defineProps<{
  item: any
  detailLink?: string
}>()

const imageUrl = computed(() => {
  const images = props.item.images || props.item.modelVersions?.[0]?.images
  if (images && images.length > 0) return images[0].url || images[0]
  return null
})
</script>
