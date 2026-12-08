<template>
  <div v-if="people.length === 0" class="text-grey-6">{{ emptyLabel }}</div>
  <q-list v-else separator>
    <q-item
      v-for="person in people"
      :key="person.id"
      clickable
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
</template>

<script setup>
defineProps({
  people: { type: Array, required: true },
  emptyLabel: { type: String, required: true },
})

function avatarURL (name) {
  return `/api/images/${encodeURIComponent(name)}`
}

function initials (person) {
  return `${person.first_name?.[0] || ''}${person.last_name?.[0] || ''}`.toUpperCase() || '?'
}
</script>
