<!-- PWAInstallPrompt.vue -->
<template>
  <div class="pwa-prompt" v-if="shown">
    Add app to home screen?

    <button @click="installPWA">
      Install!
    </button>

    <button @click="dismissPrompt">
      No, thanks
    </button>
  </div>
</template>

<script>
export default {
  data: () => ({
    shown: false,
    installEvent: null,
  }),

  beforeMount() {
    window.addEventListener('beforeinstallprompt', this.onBeforeInstallPrompt)
  },

  beforeUnmount() {
    window.removeEventListener('beforeinstallprompt', this.onBeforeInstallPrompt)
  },

  methods: {
    onBeforeInstallPrompt(e) {
      e.preventDefault()
      this.installEvent = e
      this.shown = true
    },

    dismissPrompt() {
      this.shown = false
    },

    installPWA() {
      this.installEvent.prompt()
      // the answer is either way, the prompt is dismissed once it arrives
      this.installEvent.userChoice.then(() => this.dismissPrompt())
    },
  }
}
</script>

<style>
.pwa-prompt {
  position: fixed;
  padding: 16px 0px;
  margin-bottom: 20px;
  left: 0;
  bottom: 0;
  width: 100%;
  text-align: center;
  background-color: var(--base-color-light);
  -webkit-transition: background 1s;
  transition: background 1s;
  box-shadow: rgba(60, 64, 67, 0.3) 0px 1px 2px 0px, rgba(60, 64, 67, 0.15) 0px 2px 6px 2px;
}
</style>
