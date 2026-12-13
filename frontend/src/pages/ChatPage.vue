<template>
  <q-page padding>
    <div class="chat-page q-mx-auto">
      <div class="text-h5 q-mb-md">Chat</div>

      <div v-if="loading" class="row justify-center q-pa-lg">
        <q-spinner-dots color="primary" size="40px" />
      </div>

      <div v-else-if="chats.length === 0" class="text-grey-6">
        No chats yet. Follow someone or join a group.
      </div>

      <div v-else class="chat-layout row q-col-gutter-md">
        <q-card flat bordered class="chat-list col-12 col-md-4">
          <q-list separator>
            <q-item
              v-for="chat in chats"
              :key="chatKey(chat)"
              clickable
              :active="selectedKey === chatKey(chat)"
              @click="openChat(chat)"
            >
              <q-item-section avatar>
                <user-avatar v-if="chat.peer" :user="chat.peer" />
                <q-avatar v-else color="primary" text-color="white" icon="groups" />
              </q-item-section>
              <q-item-section>
                <q-item-label>{{ chatName(chat) }}</q-item-label>
                <q-item-label caption>{{ lastSeen(chat) }}</q-item-label>
              </q-item-section>
              <q-item-section v-if="chat.unread > 0" side>
                <q-badge color="negative">{{ chat.unread }}</q-badge>
              </q-item-section>
            </q-item>
          </q-list>
        </q-card>

        <div class="col-12 col-md-8 chat-panel">
          <q-card v-if="selected" flat bordered class="fit column">
            <q-card-section class="row items-center q-py-sm">
              <div class="text-subtitle1 col">{{ chatName(selected) }}</div>
              <q-btn flat round dense icon="close" aria-label="Close chat" @click="selected = null" />
            </q-card-section>
            <q-card-section class="col q-pa-none">
              <chat-box
                :key="selectedKey"
                :peer-id="selected.peer ? selected.peer.id : null"
                :group-id="selected.group ? selected.group.id : null"
              />
            </q-card-section>
          </q-card>
          <q-card v-else flat bordered class="fit column justify-center items-center text-grey-6">
            <div>Choose a chat.</div>
          </q-card>
        </div>
      </div>
    </div>
  </q-page>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { date } from 'quasar'
import { api, wsOn } from '@/api.js'
import ChatBox from '@/components/ChatBox.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { useSessionStore } from '@/stores/session.js'

const session = useSessionStore()
const chats = ref([])
const loading = ref(true)
const selected = ref(null)
let offs = []

const selectedKey = computed(() => selected.value ? chatKey(selected.value) : '')

function chatKey (chat) {
  return chat.group ? `group:${chat.group.id}` : `user:${chat.peer.id}`
}

function chatName (chat) {
  if (chat.group) return chat.group.title
  const name = `${chat.peer.first_name} ${chat.peer.last_name}`.trim()
  return chat.peer.nickname ? `${name} (@${chat.peer.nickname})` : name
}

function lastSeen (chat) {
  if (!chat.last_message_at) return 'No messages yet'
  return date.formatDate(chat.last_message_at, 'D MMM, HH:mm')
}

function openChat (chat) {
  selected.value = chat
}

async function loadChats () {
  const res = await api.get('/api/chats')
  loading.value = false
  if (!res.ok) return

  chats.value = res.data
  session.unreadChats = res.data.reduce((total, chat) => total + chat.unread, 0)

  if (!selected.value) return
  const key = chatKey(selected.value)
  const current = res.data.find((chat) => chatKey(chat) === key)
  selected.value = current || null
}

onMounted(() => {
  loadChats()
  offs = [
    wsOn('chat.message', loadChats),
    wsOn('chat.deleted', loadChats),
    wsOn('chat.read', loadChats),
    wsOn('socket.open', loadChats),
  ]
})

onUnmounted(() => {
  offs.forEach((off) => off())
  offs = []
})
</script>

<style scoped>
.chat-page {
  max-width: 1100px;
}

.chat-layout {
  min-height: 420px;
}

.chat-list {
  max-height: calc(100vh - 190px);
  overflow-y: auto;
}

.chat-panel {
  height: calc(100vh - 190px);
  min-height: 420px;
}

.chat-panel :deep(.q-card) {
  height: 100%;
}

.chat-panel :deep(.q-card__section.col) {
  min-height: 0;
}
</style>
