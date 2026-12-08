<template>
  <q-page padding>
    <div class="profile-page q-mx-auto">
      <q-inner-loading :showing="loading" label="Loading profile..." />

      <q-card v-if="profile" flat bordered>
        <q-card-section class="row items-center q-col-gutter-md">
          <div class="col-auto">
            <q-avatar size="88px" color="primary" text-color="white">
              <img v-if="profile.avatar" :src="avatarURL(profile.avatar)" alt="Profile avatar">
              <span v-else>{{ initials(profile) }}</span>
            </q-avatar>
          </div>
          <div class="col">
            <div class="text-h5">{{ profile.first_name }} {{ profile.last_name }}</div>
            <div v-if="profile.nickname" class="text-subtitle1 text-grey-6">@{{ profile.nickname }}</div>
            <q-badge :color="profile.is_public ? 'positive' : 'grey-7'" class="q-mt-sm">
              {{ profile.is_public ? 'Public profile' : 'Private profile' }}
            </q-badge>
          </div>

          <div v-if="ownProfile" class="col-12 col-sm-auto">
            <q-toggle
              :model-value="profile.is_public"
              :disable="privacyBusy"
              :label="profile.is_public ? 'Public' : 'Private'"
              @update:model-value="confirmPrivacy"
            />
          </div>
          <div v-else class="col-12 col-sm-auto q-gutter-sm">
            <q-btn
              :color="profile.i_follow === 'accepted' ? 'negative' : 'primary'"
              :outline="profile.i_follow !== 'none'"
              :label="followLabel"
              :loading="followBusy"
              @click="changeFollow"
            />
            <template v-if="profile.follows_me === 'pending'">
              <q-btn color="positive" label="Accept" :disable="followBusy" @click="answerRequest(true)" />
              <q-btn flat color="negative" label="Decline" :disable="followBusy" @click="answerRequest(false)" />
            </template>
          </div>
        </q-card-section>

        <q-separator />

        <q-card-section v-if="profile.can_see">
          <q-list separator>
            <q-item>
              <q-item-section>
                <q-item-label caption>Email</q-item-label>
                <q-item-label>{{ profile.email }}</q-item-label>
              </q-item-section>
            </q-item>
            <q-item>
              <q-item-section>
                <q-item-label caption>Date of birth</q-item-label>
                <q-item-label>{{ profile.date_of_birth }}</q-item-label>
              </q-item-section>
            </q-item>
            <q-item>
              <q-item-section>
                <q-item-label caption>About me</q-item-label>
                <q-item-label>{{ profile.about_me || '—' }}</q-item-label>
              </q-item-section>
            </q-item>
          </q-list>

          <div v-if="ownProfile" class="q-mt-md q-gutter-sm">
            <q-btn outline color="primary" icon="edit" label="Edit profile" @click="openEdit" />
            <q-btn outline color="primary" icon="key" label="Change password" @click="openPassword" />
            <q-btn outline color="negative" icon="delete_forever" label="Delete account" @click="openDelete" />
          </div>
        </q-card-section>
        <q-card-section v-else class="text-grey-6">
          This profile is private. Follow this user to see their details, followers and following.
        </q-card-section>
      </q-card>

      <q-card v-if="profile?.can_see" flat bordered class="q-mt-md">
        <q-tabs v-model="tab" align="left" active-color="primary" indicator-color="primary">
          <q-tab name="followers" label="Followers" />
          <q-tab name="following" label="Following" />
          <!-- #9 posts: tab -->
        </q-tabs>
        <q-separator />
        <q-tab-panels v-model="tab" animated>
          <q-tab-panel name="followers">
            <people-list :people="followers" empty-label="No followers yet." />
          </q-tab-panel>
          <q-tab-panel name="following">
            <people-list :people="following" empty-label="Not following anyone yet." />
          </q-tab-panel>
          <!-- #9 posts: panel -->
        </q-tab-panels>
      </q-card>
    </div>

    <q-dialog v-model="editOpen" persistent>
      <q-card class="profile-dialog">
        <q-card-section><div class="text-h6">Edit profile</div></q-card-section>
        <q-card-section class="q-gutter-md">
          <q-input v-model="edit.email" type="email" label="Email" :error="Boolean(editFields.email)" :error-message="editFields.email" />
          <q-input v-model="edit.first_name" label="First name" :error="Boolean(editFields.first_name)" :error-message="editFields.first_name" />
          <q-input v-model="edit.last_name" label="Last name" :error="Boolean(editFields.last_name)" :error-message="editFields.last_name" />
          <q-input v-model="edit.date_of_birth" type="date" label="Date of birth" stack-label :error="Boolean(editFields.date_of_birth)" :error-message="editFields.date_of_birth" />
          <q-file v-model="edit.avatar" accept="image/jpeg,image/png,image/gif" label="New avatar (optional)" :error="Boolean(editFields.avatar)" :error-message="editFields.avatar" />
          <q-input v-model="edit.nickname" label="Nickname (optional)" maxlength="30" :error="Boolean(editFields.nickname)" :error-message="editFields.nickname" />
          <q-input v-model="edit.about_me" type="textarea" label="About me (optional)" maxlength="500" counter :error="Boolean(editFields.about_me)" :error-message="editFields.about_me" />
        </q-card-section>
        <q-card-actions align="right">
          <q-btn flat label="Cancel" v-close-popup />
          <q-btn color="primary" label="Save" :loading="editBusy" @click="saveEdit" />
        </q-card-actions>
      </q-card>
    </q-dialog>

    <q-dialog v-model="passwordOpen" persistent>
      <q-card class="profile-dialog">
        <q-card-section><div class="text-h6">Change password</div></q-card-section>
        <q-card-section class="q-gutter-md">
          <q-input v-model="password.current" type="password" label="Current password" :error="Boolean(passwordFields.current_password)" :error-message="passwordFields.current_password" />
          <q-input v-model="password.next" type="password" label="New password" :error="Boolean(passwordFields.new_password)" :error-message="passwordFields.new_password" />
        </q-card-section>
        <q-card-actions align="right">
          <q-btn flat label="Cancel" v-close-popup />
          <q-btn color="primary" label="Change password" :loading="passwordBusy" @click="savePassword" />
        </q-card-actions>
      </q-card>
    </q-dialog>

    <q-dialog v-model="deleteOpen" persistent>
      <q-card class="profile-dialog">
        <q-card-section>
          <div class="text-h6 text-negative">Delete account?</div>
          <p class="q-mb-none">This permanently deletes your account and everything you created.</p>
          <p v-if="profile?.created_groups?.length" class="q-mb-none">
            These groups will also be deleted: <strong>{{ profile.created_groups.join(', ') }}</strong>.
          </p>
        </q-card-section>
        <q-card-section>
          <q-input v-model="deletePassword" type="password" label="Password" :error="Boolean(deleteFields.password)" :error-message="deleteFields.password" />
        </q-card-section>
        <q-card-actions align="right">
          <q-btn flat label="Cancel" v-close-popup />
          <q-btn color="negative" label="Delete permanently" :loading="deleteBusy" @click="deleteAccount" />
        </q-card-actions>
      </q-card>
    </q-dialog>
  </q-page>
