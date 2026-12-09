<template>
  <q-infinite-scroll :key="url" :offset="250" @load="load">
    <post-card
      v-for="post in posts"
      :key="post.id"
      :post="post"
      class="q-mb-md"
      @deleted="remove"
    />
    <div v-if="finished && posts.length === 0" class="text-grey-6 q-pa-md">Nothing here yet.</div>
    <template #loading>
      <div class="row justify-center q-my-md">
        <q-spinner-dots color="primary" size="40px" />
      </div>
    </template>
  </q-infinite-scroll>
</template>

<script setup>
import { ref, watch } from 'vue'
import { api } from '@/api.js'
import PostCard from '@/components/PostCard.vue'

// The url gives the posts newest first, 20 per page, and accepts `before`.
const props = defineProps({
  url: { type: String, required: true },
})

const posts = ref([])
const finished = ref(false)

// A new url starts an empty list; the :key above restarts the scroll.
watch(() => props.url, () => {
  posts.value = []
  finished.value = false
})

async function load (index, done) {
  const url = props.url
  const last = posts.value[posts.value.length - 1]
  const res = await api.get(last ? `${url}?before=${last.id}` : url)
  // The url changed while this page was loading.
  if (url !== props.url) return
  if (!res.ok) {
    done(true)
    return
  }
  posts.value.push(...res.data)
  finished.value = res.data.length === 0
  done(finished.value)
}

function add (post) {
  posts.value.unshift(post)
}

function remove (id) {
  posts.value = posts.value.filter((post) => post.id !== id)
}

defineExpose({ add })
</script>
