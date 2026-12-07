<template>
  <q-layout view="hHh lpR fFf">
    <q-page-container>
      <q-page class="flex flex-center q-pa-md">
        <q-card class="auth-card" flat bordered>
          <q-card-section>
            <div class="text-h5">{{ isRegister ? 'Create an account' : 'Log in' }}</div>
          </q-card-section>

          <q-card-section>
            <q-banner v-if="githubError" dense rounded class="bg-negative text-white q-mb-md">
              {{ githubError }}
            </q-banner>

            <!-- Login -->
            <q-form v-if="!isRegister" class="q-gutter-md" novalidate @submit="submitLogin">
              <q-input
                v-model="login.email"
                type="email"
                label="Email"
                autocomplete="email"
                outlined
                :rules="[required, validEmail]"
                :error="!!errors.email"
                :error-message="errors.email"
                @update:model-value="clearError('email')"
              />
              <q-input
                v-model="login.password"
                type="password"
                label="Password"
                autocomplete="current-password"
                outlined
                :rules="[required]"
                :error="!!errors.password"
                :error-message="errors.password"
                @update:model-value="clearError('password')"
              />

              <div v-if="loginError" class="text-negative">{{ loginError }}</div>

              <q-btn
                type="submit"
                color="primary"
                label="Log in"
                class="full-width"
                :loading="busy"
                :disable="busy"
              />

              <q-separator />

              <q-btn
                outline
                no-caps
                icon="login"
                label="Login with GitHub"
                class="full-width"
                :loading="githubBusy"
                :disable="busy || githubBusy"
                @click="loginWithGithub"
              />
            </q-form>

            <!-- Register -->
            <q-form v-else class="q-gutter-md" novalidate @submit="submitRegister">
              <q-input
                v-model="form.email"
                type="email"
                label="Email *"
                autocomplete="email"
                outlined
                :readonly="!!githubEmail"
                :hint="githubEmail ? 'From GitHub' : undefined"
                :rules="[required, validEmail]"
                :error="!!errors.email"
                :error-message="errors.email"
                @update:model-value="clearError('email')"
              />
              <q-input
                v-model="form.password"
                type="password"
                label="Password *"
                hint="At least 8 characters"
                autocomplete="new-password"
                outlined
                :rules="[required]"
                :error="!!errors.password"
                :error-message="errors.password"
                @update:model-value="clearError('password')"
              />
              <q-input
                v-model="form.first_name"
                label="First name *"
                autocomplete="given-name"
                outlined
                maxlength="50"
                :rules="[required]"
                :error="!!errors.first_name"
                :error-message="errors.first_name"
                @update:model-value="clearError('first_name')"
              />
              <q-input
                v-model="form.last_name"
                label="Last name *"
                autocomplete="family-name"
                outlined
                maxlength="50"
                :rules="[required]"
                :error="!!errors.last_name"
                :error-message="errors.last_name"
                @update:model-value="clearError('last_name')"
              />
              <q-input
                v-model="form.date_of_birth"
                type="date"
                label="Date of birth *"
                stack-label
                outlined
                :max="today"
                :rules="[required]"
                :error="!!errors.date_of_birth"
                :error-message="errors.date_of_birth"
                @update:model-value="clearError('date_of_birth')"
              />
              <q-file
                v-model="form.avatar"
                label="Avatar (optional)"
                accept="image/jpeg,image/png,image/gif"
                outlined
                clearable
                :error="!!errors.avatar"
                :error-message="errors.avatar"
                @update:model-value="clearError('avatar')"
              >
                <template #prepend>
                  <q-icon name="image" />
                </template>
              </q-file>
              <q-input
                v-model="form.nickname"
                label="Nickname (optional)"
                outlined
                maxlength="30"
                :error="!!errors.nickname"
                :error-message="errors.nickname"
                @update:model-value="clearError('nickname')"
              />
              <q-input
                v-model="form.about_me"
                type="textarea"
                label="About me (optional)"
                outlined
                autogrow
                maxlength="500"
                counter
                :error="!!errors.about_me"
                :error-message="errors.about_me"
                @update:model-value="clearError('about_me')"
              />

              <div>
                <div class="text-subtitle2">Profile *</div>
                <q-option-group
                  v-model="form.is_public"
                  :options="privacyOptions"
                  type="radio"
                  inline
                  @update:model-value="clearError('is_public')"
                />
                <div v-if="errors.is_public" class="text-negative text-caption">
                  {{ errors.is_public }}
                </div>
              </div>

              <q-btn
                type="submit"
                color="primary"
                label="Register"
                class="full-width"
                :loading="busy"
                :disable="busy"
              />
            </q-form>
          </q-card-section>

          <q-card-section class="text-center">
            <router-link v-if="isRegister" to="/login" class="text-blue-5">Already have an account? Log in</router-link>
            <router-link v-else to="/register" class="text-blue-5">No account yet? Register</router-link>
          </q-card-section>
        </q-card>
      </q-page>
    </q-page-container>
  </q-layout>
</template>

