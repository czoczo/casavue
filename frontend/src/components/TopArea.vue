<template>
  <div id="top">
    <div id="topLogo">
    <TopLogo />
    </div>
    <div id="title">
      {{ config.customization.name }}
    </div>
    <div id="iconsTopRight">
      <!-- a button, so the keyboard reaches the settings and the dialog has a trigger
           to return the focus to -->
      <button id="openSettings" aria-label="Theme settings" @click="$emit('show-settings', true)">
        <font-awesome-icon icon="fa-solid fa-brush" />
      </button>
    </div>
  </div>
</template>

<script>
import TopLogo from './TopLogo.vue'
export default {
  components: {
    TopLogo,
  },
}
</script>

<style>
#top {
  z-index: 999;
  display: flex;
  background-color: var(--theme-color);
  height: 70px;
  align-items: stretch;
}

#topLogo {
  width: 90px;
}

#topLogo svg,
#topLogo img {
  max-height: 70px;
  padding: 10px 6px 8px 8px;
}

#top svg path {
  fill: var(--theme-color-contrast);
}

#title {
  padding-top: 16px;
  color: var(--theme-color-contrast);
  /* 'Archivo Black' used to be fetched from Google Fonts; the heading is kept heavy
     without a third party request blocking the first paint */
  font-weight: 900;
  font-size: 48px;
  width: 100%;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

#iconsTopRight {
  padding: 10px 10px 0px 0px;
  font-size: 1.4rem;
}

#openSettings {
  background: none;
  border: none;
  padding: 0;
  margin: 0;
  font: inherit;
  color: var(--theme-color-contrast);
  cursor: pointer;
}
@media (max-width: 900px) {
  #title {
    font-size: 32px;
    padding: 24px 0px 0px 8px;
  }
}
</style>
