<template>
  <q-card flat bordered>
    <q-item>
      <q-item-section avatar>
        <router-link :to="profileLink(item.author)" :aria-label="fullName(item.author)">
          <user-avatar :user="item.author" />
        </router-link>
      </q-item-section>
      <q-item-section>
        <q-item-label>
          <router-link class="post-author" :to="profileLink(item.author)">{{ fullName(item.author) }}</router-link>
        </q-item-label>
        <q-item-label caption>
          {{ formatTime(item.created_at) }}<span v-if="item.edited_at"> · edited</span><span v-if="!item.group_id"> · {{ privacyLabel }}</span>
        </q-item-label>
      </q-item-section>
      <q-item-section v-if="isMine(item)" side>
        <q-btn flat round dense icon="more_vert" aria-label="Post actions">
          <q-menu auto-close>
            <q-list dense class="post-menu">
              <q-item clickable @click="editOpen = true"><q-item-section>Edit</q-item-section></q-item>
              <q-item clickable @click="confirmDelete"><q-item-section class="text-negative">Delete</q-item-section></q-item>
            </q-list>
          </q-menu>
        </q-btn>
      </q-item-section>
    </q-item>

    <q-card-section v-if="item.body" class="post-text q-pt-none">{{ item.body }}</q-card-section>
    <q-card-section v-if="item.image" class="q-pt-none">
      <div v-if="failedImages[item.image]" class="post-image-missing">Image not available</div>
      <img v-else class="post-image" :src="imageURL(item.image)" alt="Post image" loading="lazy" @error="imageFailed(item.image)">
    </q-card-section>

    <q-card-actions>
      <q-btn
        flat
        no-caps
        icon="chat_bubble_outline"
        :label="commentsOpen ? 'Hide comments' : 'Comments'"
        :loading="commentsLoading"
        @click="toggleComments"
      />
    </q-card-actions>

    <template v-if="commentsOpen">
      <q-separator />
      <q-card-section>
        <div v-if="comments.length === 0" class="text-grey-6">No comments yet.</div>
        <q-list v-else>
          <q-item v-for="c in comments" :key="c.id" class="q-px-none">
            <q-item-section avatar top>
              <user-avatar :user="c.author" size="32px" />
            </q-item-section>
            <q-item-section>
              <q-item-label>
                <router-link class="post-author" :to="profileLink(c.author)">{{ fullName(c.author) }}</router-link>
                <span class="text-caption text-grey-6"> {{ formatTime(c.created_at) }}<span v-if="c.edited_at"> · edited</span></span>
              </q-item-label>
              <template v-if="editingId === c.id">
                <q-input
                  v-model="editBody"
                  type="textarea"
                  autogrow
                  dense
                  :error="Boolean(editFields.body)"
                  :error-message="editFields.body"
                />
                <div class="row justify-end q-gutter-sm">
                  <q-btn flat dense label="Cancel" :disable="editBusy" @click="editingId = null" />
                  <q-btn dense color="primary" label="Save" :loading="editBusy" @click="saveComment(c)" />
                </div>
              </template>
              <div v-else-if="c.body" class="post-text">{{ c.body }}</div>
              <template v-if="c.image">
                <div v-if="failedImages[c.image]" class="post-image-missing q-mt-xs">Image not available</div>
                <img v-else class="post-image comment-image q-mt-xs" :src="imageURL(c.image)" alt="Comment image" loading="lazy" @error="imageFailed(c.image)">
              </template>
            </q-item-section>
            <q-item-section v-if="isMine(c) && editingId !== c.id" side top>
              <q-btn flat round dense size="sm" icon="more_vert" aria-label="Comment actions">
                <q-menu auto-close>
                  <q-list dense class="post-menu">
                    <q-item clickable @click="startEdit(c)"><q-item-section>Edit</q-item-section></q-item>
                    <q-item clickable @click="confirmDeleteComment(c)"><q-item-section class="text-negative">Delete</q-item-section></q-item>
                  </q-list>
                </q-menu>
              </q-btn>
            </q-item-section>
          </q-item>
        </q-list>
        <q-btn
          v-if="hasMore"
          flat
          no-caps
          color="primary"
          label="More comments"
          :loading="moreLoading"
          @click="loadMore"
        />

        <q-form class="q-mt-md q-gutter-sm" @submit="addComment">
          <q-input
            v-model="commentBody"
            type="textarea"
            autogrow
            dense
            label="Write a comment"
            :error="Boolean(commentFields.body)"
            :error-message="commentFields.body"
          />
          <q-file
            v-model="commentImage"
            dense
            clearable
            accept="image/jpeg,image/png,image/gif"
            label="Image or GIF (optional)"
            :error="Boolean(commentFields.image)"
            :error-message="commentFields.image"
          >
            <template #prepend><q-icon name="image" /></template>
          </q-file>
          <div class="row justify-end">
            <q-btn type="submit" color="primary" label="Comment" :loading="commentBusy" :disable="commentBusy" />
          </div>
        </q-form>
      </q-card-section>
    </template>

    <q-dialog v-model="editOpen" no-backdrop-dismiss>
      <q-card class="post-dialog">
        <q-card-section><div class="text-h6">Edit post</div></q-card-section>
        <q-card-section class="q-pt-none">
          <post-form :post="item" @updated="onUpdated" @cancel="editOpen = false" />
        </q-card-section>
      </q-card>
    </q-dialog>
  </q-card>
