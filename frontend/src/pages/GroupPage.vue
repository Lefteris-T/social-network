<template>
  <q-page padding>
    <div class="group-page q-mx-auto">
      <q-inner-loading :showing="loading" label="Loading group..." />

      <template v-if="group">
        <q-card flat bordered>
          <q-card-section>
            <div class="row items-start q-col-gutter-md">
              <div class="col">
                <div class="text-h5">{{ group.title }}</div>
                <div class="text-body1 q-mt-sm">{{ group.description }}</div>
                <div class="text-caption text-grey-6 q-mt-sm">
                  Created by
                  <router-link :to="`/profile/${group.creator.id}`" class="group-link text-grey-6">
                    {{ group.creator.first_name }} {{ group.creator.last_name }}
                  </router-link>
                  · {{ group.member_count }} {{ group.member_count === 1 ? 'member' : 'members' }}
                </div>
              </div>

              <div class="col-12 col-sm-auto q-gutter-sm">
                <template v-if="group.my_status === 'member'">
                  <q-btn
                    v-if="isCreator"
                    color="negative"
                    label="Delete group"
                    :loading="groupBusy"
                    @click="confirmDelete"
                  />
                  <q-btn
                    v-else
                    flat
                    color="negative"
                    label="Leave group"
                    :loading="groupBusy"
                    @click="confirmLeave"
                  />
                </template>
                <template v-else-if="group.my_status === 'invited'">
                  <q-btn
                    color="positive"
                    label="Accept"
                    :loading="groupBusy"
                    @click="answerInvitation(true)"
                  />
                  <q-btn
                    flat
                    color="negative"
                    label="Decline"
                    :disable="groupBusy"
                    @click="answerInvitation(false)"
                  />
                </template>
                <q-btn
                  v-else-if="group.my_status === 'requested'"
                  outline
                  color="grey-7"
                  label="Requested"
                  disable
                />
                <q-btn
                  v-else
                  color="primary"
                  label="Request to join"
                  :loading="groupBusy"
                  @click="joinGroup"
                />
              </div>
            </div>
          </q-card-section>
        </q-card>

        <q-card v-if="group.my_status === 'member'" flat bordered class="q-mt-md">
          <q-tabs v-model="tab" align="left" active-color="primary" indicator-color="primary">
            <q-tab name="events" label="Events" />
            <q-tab name="members" label="Members" />
            <q-tab name="posts" label="Posts" />
            <q-tab name="chat" label="Chat" />
          </q-tabs>
          <q-separator />

          <q-tab-panels v-model="tab" animated>
            <q-tab-panel name="events">
              <div class="row items-center q-mb-md">
                <div class="text-subtitle1 col">Events</div>
                <q-btn color="primary" icon="add" label="Create event" no-caps @click="openEvent" />
              </div>

              <div v-if="events.length === 0" class="text-grey-6">
                No events yet.
              </div>
              <q-list v-else separator>
                <q-item v-for="event in events" :key="event.id" class="q-py-md">
                  <q-item-section>
                    <q-item-label class="text-subtitle1">{{ event.title }}</q-item-label>
                    <q-item-label v-if="event.description">{{ event.description }}</q-item-label>
                    <q-item-label caption>
                      {{ localTime(event.starts_at) }}
                      <q-badge v-if="isPast(event.starts_at)" color="grey-7" class="q-ml-sm">Past</q-badge>
                    </q-item-label>
                    <div class="text-caption q-mt-sm">
                      <span class="text-positive">{{ event.going_count }} going</span>
                      <span class="text-grey-6 q-mx-xs">·</span>
                      <span class="text-grey-6">{{ event.not_going_count }} not going</span>
                    </div>
                  </q-item-section>
                  <q-item-section side top>
                    <q-btn-toggle
                      :model-value="event.my_response === 'none' ? null : event.my_response"
                      :options="responseOptions"
                      :disable="busyEvent === event.id"
                      toggle-color="primary"
                      @update:model-value="answerEvent(event, $event)"
                    />
                  </q-item-section>
                </q-item>
              </q-list>
            </q-tab-panel>

            <q-tab-panel name="members">
              <div class="row items-center q-mb-sm">
                <div class="text-subtitle1 col">Invite a follower</div>
              </div>
              <div v-if="followerOptions.length" class="row items-end q-col-gutter-sm q-mb-md">
                <div class="col-12 col-sm-7">
                  <q-select
                    v-model="inviteUserId"
                    :options="followerOptions"
                    label="Your followers"
                    emit-value
                    map-options
                    outlined
                    dense
                  />
                </div>
                <div class="col-auto">
                  <q-btn
                    color="primary"
                    label="Invite"
                    :disable="!inviteUserId"
                    :loading="inviteBusy"
                    @click="invite"
                  />
                </div>
              </div>
              <div v-else class="text-grey-6 q-mb-md">
                You have no followers to invite yet.
              </div>

              <div class="text-subtitle1 q-mt-md q-mb-sm">Members</div>
              <q-list separator>
                <q-item
                  v-for="member in group.members"
                  :key="member.id"
                  clickable
                  :to="`/profile/${member.id}`"
                >
                  <q-item-section avatar>
                    <q-avatar color="primary" text-color="white">
                      <img v-if="member.avatar" :src="avatarURL(member.avatar)" alt="">
                      <span v-else>{{ initials(member) }}</span>
                    </q-avatar>
                  </q-item-section>
                  <q-item-section>
                    <q-item-label>{{ member.first_name }} {{ member.last_name }}</q-item-label>
                    <q-item-label v-if="member.nickname" caption>@{{ member.nickname }}</q-item-label>
                  </q-item-section>
                  <q-item-section v-if="member.id === group.creator.id" side>
                    <q-badge color="primary">Creator</q-badge>
                  </q-item-section>
                </q-item>
              </q-list>

              <template v-if="isCreator">
                <div class="text-subtitle1 q-mt-lg q-mb-sm">Join requests</div>
                <div v-if="!group.requests || group.requests.length === 0" class="text-grey-6">
                  No join requests.
                </div>
                <q-list v-else separator>
                  <q-item v-for="user in group.requests" :key="user.id">
                    <q-item-section avatar>
                      <q-avatar color="primary" text-color="white">
                        <img v-if="user.avatar" :src="avatarURL(user.avatar)" alt="">
                        <span v-else>{{ initials(user) }}</span>
                      </q-avatar>
                    </q-item-section>
                    <q-item-section>
                      <q-item-label>
                        <router-link :to="`/profile/${user.id}`" class="group-link text-blue-5">
                          {{ user.first_name }} {{ user.last_name }}
                        </router-link>
                      </q-item-label>
                      <q-item-label v-if="user.nickname" caption>@{{ user.nickname }}</q-item-label>
                    </q-item-section>
                    <q-item-section side>
                      <div class="q-gutter-xs">
                        <q-btn
                          dense
                          color="positive"
                          label="Accept"
                          :disable="busyRequest === user.id"
                          @click="answerRequest(user, true)"
                        />
                        <q-btn
                          dense
                          flat
                          color="negative"
                          label="Decline"
                          :disable="busyRequest === user.id"
                          @click="answerRequest(user, false)"
                        />
                      </div>
                    </q-item-section>
                  </q-item>
                </q-list>
              </template>
            </q-tab-panel>

            <q-tab-panel name="posts">
              <post-form :group-id="group.id" class="q-mb-md" @created="addPost" />
              <post-list ref="postList" :url="`/api/groups/${group.id}/posts`" />
            </q-tab-panel>

            <q-tab-panel name="chat">
              <div class="group-chat-box">
                <chat-box :group-id="group.id" />
              </div>
            </q-tab-panel>
          </q-tab-panels>
        </q-card>
      </template>

      <q-card v-else-if="!loading" flat bordered>
        <q-card-section class="text-grey-6">Group not found.</q-card-section>
      </q-card>
    </div>

    <q-dialog v-model="eventOpen" no-backdrop-dismiss>
      <q-card class="group-dialog">
        <q-card-section><div class="text-h6">Create event</div></q-card-section>
        <q-card-section class="q-gutter-md">
          <q-input
            v-model="eventForm.title"
            label="Title"
            maxlength="100"
            counter
            :error="Boolean(eventFields.title)"
            :error-message="eventFields.title"
          />
          <q-input
            v-model="eventForm.description"
            type="textarea"
            label="Description (optional)"
            maxlength="500"
            counter
            :error="Boolean(eventFields.description)"
            :error-message="eventFields.description"
          />
          <div class="row q-col-gutter-sm">
            <div class="col-12 col-sm-6">
              <q-input
                v-model="eventForm.date"
                label="Day"
                readonly
                :error="Boolean(eventFields.starts_at)"
                :error-message="eventFields.starts_at"
              >
                <template #append>
                  <q-icon name="event" class="cursor-pointer">
                    <q-popup-proxy cover transition-show="scale" transition-hide="scale">
                      <q-date v-model="eventForm.date" mask="YYYY-MM-DD" />
                    </q-popup-proxy>
                  </q-icon>
                </template>
              </q-input>
            </div>
            <div class="col-12 col-sm-6">
              <q-input v-model="eventForm.time" label="Time" readonly>
                <template #append>
                  <q-icon name="schedule" class="cursor-pointer">
                    <q-popup-proxy cover transition-show="scale" transition-hide="scale">
                      <q-time v-model="eventForm.time" mask="HH:mm" format24h />
                    </q-popup-proxy>
                  </q-icon>
                </template>
              </q-input>
            </div>
          </div>
        </q-card-section>
        <q-card-actions align="right">
          <q-btn flat label="Cancel" v-close-popup />
          <q-btn color="primary" label="Create" :loading="eventBusy" @click="createEvent" />
        </q-card-actions>
      </q-card>
    </q-dialog>
  </q-page>
