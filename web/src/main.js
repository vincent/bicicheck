import { mount } from 'svelte'
import './app.css'
import App from './App.svelte'
import { flushOutbox } from './lib/reports.js'

// Deliver reports that couldn't be sent earlier.
flushOutbox()
addEventListener('online', () => flushOutbox())

// Register early so the app is installable, not only after push opt-in.
if ('serviceWorker' in navigator) addEventListener('load', () => navigator.serviceWorker.register('/sw.js').catch(() => {}))

export default mount(App, { target: document.getElementById('app') })
