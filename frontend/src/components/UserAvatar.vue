<template>
  <q-avatar :size="size" color="primary" text-color="white">
    <img v-if="user?.avatar && !failed" :src="imageURL" :alt="alt" @error="failed = true">
    <span v-else>{{ initials }}</span>
  </q-avatar>
</template>

<script setup>
// One avatar for every page: the uploaded image, or the initials when there is none.
import { computed, ref, watch } from 'vue'

const props = defineProps({
  user: { type: Object, default: null },
  size: { type: String, default: undefined },
  alt: { type: String, default: '' },
})

// A missing file shows the initials instead of a broken image.
const failed = ref(false)
watch(() => props.user?.avatar, () => { failed.value = false })

const imageURL = computed(() => `/api/images/${encodeURIComponent(props.user.avatar)}`)
const initials = computed(() =>
  `${props.user?.first_name?.[0] || ''}${props.user?.last_name?.[0] || ''}`.toUpperCase() || '?')
</script>
