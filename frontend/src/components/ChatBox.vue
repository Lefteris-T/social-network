<template>
  <div class="chat-box column">
    <div ref="scrollArea" class="chat-messages col scroll">
      <q-infinite-scroll
        :key="chatKey"
        ref="infiniteRef"
        :reverse="true"
        :offset="120"
        @load="load"
      >
        <div v-for="message in messages" :key="message.id" class="chat-message">
          <q-chat-message
            :sent="isMine(message)"
            :name="messageName(message)"
            :avatar="messageAvatar(message)"
            :stamp="messageStamp(message)"
            :bg-color="isMine(message) ? 'primary' : 'grey-8'"
            text-color="white"
          >
            <div class="chat-text">{{ message.body }}</div>
          </q-chat-message>

          <div v-if="isMine(message)" class="chat-message-actions">
            <q-btn flat round dense size="sm" icon="more_vert" aria-label="Message actions">
              <q-menu auto-close>
                <q-list dense>
                  <q-item clickable @click="openEdit(message)">
                    <q-item-section>Edit</q-item-section>
                  </q-item>
                  <q-item clickable @click="confirmDelete(message)">
                    <q-item-section class="text-negative">Delete</q-item-section>
                  </q-item>
                </q-list>
              </q-menu>
            </q-btn>
          </div>
        </div>

        <div v-if="typingName" class="typing-indicator text-grey-5">
          {{ typingName }} is typing…
        </div>
        <div v-if="finished && messages.length === 0" class="text-grey-6 text-center q-pa-md">
          No messages yet.
        </div>

        <template #loading>
          <div class="row justify-center q-my-sm">
            <q-spinner-dots color="primary" size="28px" />
          </div>
        </template>
      </q-infinite-scroll>
    </div>

    <div class="chat-compose row items-end q-col-gutter-sm q-pt-sm">
      <q-input
        ref="inputRef"
        v-model="draft"
        class="col"
        type="textarea"
        autogrow
        outlined
        dense
        maxlength="2000"
        placeholder="Write a message…"
        @keydown.enter.exact.prevent="send"
        @update:model-value="typingChanged"
      />
      <q-btn round flat icon="sentiment_satisfied_alt" aria-label="Emoji">
        <q-menu>
          <div class="emoji-grid">
            <q-btn
              v-for="emoji in emojis"
              :key="emoji"
              flat
              :label="emoji"
              v-close-popup
              @click="addEmoji(emoji)"
            />
          </div>
        </q-menu>
      </q-btn>
      <q-btn
        round
        color="primary"
        icon="send"
        aria-label="Send"
        :disable="!draft.trim() || sending"
        @click="send"
      />
    </div>

    <q-dialog v-model="editOpen" no-backdrop-dismiss>
      <q-card class="chat-dialog">
        <q-card-section><div class="text-h6">Edit message</div></q-card-section>
        <q-card-section>
          <q-input v-model="editBody" type="textarea" autogrow maxlength="2000" />
        </q-card-section>
        <q-card-actions align="right">
          <q-btn flat label="Cancel" v-close-popup />
          <q-btn
            color="primary"
            label="Save"
            :loading="editBusy"
            :disable="!editBody.trim()"
            @click="saveEdit"
          />
        </q-card-actions>
      </q-card>
    </q-dialog>
  </div>
</template>

<script setup>
// One conversation: private (peerId) or group (groupId).
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { date, debounce, Dialog, Notify, throttle } from 'quasar'
import { api, wsConnect, wsOn, wsSend } from '@/api.js'
import { useSessionStore } from '@/stores/session.js'

const props = defineProps({
  peerId: { type: Number, default: null },
  groupId: { type: Number, default: null },
})

const session = useSessionStore()
const messages = ref([])
const finished = ref(false)
const draft = ref('')
const sending = ref(false)
const scrollArea = ref(null)
const infiniteRef = ref(null)
const inputRef = ref(null)

