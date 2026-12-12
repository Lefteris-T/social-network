// Shared HTTP and WebSocket clients keep transport errors consistent for every page.

import { Notify } from 'quasar'

const SESSION_ENDED = 4001
const handlers = new Map()

let socket = null
let reconnectTimer = null
let reconnectAttempts = 0
let connectionWanted = false

// The pages a logged-out user may open (#7). A 401 there is expected.
function loginPageOpen () {
  return ['/login', '/register'].includes(window.location.pathname)
}

function openLoginPage () {
  if (!loginPageOpen()) {
    // A full navigation creates a fresh Pinia instance and clears private state.
    window.location.replace('/login')
  }
}

function showError (message) {
  Notify.create({
    type: 'negative',
    message,
  })
}

function result (ok, status, data, message = '', fields = {}) {
  return { ok, status, data, message, fields }
}

async function request (method, path, body) {
  const options = {
    method,
    credentials: 'same-origin',
    headers: { Accept: 'application/json' },
  }

  if (body instanceof FormData) {
    options.body = body
  } else if (body !== undefined) {
    options.headers['Content-Type'] = 'application/json'
    options.body = JSON.stringify(body)
  }

  let response
  try {
    response = await fetch(path, options)
  } catch {
    const message = 'Cannot reach the server.'
    showError(message)
    return result(false, 0, null, message)
  }

  let data = null
  if (response.status !== 204) {
    data = await response.json().catch(() => null)
  }

  if (response.ok) {
    return result(true, response.status, data)
  }

  const proxyUnavailable = [502, 503, 504].includes(response.status)
  const message = proxyUnavailable
    ? 'Cannot reach the server.'
    : typeof data?.error === 'string'
      ? data.error
      : `Request failed (${response.status}).`
  const fields = data?.fields && typeof data.fields === 'object' ? data.fields : {}
  const failed = result(false, response.status, data, message, fields)

  if (response.status === 401) {
    openLoginPage()
    return failed
  }

  // Form pages render field errors beside their inputs; all other errors use Notify.
  if (Object.keys(fields).length === 0) {
    showError(message)
  }

  return failed
}

export const api = {
  get: (path) => request('GET', path),
  post: (path, body) => request('POST', path, body),
  put: (path, body) => request('PUT', path, body),
  del: (path, body) => request('DELETE', path, body),
}

/** Subscribe to one WebSocket message type. The returned function unsubscribes it. */
export function wsOn (type, fn) {
  if (!handlers.has(type)) {
    handlers.set(type, new Set())
  }

  handlers.get(type).add(fn)

  return () => {
    const typeHandlers = handlers.get(type)
    typeHandlers?.delete(fn)
    if (typeHandlers?.size === 0) {
      handlers.delete(type)
    }
  }
}

/** Send an event only while the shared socket is open. */
export function wsSend (type, data) {
  if (socket?.readyState !== WebSocket.OPEN) {
    return false
  }

  socket.send(JSON.stringify({ type, data }))
  return true
}

/** Open the shared socket after login. Repeated calls do not create extra sockets. */
export function wsConnect () {
  connectionWanted = true

  if (!socket) {
    reconnectAttempts = 0
    openSocket()
  }
}

/** Close the socket deliberately and cancel every pending reconnect. */
export function wsClose () {
  connectionWanted = false
  window.clearTimeout(reconnectTimer)
  reconnectTimer = null

  if (socket) {
    const currentSocket = socket
    socket = null
    currentSocket.onclose = null
    currentSocket.close(1000, 'client closed')
  }
}

function openSocket () {
  const scheme = window.location.protocol === 'https:' ? 'wss' : 'ws'
  const currentSocket = new WebSocket(`${scheme}://${window.location.host}/ws`)
  socket = currentSocket

  currentSocket.onopen = () => {
    reconnectAttempts = 0
    // A local event, not a server message: pages reload what they missed.
    dispatchLocal('socket.open', {})
  }

  currentSocket.onmessage = (event) => {
    let envelope
    try {
      envelope = JSON.parse(event.data)
    } catch {
      return
    }

    if (!envelope || typeof envelope.type !== 'string') {
      return
    }

    const data = envelope.data ?? {}
    if (envelope.type === 'error') {
      const message = typeof data === 'string'
        ? data
        : data.message || data.error || 'Something went wrong.'
      showError(message)
    }

    dispatchLocal(envelope.type, data)
  }

  currentSocket.onclose = (event) => {
    if (socket !== currentSocket) {
      return
    }

    socket = null

    if (!connectionWanted) {
      return
    }

    if (event.code === SESSION_ENDED) {
      connectionWanted = false
      openLoginPage()
      return
    }

    scheduleReconnect()
  }
}

// Run the browser listeners of one type. The server never sends socket.open;
// openSocket emits it so pages can reload after a reconnect.
function dispatchLocal (type, data) {
  for (const fn of handlers.get(type) ?? []) {
    try {
      fn(data)
    } catch (error) {
      console.error(`WebSocket handler for ${type} failed`, error)
    }
  }
}

function scheduleReconnect () {
  window.clearTimeout(reconnectTimer)

  const delay = Math.min(15000, 500 * (2 ** reconnectAttempts))
  reconnectAttempts += 1

  reconnectTimer = window.setTimeout(() => {
    reconnectTimer = null
    if (connectionWanted && !socket) {
      openSocket()
    }
  }, delay)
}