<script setup>
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Notify } from 'quasar'
import { api } from '@/api.js'
import { useSessionStore } from '@/stores/session.js'

const route = useRoute()
const router = useRouter()
const session = useSessionStore()

const isRegister = computed(() => route.path === '/register')

// Bonus: GitHub login. The server redirects back with ?error= or ?email=.
const GITHUB_ERRORS = {
  github: 'GitHub login failed or was cancelled.',
  email: 'Your GitHub account has no verified primary email.',
  link: 'This email already has an account. Log in with your password once to connect GitHub.',
}
const githubError = computed(() => GITHUB_ERRORS[route.query.error] || '')
const githubEmail = computed(() => (isRegister.value && typeof route.query.email === 'string' ? route.query.email : ''))
const githubBusy = ref(false)
const today = new Date().toISOString().slice(0, 10)

const privacyOptions = [
  { label: 'Public', value: true },
  { label: 'Private', value: false },
]

const login = reactive({ email: '', password: '' })
const form = reactive({
  email: '',
  password: '',
  first_name: '',
  last_name: '',
  date_of_birth: '',
  avatar: null,
  nickname: '',
  about_me: '',
  is_public: null, // none selected at first
})

// errors holds the server's fields messages, one per box.
const errors = ref({})
const loginError = ref('')
const busy = ref(false)

// Switching between /login and /register starts clean.
watch(isRegister, () => {
  errors.value = {}
  loginError.value = ''
})

// Fill the register form from GitHub. The email is locked: the server links
// GitHub only when the email is the one of sn_oauth. The names are only
// suggestions, and stay editable.
watch(githubEmail, (email) => {
  if (!email) {
    return
  }
  form.email = email
  for (const key of ['first_name', 'last_name', 'nickname']) {
    const value = route.query[key]
    if (typeof value === 'string' && form[key] === '') {
      form[key] = value
    }
  }
}, { immediate: true })

// After ?error=link, fill the login email: one login with the password links GitHub.
watch(() => route.query.email, (email) => {
  if (!isRegister.value && typeof email === 'string' && login.email === '') {
    login.email = email
  }
}, { immediate: true })

/**
 * Check first that GitHub login is set up: with redirect 'manual', fetch does not
 * follow the redirect to GitHub. A 404 means no .env values; else open the real page.
 */
async function loginWithGithub () {
  githubBusy.value = true
  try {
    const res = await fetch('/api/auth/github', { redirect: 'manual', credentials: 'same-origin' })
    if (res.type === 'opaqueredirect') {
      window.location.assign('/api/auth/github')
      return
    }
    const data = await res.json().catch(() => null)
    Notify.create({ type: 'negative', message: data?.error || 'GitHub login is not available.' })
  } catch {
    Notify.create({ type: 'negative', message: 'Cannot reach the server.' })
  }
  githubBusy.value = false
}

function required (value) {
  return (value !== null && String(value).trim() !== '') || 'Required.'
}

// The same rule as checkEmail in auth.go: one @, text on both sides, no spaces.
function validEmail (value) {
  const email = String(value ?? '').trim()
  const at = email.indexOf('@')
  const ok = at > 0 && at === email.lastIndexOf('@') && at < email.length - 1 && !/\s/.test(email)
  return ok || 'Enter a valid email.'
}

// Back from GitHub can restore this page from the browser cache, still loading.
function resetGithubBusy (event) {
  if (event.persisted) githubBusy.value = false
}
onMounted(() => window.addEventListener('pageshow', resetGithubBusy))
onUnmounted(() => window.removeEventListener('pageshow', resetGithubBusy))

function clearError (field) {
  if (errors.value[field]) {
    errors.value = { ...errors.value, [field]: '' }
  }
}

async function finish () {
  await session.load()
  router.push('/')
}

async function submitLogin () {
  busy.value = true
  errors.value = {}
  loginError.value = ''

  const res = await api.post('/api/login', { email: login.email, password: login.password })
  busy.value = false

  if (res.ok) {
    await finish()
  } else if (res.status === 401) {
    loginError.value = res.message
  } else {
    errors.value = res.fields
  }
}

async function submitRegister () {
  if (form.is_public === null) {
    errors.value = { ...errors.value, is_public: 'Choose public or private.' }
    return
  }

  busy.value = true
  errors.value = {}

  const body = new FormData()
  for (const key of ['email', 'password', 'first_name', 'last_name', 'date_of_birth', 'nickname', 'about_me']) {
    body.append(key, form[key])
  }
  body.append('is_public', String(form.is_public))
  if (form.avatar) {
    body.append('avatar', form.avatar)
  }

  const res = await api.post('/api/register', body)
  busy.value = false

  if (res.ok) {
    await finish()
  } else {
    errors.value = res.fields
  }
}
</script>

<style scoped>
.auth-card {
  width: 100%;
  max-width: 440px;
}

/* A lighter red for error text on the dark card (WCAG AA, 5.6:1). */
.auth-card .q-form {
  --q-negative: #e57373;
}
</style>