</template>

<script setup>
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { Dialog, Notify } from 'quasar'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api.js'
import ChatBox from '@/components/ChatBox.vue'
import PostForm from '@/components/PostForm.vue'
import PostList from '@/components/PostList.vue'
import { useSessionStore } from '@/stores/session.js'

const route = useRoute()
const router = useRouter()
const session = useSessionStore()

const group = ref(null)
const events = ref([])
const followers = ref([])
const postList = ref(null)
const loading = ref(false)
const groupBusy = ref(false)
const busyEvent = ref(0)
const busyRequest = ref(0)
const tab = ref('events')
let loadSequence = 0

const responseOptions = [
  { label: 'Going', value: 'going' },
  { label: 'Not going', value: 'not_going' },
]

const isCreator = computed(() => (
  Number(group.value?.creator?.id) === Number(session.user?.id)
))
const followerOptions = computed(() => followers.value.map(person => ({
  label: `${person.first_name} ${person.last_name}`,
  value: person.id,
})))

const inviteUserId = ref(null)
const inviteBusy = ref(false)

const eventOpen = ref(false)
const eventBusy = ref(false)
const eventFields = ref({})
const eventForm = reactive({ title: '', description: '', date: '', time: '' })

function avatarURL (name) {
  return `/api/images/${encodeURIComponent(name)}`
}

