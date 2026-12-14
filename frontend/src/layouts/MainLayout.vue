<template>
  <q-layout view="lHh Lpr lFf">
    <q-header elevated>
      <q-toolbar>
        <q-btn
          flat
          dense
          round
          icon="menu"
          aria-label="Menu"
          @click="toggleLeftDrawer"
        />

        <q-toolbar-title>Social Network</q-toolbar-title>

        <!-- #7 auth: logout -->
        <q-btn
          v-if="session.user"
          flat
          dense
          no-caps
          icon="logout"
          label="Logout"
          @click="session.logout()"
        />
        <!-- #11 chat: badge -->
        <q-btn
          v-if="session.user"
          flat
          dense
          icon="chat"
          aria-label="Chat"
          to="/chat"
        >
          <q-badge v-if="session.unreadChats > 0" color="negative" floating>
            {{ session.unreadChats }}
          </q-badge>
        </q-btn>
        <!-- #12 notifications: bell -->
        <q-btn
          v-if="session.user"
          flat
          dense
          round
          icon="notifications"
          aria-label="Notifications"
        >
          <q-badge v-if="session.unreadNotifications > 0" color="negative" floating>
            {{ session.unreadNotifications }}
          </q-badge>

          <q-menu
            v-model="notificationMenuOpen"
            class="notification-menu"
            @show="markNotificationsRead"
          >
            <q-list separator>
              <q-item-label header>Notifications</q-item-label>

              <q-item v-if="notificationsLoading && notifications.length === 0">
                <q-item-section class="items-center q-py-md">
                  <q-spinner color="primary" size="2em" />
                </q-item-section>
              </q-item>

              <q-item v-else-if="notifications.length === 0">
                <q-item-section class="text-grey-7 q-py-md">
                  No notifications yet.
                </q-item-section>
              </q-item>

              <q-item
                v-for="item in notifications"
                v-else
                :key="item.id"
                :clickable="notificationDestination(item) !== null"
                @click="openNotification(item)"
              >
                <q-item-section avatar top>
                  <user-avatar :user="item.sender" />
                </q-item-section>

                <q-item-section>
                  <q-item-label class="notification-text">
                    {{ notificationText(item) }}
                  </q-item-label>
                  <q-item-label caption>{{ formatNotificationTime(item.created_at) }}</q-item-label>

                  <div v-if="notificationHasActions(item)" class="q-gutter-sm q-mt-sm">
                    <q-btn
                      dense
                      no-caps
                      color="positive"
                      label="Accept"
                      :loading="notificationActionKey === `${item.id}:accept`"
                      :disable="notificationActionKey !== ''"
                      @click.stop="answerNotification(item, 'accept')"
                    />
                    <q-btn
                      dense
                      no-caps
                      outline
                      color="negative"
                      label="Decline"
                      :loading="notificationActionKey === `${item.id}:decline`"
                      :disable="notificationActionKey !== ''"
                      @click.stop="answerNotification(item, 'decline')"
                    />
                  </div>
                </q-item-section>
              </q-item>

              <q-item v-if="hasMoreNotifications">
                <q-item-section>
                  <q-btn
                    flat
                    no-caps
                    color="primary"
                    label="Load more"
                    :loading="notificationsLoading"
                    @click="loadNotifications(true)"
                  />
                </q-item-section>
              </q-item>
            </q-list>
          </q-menu>
        </q-btn>
      </q-toolbar>
    </q-header>

    <q-drawer
      v-model="leftDrawerOpen"
      show-if-above
      bordered
    >
      <q-list padding>
        <q-item-label header>Navigation</q-item-label>

        <q-item clickable v-ripple to="/" exact>
          <q-item-section avatar>
            <q-icon name="home" />
          </q-item-section>
          <q-item-section>Feed</q-item-section>
        </q-item>

        <q-item clickable v-ripple to="/groups">
          <q-item-section avatar>
            <q-icon name="groups" />
          </q-item-section>
          <q-item-section>Groups</q-item-section>
        </q-item>

        <q-item clickable v-ripple to="/chat">
          <q-item-section avatar>
            <q-icon name="chat" />
          </q-item-section>
          <q-item-section>Chat</q-item-section>
        </q-item>

        <q-item
          v-if="session.user"
          clickable
          v-ripple
          :to="`/profile/${session.user.id}`"
        >
          <q-item-section avatar>
            <q-icon name="person" />
          </q-item-section>
          <q-item-section>My profile</q-item-section>
        </q-item>

        <!-- #8 profile-followers: people -->
        <q-separator spaced />
        <q-item-label header>People</q-item-label>
        <q-item
          v-for="person in people"
          :key="person.id"
          clickable
          v-ripple
          :to="`/profile/${person.id}`"
        >
          <q-item-section avatar>
            <user-avatar :user="person" />
          </q-item-section>
          <q-item-section>
            <q-item-label>{{ person.first_name }} {{ person.last_name }}</q-item-label>
            <q-item-label v-if="person.nickname" caption>@{{ person.nickname }}</q-item-label>
          </q-item-section>
        </q-item>
      </q-list>
    </q-drawer>

    <q-page-container>
      <router-view />
    </q-page-container>
  </q-layout>
</template>

<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api, wsOn } from '@/api.js'
import UserAvatar from '@/components/UserAvatar.vue'
import { useSessionStore } from '@/stores/session.js'

