import { mount } from 'svelte'
import './app.css'
import App from './App.svelte'
import { flushOutbox } from './lib/reports.js'

// Deliver reports that couldn't be sent earlier.
flushOutbox()
addEventListener('online', () => flushOutbox())

export default mount(App, { target: document.getElementById('app') })
