<template>
  <q-page padding>
    <div class="feed-page q-mx-auto">
      <q-card flat bordered class="q-mb-md">
        <q-card-section>
          <post-form @created="(post) => list.add(post)" />
        </q-card-section>
      </q-card>
      <post-list ref="list" url="/api/feed" />
    </div>
  </q-page>
</template>

<script setup>
import { ref } from 'vue'
import PostForm from '@/components/PostForm.vue'
import PostList from '@/components/PostList.vue'

const list = ref(null)
</script>

<style scoped>
.feed-page {
  max-width: 680px;
}
</style>