const isGroup = computed(() => props.groupId !== null)
const isPrivate = computed(() => props.peerId !== null)
const chatKey = computed(() => isGroup.value ? `group:${props.groupId}` : `user:${props.peerId}`)
const historyURL = computed(() => isGroup.value
  ? `/api/chats/groups/${props.groupId}/messages`
  : `/api/chats/users/${props.peerId}/messages`)
const readURL = computed(() => isGroup.value
  ? `/api/chats/groups/${props.groupId}/read`
  : `/api/chats/users/${props.peerId}/read`)

const emojis = ['😀', '😂', '❤️', '👍', '🎉', '😢', '😮', '🔥', '🙏', '👏', '😎', '🤔']
const editOpen = ref(false)
const editBusy = ref(false)
const editBody = ref('')
const editMessage = ref(null)
const typingName = ref('')
let typingTimer = null
let offs = []

const myID = computed(() => Number(session.user?.id || 0))

function isMine (message) {
  return Number(message.sender?.id) === myID.value
}

function belongsHere (message) {
  if (isGroup.value) {
    return Number(message.group_id) === Number(props.groupId)
  }
  if (message.group_id !== null && message.group_id !== undefined) return false
  const recipient = Number(message.recipient_id)
  const sender = Number(message.sender?.id)
  return (sender === Number(props.peerId) && recipient === myID.value) ||
    (sender === myID.value && recipient === Number(props.peerId))
}

function deletedBelongsHere (message) {
  if (isGroup.value) {
    return Number(message.group_id) === Number(props.groupId)
  }
  const recipient = Number(message.recipient_id)
  const sender = Number(message.sender_id ?? message.sender?.id)
  return (sender === Number(props.peerId) && recipient === myID.value) ||
    (sender === myID.value && recipient === Number(props.peerId))
}

function fullName (user) {
  return `${user?.first_name || ''} ${user?.last_name || ''}`.trim() || '?'
}

function messageName (message) {
  return isGroup.value && !isMine(message) ? fullName(message.sender) : undefined
}

function messageAvatar (message) {
  if (isMine(message) || !message.sender?.avatar) return undefined
  return `/api/images/${encodeURIComponent(message.sender.avatar)}`
}

function messageStamp (message) {
  const stamp = date.formatDate(message.created_at, 'D MMM, HH:mm')
  return message.edited_at ? `${stamp} · edited` : stamp
}

function nearBottom () {
  const el = scrollArea.value
  return !el || el.scrollHeight - el.scrollTop - el.clientHeight < 80
}

async function scrollToBottom () {
  await nextTick()
  const el = scrollArea.value
  if (el) el.scrollTop = el.scrollHeight
}

async function load (index, done) {
  const url = historyURL.value
  const oldest = messages.value[0]
  const res = await api.get(oldest ? `${url}?before=${oldest.id}` : url)
  if (url !== historyURL.value) {
    done(true)
    return
  }
  if (!res.ok) {
    done(true)
    return
  }

  const page = res.data.slice().reverse()
  if (oldest) {
    messages.value.unshift(...page)
  } else {
    messages.value = page
  }
  finished.value = res.data.length < 10
  done(finished.value)
  if (!oldest) {
    await scrollToBottom()
    markRead()
  }
}

async function markRead () {
  await api.post(readURL.value)
}

// After a reconnect, load the history again so nothing sent while offline is lost.
async function reloadHistory () {
  messages.value = []
  finished.value = false
  typingName.value = ''
  await nextTick()
  infiniteRef.value?.setIndex(0)
  infiniteRef.value?.resume()
  infiniteRef.value?.trigger()
  markRead()
}

function addMessage (message) {
  if (!belongsHere(message) || messages.value.some((item) => item.id === message.id)) return
  const stick = nearBottom() || isMine(message)
  messages.value.push(message)
  if (stick) scrollToBottom()
  markRead()
}

function replaceMessage (message) {
  if (!belongsHere(message)) return
  const index = messages.value.findIndex((item) => item.id === message.id)
  if (index !== -1) messages.value[index] = message
}

function removeMessage (message) {
  if (!deletedBelongsHere(message)) return
  messages.value = messages.value.filter((item) => item.id !== message.id)
}

function clearTypingTimer () {
  if (typingTimer) {
    clearTimeout(typingTimer)
    typingTimer = null
  }
}

