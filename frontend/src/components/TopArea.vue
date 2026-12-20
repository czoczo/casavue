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
  align-items: center;
  background-color: var(--theme-color);
  height: 70px;
}

/* the logo of any proportion stays inside its box and centered next to the title:
   before, a wide override ran into the title and a tall one hung below the bar */
#topLogo {
  flex: none;
  align-self: stretch;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 90px;
  padding: 8px 6px 8px 8px;
}

#topLogo svg,
#topLogo img {
  max-width: 100%;
  max-height: 100%;
}

#top svg path {
  fill: var(--theme-color-contrast);
}

#title {
  color: var(--theme-color-contrast);
  /* shipped with the app in assets/fonts.css, heavy and narrow: a heading fetched from
     another origin would fall to the Content-Security-Policy, and Arial Narrow is the
     narrow fallback where the shipped file is not there yet */
  font-family: "Roboto Condensed", "Arial Narrow", sans-serif;
  font-weight: 900;
  font-size: 48px;
  /* the leading a font adds above and below the letters is trimmed away, so the title
     is centered on its cap height like the logo next to it (ignored where unsupported) */
  text-box: trim-both cap alphabetic;
  flex: 1;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

#iconsTopRight {
  padding-right: 10px;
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
    padding-left: 8px;
  }
}
</style>
