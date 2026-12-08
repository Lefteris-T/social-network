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
        <!-- #12 notifications: bell -->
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
            <q-avatar color="primary" text-color="white">
              <img v-if="person.avatar" :src="avatarURL(person.avatar)" alt="">
              <span v-else>{{ initials(person) }}</span>
            </q-avatar>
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
import { ref, watch } from 'vue'
import { api } from '@/api.js'
import { useSessionStore } from '@/stores/session.js'

const leftDrawerOpen = ref(false)
const session = useSessionStore()
const people = ref([])

async function loadPeople () {
  if (!session.user) {
    people.value = []
    return
  }
  const res = await api.get('/api/users')
  people.value = res.ok ? res.data : []
}

watch(() => session.user, loadPeople, { immediate: true })

function toggleLeftDrawer () {
  leftDrawerOpen.value = !leftDrawerOpen.value
}

function avatarURL (name) {
  return `/api/images/${encodeURIComponent(name)}`
}

function initials (person) {
  return `${person.first_name?.[0] || ''}${person.last_name?.[0] || ''}`.toUpperCase() || '?'
}
</script>