function initials (person) {
  return `${person?.first_name?.[0] || ''}${person?.last_name?.[0] || ''}`.toUpperCase() || '?'
}

function localTime (value) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}

function isPast (value) {
  const date = new Date(value)
  return !Number.isNaN(date.getTime()) && date < new Date()
}

function addPost (post) {
  postList.value?.add(post)
}

async function loadEvents (sequence) {
  const id = group.value?.id
  if (!id) return
  const res = await api.get(`/api/groups/${id}/events`)
  if (sequence === loadSequence && group.value?.id === id && res.ok) {
    events.value = res.data
  }
}

async function loadFollowers (sequence) {
  if (!session.user) return
  const res = await api.get(`/api/users/${session.user.id}/followers`)
  if (sequence === loadSequence && res.ok) followers.value = res.data
}

async function loadGroup ({ clear = false } = {}) {
  const sequence = ++loadSequence
  loading.value = true
  if (clear) {
    group.value = null
    events.value = []
    followers.value = []
    tab.value = 'events'
  }
  inviteUserId.value = null

  const id = route.params.id
  const res = await api.get(`/api/groups/${encodeURIComponent(id)}`)
  if (sequence !== loadSequence) return
  if (!res.ok) {
    loading.value = false
    return
  }

  group.value = res.data
  if (res.data.my_status === 'member') {
    await Promise.all([loadEvents(sequence), loadFollowers(sequence)])
    if (sequence !== loadSequence) return
  } else {
    events.value = []
    followers.value = []
  }
  loading.value = false
}

