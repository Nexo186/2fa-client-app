<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { AccountService, type AccountView } from '../../bindings/github.com/Nexo186/2fa-client-app'

const accounts = ref<AccountView[]>([])
const name = ref('')
const secret = ref('')
const error = ref('')
// Kept separate from `error` (form feedback) so a recovered load clears
// its own message without wiping a form error within the same second.
const loadError = ref('')
const busy = ref(false)
const copiedId = ref('')

let pollTimer: ReturnType<typeof setInterval> | undefined
let copyTimer: ReturnType<typeof setTimeout> | undefined
let loadSeq = 0

function messageOf(e: unknown): string {
  if (typeof e === 'string') return e
  if (e instanceof Error) return e.message
  return String(e)
}

// Ask Go for the accounts and their current codes. Runs every second so the
// codes and the countdown stay fresh.
async function load() {
  const mySeq = ++loadSeq
  try {
    const list = await AccountService.List()
    if (mySeq !== loadSeq) return
    accounts.value = list ?? []
    loadError.value = ''
  } catch (e) {
    if (accounts.value.length === 0) {
      loadError.value = 'Could not load accounts: ' + messageOf(e)
    }
  }
}

async function add() {
  if (busy.value) return
  error.value = ''
  if (!secret.value.trim()) {
    error.value = 'Type a secret key first.'
    return
  }
  busy.value = true
  try {
    await AccountService.Add(name.value, secret.value)
    name.value = ''
    secret.value = ''
    await load()
  } catch (e) {
    error.value = messageOf(e)
  } finally {
    busy.value = false
  }
}

async function remove(account: AccountView) {
  error.value = ''
  if (!window.confirm(`Delete "${account.name}"? Its secret will be removed from this app.`)) {
    return
  }
  try {
    await AccountService.Delete(account.id)
    await load()
  } catch (e) {
    error.value = messageOf(e)
  }
}

async function copy(account: AccountView) {
  if (!account.code) return
  const text = account.code
  let ok = false
  try {
    await navigator.clipboard.writeText(text)
    ok = true
  } catch {
    // Fallback for webviews where the clipboard API is not ready.
    const el = document.createElement('textarea')
    el.value = text
    el.style.position = 'fixed'
    el.style.opacity = '0'
    document.body.appendChild(el)
    el.select()
    try {
      ok = document.execCommand('copy')
    } catch {
      ok = false
    }
    el.remove()
  }
  if (!ok) {
    error.value = 'Could not copy the code.'
    return
  }
  copiedId.value = account.id
  clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copiedId.value = ''
  }, 1500)
}

function formatCode(code: string): string {
  return code.length === 6 ? code.slice(0, 3) + ' ' + code.slice(3) : code
}

function barWidth(account: AccountView): string {
  const pct = Math.max(0, Math.min(100, (account.secondsLeft / 30) * 100))
  return pct + '%'
}

onMounted(() => {
  load()
  pollTimer = setInterval(load, 1000)
})

onUnmounted(() => {
  clearInterval(pollTimer)
  clearTimeout(copyTimer)
})
</script>

<template>
  <main class="vault">
    <header class="vault-head">
      <h1 class="vault-title"><span class="vault-accent">2FA</span> Client</h1>
      <p class="vault-sub">Your two-factor codes. They change every 30 seconds.</p>
    </header>

    <form class="add-form" @submit.prevent="add">
      <input
        v-model="name"
        class="field"
        id="account-name"
        type="text"
        maxlength="100"
        placeholder="Account name (for example: GitHub)"
        autocomplete="off"
        aria-label="Account name"
      />
      <div class="secret-row">
        <input
          v-model="secret"
          class="field"
          id="account-secret"
          type="password"
          maxlength="512"
          placeholder="Secret key (Base32)"
          autocomplete="off"
          spellcheck="false"
          aria-label="Secret key"
        />
        <button class="btn" type="submit" :disabled="busy">Add</button>
      </div>
    </form>

    <p v-if="loadError || error" class="error" role="alert">{{ loadError || error }}</p>

    <section class="accounts" aria-label="Accounts">
      <p v-if="accounts.length === 0 && !loadError && !error" class="empty">
        No accounts yet. Add one above.
      </p>

      <article v-for="account in accounts" :key="account.id" class="card">
        <div class="card-top">
          <div class="card-main">
            <div class="card-name">{{ account.name }}</div>
            <div v-if="account.error" class="card-error">{{ account.error }}</div>
            <div v-else class="card-code">{{ formatCode(account.code) }}</div>
          </div>
          <div class="card-timer" aria-hidden="true">
            <span class="timer-num" :class="{ low: account.secondsLeft <= 5 }">
              {{ account.secondsLeft }}s
            </span>
            <div class="timer-bar">
              <div
                class="timer-fill"
                :class="{ low: account.secondsLeft <= 5 }"
                :style="{ width: barWidth(account) }"
              ></div>
            </div>
          </div>
        </div>
        <div class="card-bottom">
          <button class="chip" type="button" :disabled="!account.code" @click="copy(account)">
            {{ copiedId === account.id ? 'Copied' : 'Copy code' }}
          </button>
          <button class="chip danger" type="button" @click="remove(account)">Delete</button>
        </div>
      </article>
    </section>
  </main>
</template>