</template>

<script setup>
// One post with its comments; the card keeps its own copy after an edit.
import { computed, reactive, ref, watch } from 'vue'
import { Dialog, date } from 'quasar'
import { api } from '@/api.js'
import PostForm from '@/components/PostForm.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { useSessionStore } from '@/stores/session.js'

const props = defineProps({
  post: { type: Object, required: true },
})
const emit = defineEmits(['deleted'])

const session = useSessionStore()
const item = ref(props.post)
watch(() => props.post, (value) => { item.value = value })

const privacyLabels = { public: 'Public', almost_private: 'Followers', private: 'Private' }
const privacyLabel = computed(() => privacyLabels[item.value.privacy] || '')

const editOpen = ref(false)
const failedImages = reactive({})

const commentsOpen = ref(false)
const commentsLoading = ref(false)
const comments = ref([])
// The server sends 10 comments per page, newest first.
const commentPage = 10
const hasMore = ref(false)
const moreLoading = ref(false)
const commentBody = ref('')
const commentImage = ref(null)
const commentBusy = ref(false)
const commentFields = ref({})

const editingId = ref(null)
const editBody = ref('')
const editBusy = ref(false)
const editFields = ref({})

function fullName (person) {
  return `${person.first_name} ${person.last_name}`
}

function profileLink (person) {
  return `/profile/${person.id}`
}

function isMine (row) {
  return row.author.id === session.user?.id
}

function imageURL (name) {
  return `/api/images/${encodeURIComponent(name)}`
}

// A missing or hidden file shows a grey box, not a broken image.
function imageFailed (name) {
  failedImages[name] = true
}

function formatTime (value) {
  return date.formatDate(value, 'D MMM YYYY, HH:mm')
}

function onUpdated (updated) {
  item.value = updated
  editOpen.value = false
}

function confirmDelete () {
  Dialog.create({
    title: 'Are you sure?',
    message: 'Delete this post and its comments?',
    cancel: true,
    noBackdropDismiss: true,
  }).onOk(async () => {
    const res = await api.del(`/api/posts/${item.value.id}`)
    if (res.ok) emit('deleted', item.value.id)
  })
}

async function toggleComments () {
  if (commentsOpen.value) {
    commentsOpen.value = false
    return
  }
  commentsLoading.value = true
  const res = await api.get(`/api/posts/${item.value.id}/comments`)
  commentsLoading.value = false
  if (!res.ok) return
  comments.value = res.data
  hasMore.value = res.data.length === commentPage
  commentsOpen.value = true
}

async function loadMore () {
  const last = comments.value[comments.value.length - 1]
  moreLoading.value = true
  // After you delete every shown comment, the first page comes again.
  const url = `/api/posts/${item.value.id}/comments`
  const res = await api.get(last ? `${url}?before=${last.id}` : url)
  moreLoading.value = false
  if (!res.ok) return
  comments.value.push(...res.data)
  hasMore.value = res.data.length === commentPage
}

async function addComment () {
  commentBusy.value = true
  commentFields.value = {}
  const form = new FormData()
  form.set('body', commentBody.value)
  if (commentImage.value) form.set('image', commentImage.value)
  const res = await api.post(`/api/posts/${item.value.id}/comments`, form)
  commentBusy.value = false
  if (!res.ok) {
    commentFields.value = res.fields
    return
  }
  comments.value.unshift(res.data)
  commentBody.value = ''
  commentImage.value = null
}

function startEdit (c) {
  editingId.value = c.id
  editBody.value = c.body
  editFields.value = {}
}

async function saveComment (c) {
  editBusy.value = true
  editFields.value = {}
  const res = await api.put(`/api/comments/${c.id}`, { body: editBody.value })
  editBusy.value = false
  if (!res.ok) {
    editFields.value = res.fields
    return
  }
  comments.value = comments.value.map((row) => (row.id === c.id ? res.data : row))
  editingId.value = null
}

function confirmDeleteComment (c) {
  Dialog.create({
    title: 'Are you sure?',
    message: 'Delete this comment?',
    cancel: true,
    noBackdropDismiss: true,
  }).onOk(async () => {
    const res = await api.del(`/api/comments/${c.id}`)
    if (res.ok) comments.value = comments.value.filter((row) => row.id !== c.id)
  })
}
</script>

<style scoped>
/* Keep the line breaks of the author and break very long words. */
.post-text {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.post-author {
  color: inherit;
  font-weight: 500;
  text-decoration: none;
}

.post-author:hover {
  text-decoration: underline;
}

/* A comment sits in a flex column, which stretches its width. */
/* flex-start keeps the real width; contain keeps the shape. */
.post-image {
  display: block;
  align-self: flex-start;
  max-width: 100%;
  max-height: 480px;
  object-fit: contain;
  border-radius: 4px;
}

.comment-image {
  max-height: 240px;
}

.post-image-missing {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 160px;
  border-radius: 4px;
  background: #424242;
  color: #bdbdbd;
}

.post-menu {
  min-width: 120px;
}

.post-dialog {
  width: 560px;
  max-width: 90vw;
}
</style>