watch(() => route.params.id, () => loadGroup({ clear: true }), { immediate: true })
onBeforeUnmount(() => { loadSequence += 1 })

async function joinGroup () {
  groupBusy.value = true
  const res = await api.post(`/api/groups/${group.value.id}/join`)
  if (res.ok) await loadGroup()
  groupBusy.value = false
}

async function answerInvitation (accept) {
  groupBusy.value = true
  const action = accept ? 'accept' : 'decline'
  const res = await api.post(`/api/groups/${group.value.id}/invitation/${action}`)
  if (res.ok) await loadGroup()
  groupBusy.value = false
}

async function answerRequest (user, accept) {
  busyRequest.value = user.id
  const action = accept ? 'accept' : 'decline'
  const res = await api.post(`/api/groups/${group.value.id}/requests/${user.id}/${action}`)
  if (res.ok) await loadGroup()
  busyRequest.value = 0
}

async function invite () {
  if (!inviteUserId.value) return
  inviteBusy.value = true
  const res = await api.post(`/api/groups/${group.value.id}/invite`, {
    user_id: inviteUserId.value,
  })
  if (res.ok) {
    inviteUserId.value = null
    Notify.create({ type: 'positive', message: 'Invitation sent.' })
  }
  inviteBusy.value = false
}

function openEvent () {
  eventForm.title = ''
  eventForm.description = ''
  eventForm.date = ''
  eventForm.time = ''
  eventFields.value = {}
  eventOpen.value = true
}

async function createEvent () {
  eventFields.value = {}
  if (!eventForm.date || !eventForm.time) {
    eventFields.value = { starts_at: 'Choose a day and a time.' }
    return
  }
  const starts = new Date(`${eventForm.date}T${eventForm.time}:00`)
  if (Number.isNaN(starts.getTime())) {
    eventFields.value = { starts_at: 'Choose a valid day and time.' }
    return
  }

  eventBusy.value = true
  const res = await api.post(`/api/groups/${group.value.id}/events`, {
    title: eventForm.title,
    description: eventForm.description,
    starts_at: starts.toISOString(),
  })
  if (res.ok) {
    eventOpen.value = false
    Notify.create({ type: 'positive', message: 'Event created.' })
    await loadEvents(loadSequence)
  } else {
    eventFields.value = res.fields
  }
  eventBusy.value = false
}

async function answerEvent (event, response) {
  if (!response) return
  busyEvent.value = event.id
  const res = await api.put(`/api/events/${event.id}/response`, { response })
  if (res.ok) await loadEvents(loadSequence)
  busyEvent.value = 0
}

function confirmDelete () {
  Dialog.create({
    title: 'Are you sure?',
    message: 'Delete this group, its posts, events and chat?',
    cancel: true,
    noBackdropDismiss: true,
  }).onOk(deleteGroup)
}

async function deleteGroup () {
  groupBusy.value = true
  const res = await api.del(`/api/groups/${group.value.id}`)
  if (res.ok) {
    router.push('/groups')
    return
  }
  groupBusy.value = false
}

function confirmLeave () {
  Dialog.create({
    title: 'Are you sure?',
    message: 'Leave this group? Your posts, comments and messages will stay.',
    cancel: true,
    noBackdropDismiss: true,
  }).onOk(leaveGroup)
}

async function leaveGroup () {
  groupBusy.value = true
  const res = await api.post(`/api/groups/${group.value.id}/leave`)
  if (res.ok) {
    router.push('/groups')
    return
  }
  groupBusy.value = false
}
</script>

<style scoped>
.group-page {
  max-width: 960px;
}

.group-link {
  text-decoration: none;
}

.group-dialog {
  width: 100%;
  max-width: 560px;
}

.group-chat-box {
  height: min(70vh, 640px);
  min-height: 360px;
}
</style>