</template>

<script setup>
import { computed, defineComponent, h, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { Dialog, Notify, QAvatar, QItem, QItemLabel, QItemSection, QList } from 'quasar'
import { useRoute } from 'vue-router'
import { api } from '@/api.js'
import { useSessionStore } from '@/stores/session.js'

const PeopleList = defineComponent({
  props: {
    people: { type: Array, required: true },
    emptyLabel: { type: String, required: true },
  },
  setup (props) {
    return () => props.people.length === 0
      ? h('div', { class: 'text-grey-6' }, props.emptyLabel)
      : h(QList, { separator: true }, () => props.people.map((person) => h(QItem, {
          key: person.id,
          clickable: true,
          to: `/profile/${person.id}`,
        }, () => [
          h(QItemSection, { avatar: true }, () => h(QAvatar, { color: 'primary', textColor: 'white' }, () => person.avatar
            ? h('img', { src: avatarURL(person.avatar), alt: '' })
            : initials(person))),
          h(QItemSection, null, () => [
            h(QItemLabel, null, () => `${person.first_name} ${person.last_name}`),
            person.nickname ? h(QItemLabel, { caption: true }, () => `@${person.nickname}`) : null,
          ]),
        ])))
  },
})

const route = useRoute()
const session = useSessionStore()
const profile = ref(null)
const followers = ref([])
const following = ref([])
const tab = ref('followers')
const loading = ref(false)
const followBusy = ref(false)
const privacyBusy = ref(false)
let loadSequence = 0

const ownProfile = computed(() => Number(profile.value?.id) === Number(session.user?.id))
const followLabel = computed(() => ({ none: 'Follow', pending: 'Requested', accepted: 'Unfollow' })[profile.value?.i_follow] || 'Follow')

const editOpen = ref(false)
const editBusy = ref(false)
const editFields = ref({})
const edit = reactive({ email: '', first_name: '', last_name: '', date_of_birth: '', avatar: null, nickname: '', about_me: '' })
const passwordOpen = ref(false)
const passwordBusy = ref(false)
const passwordFields = ref({})
const password = reactive({ current: '', next: '' })
const deleteOpen = ref(false)
const deleteBusy = ref(false)
const deletePassword = ref('')
const deleteFields = ref({})

function avatarURL (name) {
  return `/api/images/${encodeURIComponent(name)}`
}

function initials (person) {
  return `${person?.first_name?.[0] || ''}${person?.last_name?.[0] || ''}`.toUpperCase() || '?'
}

async function loadProfile () {
  const sequence = ++loadSequence
  loading.value = true
  profile.value = null
  followers.value = []
  following.value = []
  const id = route.params.id
  const res = await api.get(`/api/users/${encodeURIComponent(id)}`)
  if (sequence !== loadSequence) return
  if (!res.ok) {
    loading.value = false
    return
  }
  profile.value = res.data
  if (res.data.can_see) {
    const [followersRes, followingRes] = await Promise.all([
      api.get(`/api/users/${res.data.id}/followers`),
      api.get(`/api/users/${res.data.id}/following`),
    ])
    if (sequence !== loadSequence) return
    followers.value = followersRes.ok ? followersRes.data : []
    following.value = followingRes.ok ? followingRes.data : []
  }
  loading.value = false
}

watch(() => route.params.id, loadProfile, { immediate: true })
onBeforeUnmount(() => { loadSequence += 1 })

function confirmPrivacy (next) {
  Dialog.create({
    title: 'Are you sure?',
    message: `Make your profile ${next ? 'public' : 'private'}? Pending follow requests will stay pending.`,
    cancel: true,
    persistent: true,
  }).onOk(() => updatePrivacy(next))
}

async function updatePrivacy (next) {
  privacyBusy.value = true
  const res = await api.put('/api/me/privacy', { is_public: next })
  if (res.ok) {
    profile.value.is_public = next
    session.user.is_public = next
  }
  privacyBusy.value = false
}

function changeFollow () {
  if (profile.value.i_follow === 'accepted') {
    Dialog.create({ title: 'Are you sure?', message: `Unfollow ${profile.value.first_name}?`, cancel: true, persistent: true })
      .onOk(runFollowChange)
    return
  }
  runFollowChange()
}

async function runFollowChange () {
  followBusy.value = true
  const id = profile.value.id
  const res = profile.value.i_follow === 'none'
    ? await api.post(`/api/users/${id}/follow`)
    : await api.del(`/api/users/${id}/follow`)
  if (res.ok) await loadProfile()
  followBusy.value = false
}

async function answerRequest (accept) {
  followBusy.value = true
  const action = accept ? 'accept' : 'decline'
  const res = await api.post(`/api/follow-requests/${profile.value.id}/${action}`)
  if (res.ok) await loadProfile()
  followBusy.value = false
}

function openEdit () {
  Object.assign(edit, {
    email: profile.value.email,
    first_name: profile.value.first_name,
    last_name: profile.value.last_name,
    date_of_birth: profile.value.date_of_birth,
    avatar: null,
    nickname: profile.value.nickname,
    about_me: profile.value.about_me,
  })
  editFields.value = {}
  editOpen.value = true
}

async function saveEdit () {
  editBusy.value = true
  editFields.value = {}
  const form = new FormData()
  for (const key of ['email', 'first_name', 'last_name', 'date_of_birth', 'nickname', 'about_me']) form.set(key, edit[key])
  if (edit.avatar) form.set('avatar', edit.avatar)
  const res = await api.put('/api/me', form)
  if (res.ok) {
    session.user = res.data
    editOpen.value = false
    await loadProfile()
  } else {
    editFields.value = res.fields
  }
  editBusy.value = false
}

function openPassword () {
  password.current = ''
  password.next = ''
  passwordFields.value = {}
  passwordOpen.value = true
}

async function savePassword () {
  passwordBusy.value = true
  passwordFields.value = {}
  const res = await api.put('/api/me/password', { current_password: password.current, new_password: password.next })
  if (res.ok) {
    passwordOpen.value = false
    Notify.create({ type: 'positive', message: 'Password changed. Other sessions were signed out.' })
  } else {
    passwordFields.value = res.fields
  }
  passwordBusy.value = false
}

function openDelete () {
  deletePassword.value = ''
  deleteFields.value = {}
  deleteOpen.value = true
}

async function deleteAccount () {
  deleteBusy.value = true
  deleteFields.value = {}
  const res = await api.del('/api/me', { password: deletePassword.value })
  if (res.ok) {
    session.user = null
    window.location.replace('/login')
    return
  }
  deleteFields.value = res.fields
  deleteBusy.value = false
}
</script>

<style scoped>
.profile-page {
  max-width: 860px;
}

.profile-dialog {
  width: 100%;
  max-width: 560px;
}
</style>