const leftDrawerOpen = ref(false)
const session = useSessionStore()
const router = useRouter()
const people = ref([])
const notifications = ref([])
const notificationMenuOpen = ref(false)
const notificationsLoading = ref(false)
const hasMoreNotifications = ref(false)
const notificationActionKey = ref('')

let offs = []
let notificationsRequest = 0

async function loadChatBadge () {
  if (!session.user) {
    session.unreadChats = 0
    return
  }
  const res = await api.get('/api/chats')
  if (res.ok) {
    session.unreadChats = res.data.reduce((total, chat) => total + chat.unread, 0)
  }
}

async function loadPeople () {
  if (!session.user) {
    people.value = []
    return
  }
  const res = await api.get('/api/users')
  people.value = res.ok ? res.data : []
}

async function loadNotifications (append = false) {
  if (!session.user) {
    notifications.value = []
    hasMoreNotifications.value = false
    session.unreadNotifications = 0
    return
  }

  const before = append ? notifications.value.at(-1)?.id : null
  if (append && !before) return

  const request = ++notificationsRequest
  notificationsLoading.value = true
  const path = before
    ? `/api/notifications?before=${before}&limit=20`
    : '/api/notifications'
  const res = await api.get(path)

  // A live notification may start a newer reload while a page is in flight.
  if (request !== notificationsRequest) return

  notificationsLoading.value = false
  if (!res.ok) return

  notifications.value = append
    ? [...notifications.value, ...res.data]
    : res.data
  hasMoreNotifications.value = res.data.length === 20
  if (!append) {
    session.unreadNotifications = res.data[0]?.unread_count || 0
  }
}

async function markNotificationsRead () {
  const res = await api.post('/api/notifications/read')
  if (res.ok) {
    session.unreadNotifications = 0
    notifications.value = notifications.value.map((item) => ({ ...item, read: true }))
    // Supersede a list request that may have read the rows before this update.
    await loadNotifications()
  }
}

function notificationName (item) {
  return `${item.sender.first_name} ${item.sender.last_name}`.trim()
}

function notificationText (item) {
  const name = notificationName(item)
  switch (item.type) {
    case 'follow_request': return `${name} wants to follow you`
    case 'follow_accepted': return `${name} accepted your follow request`
    case 'group_invite': return `${name} invited you to ${item.group?.title || 'a group'}`
    case 'group_request': return `${name} wants to join ${item.group?.title || 'a group'}`
    case 'group_event': return `New event ${item.event?.title || ''} in ${item.group?.title || 'a group'}`
    case 'group_invite_accepted': return `${name} accepted your invitation to ${item.group?.title || 'a group'}`
    case 'group_request_accepted': return `${name} accepted your request to join ${item.group?.title || 'a group'}`
    default: return 'New notification'
  }
}

function notificationHasActions (item) {
  return ['follow_request', 'group_invite', 'group_request'].includes(item.type)
}

function notificationDestination (item) {
  if (item.type === 'follow_accepted') return `/profile/${item.sender.id}`
  const groupTypes = ['group_event', 'group_invite_accepted', 'group_request_accepted']
  if (groupTypes.includes(item.type) && item.group) return `/groups/${item.group.id}`
  return null
}

function openNotification (item) {
  const destination = notificationDestination(item)
  if (!destination) return
  notificationMenuOpen.value = false
  router.push(destination)
}

function notificationActionPath (item, action) {
  if (item.type === 'follow_request') {
    return `/api/follow-requests/${item.sender.id}/${action}`
  }
  if (item.type === 'group_invite') {
    return `/api/groups/${item.group.id}/invitation/${action}`
  }
  return `/api/groups/${item.group.id}/requests/${item.sender.id}/${action}`
}

async function answerNotification (item, action) {
  if (notificationActionKey.value || !notificationHasActions(item) || !item.sender) return
  if (item.type !== 'follow_request' && !item.group) return

  notificationActionKey.value = `${item.id}:${action}`
  const res = await api.post(notificationActionPath(item, action))
  notificationActionKey.value = ''

  // A second tab may have answered first. Refresh after that expected 404 too.
  if (res.ok || res.status === 404) {
    await loadNotifications()
  }
}

function formatNotificationTime (value) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '' : date.toLocaleString()
}

watch(() => session.user, () => {
  loadPeople()
  loadChatBadge()
  loadNotifications()
}, { immediate: true })

onMounted(() => {
  offs = [
    wsOn('chat.message', loadChatBadge),
    wsOn('chat.deleted', loadChatBadge),
    wsOn('chat.read', loadChatBadge),
    wsOn('notification.new', () => loadNotifications()),
    wsOn('notifications.changed', () => loadNotifications()),
    wsOn('notifications.read', () => {
      session.unreadNotifications = 0
      notifications.value = notifications.value.map((item) => ({ ...item, read: true }))
    }),
    wsOn('socket.open', () => {
      loadChatBadge()
      loadNotifications()
    }),
  ]
})

onUnmounted(() => {
  offs.forEach((off) => off())
  offs = []
})

function toggleLeftDrawer () {
  leftDrawerOpen.value = !leftDrawerOpen.value
}
</script>

<style scoped>
.notification-menu {
  width: min(420px, calc(100vw - 24px));
  max-width: 420px;
}

.notification-text {
  overflow-wrap: anywhere;
}
</style>
