<template>
  <q-page padding>
    <div class="groups-page q-mx-auto">
      <div class="row items-center q-mb-md">
        <div class="text-h5 col">Groups</div>
        <q-btn color="primary" icon="add" label="Create group" no-caps @click="openCreate" />
      </div>

      <q-inner-loading :showing="loading" label="Loading groups..." />

      <div v-if="!loading && groups.length === 0" class="text-grey-6">
        No groups yet. Create the first one.
      </div>

      <q-card v-for="group in groups" :key="group.id" flat bordered class="q-mb-md">
        <q-card-section>
          <div class="row items-start q-col-gutter-md">
            <div class="col">
              <router-link :to="`/groups/${group.id}`" class="group-link text-h6 text-primary">
                {{ group.title }}
              </router-link>
              <div class="text-body2 q-mt-xs">{{ group.description }}</div>
              <div class="text-caption text-grey-6 q-mt-sm">
                By
                <router-link :to="`/profile/${group.creator.id}`" class="group-link text-grey-6">
                  {{ group.creator.first_name }} {{ group.creator.last_name }}
                </router-link>
                · {{ group.member_count }} {{ group.member_count === 1 ? 'member' : 'members' }}
              </div>
            </div>

            <div class="col-12 col-sm-auto q-gutter-sm">
              <q-btn
                v-if="group.my_status === 'member'"
                color="primary"
                label="Open"
                :to="`/groups/${group.id}`"
              />
              <template v-else-if="group.my_status === 'invited'">
                <q-btn
                  color="positive"
                  label="Accept"
                  :loading="busyId === group.id"
                  @click="answerInvitation(group, true)"
                />
                <q-btn
                  flat
                  color="negative"
                  label="Decline"
                  :disable="busyId === group.id"
                  @click="answerInvitation(group, false)"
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
                outline
                color="primary"
                label="Request to join"
                :loading="busyId === group.id"
                @click="join(group)"
              />
            </div>
          </div>
        </q-card-section>
      </q-card>
    </div>

    <q-dialog v-model="createOpen" no-backdrop-dismiss>
      <q-card class="group-dialog">
        <q-card-section><div class="text-h6">Create group</div></q-card-section>
        <q-card-section class="q-gutter-md">
          <q-input
            v-model="form.title"
            label="Title"
            maxlength="100"
            counter
            :error="Boolean(createFields.title)"
            :error-message="createFields.title"
          />
          <q-input
            v-model="form.description"
            type="textarea"
            label="Description"
            maxlength="500"
            counter
            :error="Boolean(createFields.description)"
            :error-message="createFields.description"
          />
        </q-card-section>
        <q-card-actions align="right">
          <q-btn flat label="Cancel" v-close-popup />
          <q-btn color="primary" label="Create" :loading="createBusy" @click="createGroup" />
        </q-card-actions>
      </q-card>
    </q-dialog>
  </q-page>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api.js'

const router = useRouter()
const groups = ref([])
const loading = ref(false)
const busyId = ref(0)
const createOpen = ref(false)
const createBusy = ref(false)
const createFields = ref({})
const form = reactive({ title: '', description: '' })

async function loadGroups () {
  loading.value = true
  const res = await api.get('/api/groups')
  if (res.ok) groups.value = res.data
  loading.value = false
}

async function answerInvitation (group, accept) {
  busyId.value = group.id
  const action = accept ? 'accept' : 'decline'
  const res = await api.post(`/api/groups/${group.id}/invitation/${action}`)
  if (res.ok) await loadGroups()
  busyId.value = 0
}

async function join (group) {
  busyId.value = group.id
  const res = await api.post(`/api/groups/${group.id}/join`)
  if (res.ok) await loadGroups()
  busyId.value = 0
}

function openCreate () {
  form.title = ''
  form.description = ''
  createFields.value = {}
  createOpen.value = true
}

async function createGroup () {
  createBusy.value = true
  createFields.value = {}
  const res = await api.post('/api/groups', {
    title: form.title,
    description: form.description,
  })
  if (res.ok) {
    createOpen.value = false
    createBusy.value = false
    router.push(`/groups/${res.data.id}`)
    return
  }
  createFields.value = res.fields
  createBusy.value = false
}

onMounted(loadGroups)
</script>

<style scoped>
.groups-page {
  max-width: 860px;
}

.group-link {
  text-decoration: none;
}

.group-dialog {
  width: 100%;
  max-width: 560px;
}
</style>
