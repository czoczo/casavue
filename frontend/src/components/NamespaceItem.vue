<template>
  <a class="item" target="_blank" :href="item.data.url">
    <div class="item-content">
      <div class="image-container">
        <img :src="item.data.iconURL" alt="" loading="lazy" decoding="async" />
      </div>
      <div class="item-text">
        <div class="item-name">{{ getItemName(item) }}</div>
        <div class="item-description">{{ item.data.description }}</div>
      </div>
      <div class="circle-status">
        <!-- role and name make the state readable; the tooltip stays as the visual hint.
             role="img" keeps the tooltip text from being announced next to the name -->
        <div class="status-icon" role="img" aria-label="No TLS encryption" v-if="! isTLS(item.data.url)">
          <font-awesome-icon icon="fa-solid fa-lock-open" />
          <span class="tooltiptext">No TLS encryption</span>
        </div>
        <div class="status-icon" role="img" aria-label="Site unavailable" v-if="isSiteUnavailable(item.name)">
          <font-awesome-icon icon="fa-solid fa-exclamation-triangle" />
          <span class="tooltiptext">Site unavailable</span>
        </div>
        <div class="status-icon" role="img" aria-label="Invalid TLS certificate" v-if="isCertificateInvalid(item.name)">
          <font-awesome-icon icon="fa-solid fa-exclamation-triangle" />
          <span class="tooltiptext">Invalid TLS certificate</span>
        </div>
        <div class="status-icon" role="img" aria-label="Status unknown" v-if="isStatusUnavailable(item.name)">
          <font-awesome-icon icon="fa-solid fa-circle-question" />
          <span class="tooltiptext">Status unknown</span>
        </div>
      </div>
    </div>
  </a>
</template>

<script>
export default {
  props: {
    item: Object,
    itemsStatus: Object,
  },
  methods: {
    isTLS(url) {
      return url.startsWith('https');
    },
    // the status of a removed item is gone before the card is unmounted, hence ?.
    isStatusUnavailable(name) {
      return (!this.config.staticMode) && this.itemsStatus[name]?.status == 'gray';
    },
    isSiteUnavailable(name) {
      return this.itemsStatus[name]?.status == 'red';
    },
    isCertificateInvalid(name) {
      return this.itemsStatus[name]?.status == 'badcert';
    },
    getItemName(item) {
      // the backend resolves the displayed name: annotation override, then the
      // app.kubernetes.io/name label, then the cluster object name
      return item.data.name || item.name
    },
  },
}
</script>

<style>
.item {
  margin: 4px;
  padding: 6px;
  border-radius: var(--radius);
  background-color: var(--base-color-light);
  transition: background-color 160ms, box-shadow 160ms;
  box-shadow: var(--shadow-1);
}

.item-content {
  display: flex;
  position: relative;
  justify-content: space-between;
  height: 100%;
}

.item:hover {
  background-color: var(--theme-color-50);
  /* mixed towards the theme color, so the hover works on a light and on a dark item */
  background-color: color-mix(in srgb, var(--base-color-light), var(--theme-color) 12%);
  box-shadow: var(--shadow-2);
}
.item:hover svg{
  stroke: var(--theme-color-50);
}

.image-container {
  margin-right: 14px;
  flex: 0 0 auto; /* Make sure the image container doesn't grow */
  height: 50px; /* reserved box, so a late icon does not move the card's text */
  display: flex;
  align-items: top;
}

.image-container img {
  height: 50px;
  font-size: 40px;
  line-height: 60px;
  color: var(--base-color-contrast);
}

.item-text {
  color: var(--base-color-contrast);
  flex: 1; /* Allow the title container to grow and take remaining space */
  display: flex;
  flex-direction: column;
  align-items: left;
  justify-content: center;
  margin-top: 8px;
  margin-bottom: 8px;
}

.item-name {
  font-weight: bold;
}

.item-description {
}

.item:nth-child(2n-1):last-child {
  grid-column: 1 / -1;
}

.circle-status {
  font-size: 0.8em;
  position: absolute;
  right: -2px;
  bottom: -4px;
  color: var(--theme-color);
}

.circle-status svg {
  margin: 0px 0px 0px 2px;
  stroke: var(--theme-color-contrast);
  stroke-width: 25;
  -webkit-transition: stroke 1s; 
  transition: stroke 1s;
}

.circle-status div {
  display: inline-block;
}

.status-icon {
  position: relative;
}
.status-icon .tooltiptext {
  opacity: 0;
  width: 120px;
  background-color: var(--theme-color);
  color: var(--theme-color-contrast);
  text-align: center;
  padding: 5px 0;
  border-radius: 6px;
  position: absolute;
  z-index: 100;
  bottom: 150%;
  left: 100%;
  margin-left: -110px;
  -webkit-transition: opacity 0.4s; 
  transition: opacity 0.4s;
}

.status-icon .tooltiptext::after {
  content: "";
  position: absolute;
  top: 100%;
  left: 84%;
  margin-left: -3px;
  border-width: 5px;
  border-style: solid;
  border-color: var(--theme-color) transparent transparent transparent;
}

/* Show the tooltip text when you mouse over the tooltip container */
.status-icon:hover .tooltiptext {
  opacity: 1;
}
</style>