function onTyping (data) {
  if (!isPrivate.value || Number(data.from) !== Number(props.peerId)) return
  clearTypingTimer()
  if (!data.active) {
    typingName.value = ''
    return
  }
  typingName.value = data.nickname || 'Someone'
  typingTimer = setTimeout(() => {
    typingName.value = ''
    typingTimer = null
  }, 5000)
}

async function send () {
  const content = draft.value.trim()
  if (!content || sending.value) return
  const payload = isGroup.value
    ? { group_id: props.groupId, content }
    : { to: props.peerId, content }

  let sent = wsSend('chat.send', payload)
  if (!sent) {
    // The tab may have loaded just before the socket opened.
    sending.value = true
    wsConnect()
    for (let attempt = 0; attempt < 10 && !sent; attempt += 1) {
      await new Promise((resolve) => setTimeout(resolve, 200))
      sent = wsSend('chat.send', payload)
    }
    sending.value = false
  }

  if (!sent) {
    Notify.create({ type: 'negative', message: 'Not connected. Try again.' })
    return
  }
  draft.value = ''
  if (isPrivate.value) {
    typingStopped.cancel()
    typingOff()
  }
}

function addEmoji (emoji) {
  draft.value += emoji
  inputRef.value?.focus()
}

function typingOn () {
  wsSend('typing', { to: props.peerId, active: true })
}

function typingOff () {
  wsSend('typing', { to: props.peerId, active: false })
}

const typingStarted = throttle(typingOn, 2000, true)
const typingStopped = debounce(typingOff, 1500)

function typingChanged (value) {
  if (!isPrivate.value) return
  if (!value.trim()) {
    typingStopped()
    return
  }
  typingStarted()
  typingStopped()
}

function openEdit (message) {
  editMessage.value = message
  editBody.value = message.body
  editOpen.value = true
}

async function saveEdit () {
  if (!editMessage.value) return
  editBusy.value = true
  const res = await api.put(`/api/messages/${editMessage.value.id}`, { content: editBody.value })
  editBusy.value = false
  if (!res.ok) return
  replaceMessage(res.data)
  editOpen.value = false
}

function confirmDelete (message) {
  Dialog.create({
    title: 'Are you sure?',
    message: 'Delete this message?',
    cancel: true,
    noBackdropDismiss: true,
  }).onOk(async () => {
    const res = await api.del(`/api/messages/${message.id}`)
    if (res.ok) removeMessage(message)
  })
}

watch(chatKey, async () => {
  messages.value = []
  finished.value = false
  draft.value = ''
  typingName.value = ''
  clearTypingTimer()
  typingStarted.cancel()
  typingStopped.cancel()
  await nextTick()
  infiniteRef.value?.trigger()
  markRead()
})

onMounted(() => {
  offs = [
    wsOn('chat.message', addMessage),
    wsOn('chat.updated', replaceMessage),
    wsOn('chat.deleted', removeMessage),
    wsOn('typing', onTyping),
    wsOn('socket.open', reloadHistory),
  ]
  nextTick(() => infiniteRef.value?.trigger())
  markRead()
})

onUnmounted(() => {
  offs.forEach((off) => off())
  offs = []
  clearTypingTimer()
  typingStarted.cancel()
  typingStopped.cancel()
  if (isPrivate.value) wsSend('typing', { to: props.peerId, active: false })
})
</script>

<style scoped>
.chat-box {
  height: 100%;
  min-height: 0;
}

.chat-messages {
  min-height: 0;
  overflow-y: auto;
  padding: 8px;
}

.chat-message {
  position: relative;
}

.chat-text {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.chat-message-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: -8px;
  padding-right: 4px;
}

.typing-indicator {
  font-size: 0.85rem;
  padding: 4px 8px 0;
}

.chat-compose {
  border-top: 1px solid var(--q-separator-color);
}

.emoji-grid {
  display: grid;
  grid-template-columns: repeat(6, 40px);
  padding: 6px;
}

.chat-dialog {
  width: 100%;
  max-width: 520px;
}
</style>
