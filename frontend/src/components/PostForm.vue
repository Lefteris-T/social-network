<template>
  <q-form class="q-gutter-sm" @submit="submit">
    <q-input
      v-model="body"
      type="textarea"
      autogrow
      :label="post ? 'Text' : 'What is on your mind?'"
      :error="Boolean(fields.body)"
      :error-message="fields.body"
      @update:model-value="clearField('body')"
    />

    <q-file
      v-if="!post"
      v-model="image"
      clearable
      accept="image/jpeg,image/png,image/gif"
      label="Image or GIF (optional)"
      :error="Boolean(fields.image)"
      :error-message="fields.image"
      @update:model-value="clearField('image')"
    >
      <template #prepend><q-icon name="image" /></template>
    </q-file>

    <q-select
      v-if="showPrivacy"
      v-model="privacy"
      :options="privacyOptions"
      emit-value
      map-options
      label="Who can see it"
      :error="Boolean(fields.privacy)"
      :error-message="fields.privacy"
      @update:model-value="clearField('privacy')"
    />

    <q-select
      v-if="showPrivacy && privacy === 'private'"
      v-model="viewers"
      :options="followers"
      multiple
      use-chips
      emit-value
      map-options
      label="Choose followers"
      :loading="followersLoading"
      :error="Boolean(fields.viewers)"
      :error-message="fields.viewers"
      @update:model-value="clearField('viewers')"
    >
      <template #no-option>
        <q-item><q-item-section class="text-grey-6">You have no followers yet.</q-item-section></q-item>
      </template>
    </q-select>

    <div class="row justify-end q-gutter-sm">
      <q-btn v-if="post" flat label="Cancel" :disable="busy" @click="emit('cancel')" />
      <q-btn type="submit" color="primary" :label="post ? 'Save' : 'Post'" :loading="busy" :disable="busy" />
    </div>
  </q-form>
</template>

<script setup>
// One form for a new post, a group post (groupId) and an edit (post).
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '@/api.js'
import { useSessionStore } from '@/stores/session.js'

const props = defineProps({
  groupId: { type: Number, default: null },
  post: { type: Object, default: null },
})
const emit = defineEmits(['created', 'updated', 'cancel'])

const session = useSessionStore()
const privacyOptions = [
  { label: 'Public: everyone', value: 'public' },
  { label: 'Almost private: my followers', value: 'almost_private' },
  { label: 'Private: chosen followers', value: 'private' },
]

const body = ref(props.post?.body || '')
const image = ref(null)
const privacy = ref(props.post?.privacy || 'public')
const viewers = ref([...(props.post?.viewers || [])])
const followers = ref([])
const followersLoading = ref(false)
let followersLoaded = false
const busy = ref(false)
const fields = ref({})

// Group posts are always public, so their form has no privacy box.
const showPrivacy = computed(() => !props.groupId && !props.post?.group_id)

function clearField (name) {
  if (fields.value[name]) fields.value = { ...fields.value, [name]: '' }
}

// The followers load only when Private is chosen, once per form.
async function loadFollowers () {
  if (followersLoaded || !session.user) return
  followersLoaded = true
  followersLoading.value = true
  const res = await api.get(`/api/users/${session.user.id}/followers`)
  followers.value = res.ok
    ? res.data.map((person) => ({ label: `${person.first_name} ${person.last_name}`, value: person.id }))
    : []
  followersLoading.value = false
}

watch(privacy, (value) => { if (value === 'private') loadFollowers() })
onMounted(() => { if (privacy.value === 'private') loadFollowers() })

function reset () {
  body.value = ''
  image.value = null
  privacy.value = 'public'
  viewers.value = []
}

async function submit () {
  busy.value = true
  fields.value = {}
  const chosen = privacy.value === 'private' ? viewers.value : []
  let res
  if (props.post) {
    // An edit keeps the image, so it sends JSON.
    res = await api.put(`/api/posts/${props.post.id}`, { body: body.value, privacy: privacy.value, viewers: chosen })
  } else {
    const form = new FormData()
    form.set('body', body.value)
    if (image.value) form.set('image', image.value)
    if (showPrivacy.value) {
      form.set('privacy', privacy.value)
      for (const id of chosen) form.append('viewers', id)
    }
    res = await api.post(props.groupId ? `/api/groups/${props.groupId}/posts` : '/api/posts', form)
  }
  busy.value = false

  if (!res.ok) {
    fields.value = res.fields
    return
  }
  if (props.post) {
    emit('updated', res.data)
    return
  }
  emit('created', res.data)
  reset()
}
</script>
