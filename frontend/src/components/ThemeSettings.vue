<template>
    <dialog id="settings" aria-labelledby="settingsTitle" @close="$emit('show-settings', false)">
      <!-- close() so that Esc, the backdrop and this button all end up in the same
           @close handler and the platform returns the focus to the trigger -->
      <button id="settingsClose" aria-label="Close theme settings" @click="$el.close()">
        <font-awesome-icon icon="fa-solid fa-xmark" />
      </button>
      <h2 id="settingsTitle">Theme color:</h2>
      <div class="form-items">
        <label for="themeRgb">RGB:</label>
        <input id="themeRgb" v-model="hex" @input="updateHSL" />

        <label for="themeHue">Hue:</label>
        <input type="range" id="themeHue" min="0" max="359" v-model="hsl.h" @input="updateRGB" />

        <label for="themeSaturation">Saturation:</label>
        <input type="range" id="themeSaturation" min="0" max="100" v-model="hsl.s" @input="updateRGB" />

        <label for="themeLightness">Lightness:</label>
        <input type="range" id="themeLightness" min="0" max="100" v-model="hsl.l" @input="updateRGB" />
      </div>

      <h2>Items look:</h2>
      <div class="form-items">
        <label for="itemsSaturation">Saturation:</label>
        <input type="range" id="itemsSaturation" min="0" max="100" v-model="hsl.bgs" @input="updateRGB" />

        <label for="itemsLightness">Lightness:</label>
        <div>
          <label for="lightnessAuto">AUTO mode</label>
          <span v-bind:class="lightnessAutoChecked ? 'modeOn' : 'modeOff'">{{ lightnessAutoChecked ? "🟢" : "🔴"  }}</span>
          <span id="autoCheckbox">
            <input type="checkbox" id="lightnessAuto" v-model="lightnessAutoChecked" @change="setLightnessAuto" />
          </span>
        </div>

        <label></label>
        <input type="range" id="itemsLightness" min="0" max="100" v-model="hsl.bgl" @input="updateRGB" :style="{visibility: lightnessAutoChecked ? 'hidden' : 'visible'}"/>

      </div>
      <hr>
      <div class="input-wrap">
        <h3>Customization config:</h3>
	<p>Use to persist customization changes.<br/>Copy and paste to CasaVue config.</p>
	<textarea id="w3review" name="w3review" rows="5" cols="50" v-model="settingsConfig" readonly ></textarea>
      </div>
    </dialog>
</template>



<script>
import colorsHandling from './colorsHandling.js'

export default {
  setup() {
    return colorsHandling;
  },
  data() {
    return {
      lightnessAutoChecked: this.hsl.bgl == -1,
    };
  },
  computed: {
    settingsConfig() {	
      return `  colors:
    theme: "${this.hex}"
    items:
      saturation: ${this.hsl.bgs}
      lightness: ${this.hsl.bgl}`;
    },
  },
  mounted() {
    // the platform gives the modal backdrop, the focus trap, the Esc key and the
    // focus return to the trigger for free
    this.$el.showModal()
  },
  methods: {
    setLightnessAuto() {
      if (this.lightnessAutoChecked) {
        this.hsl.bgl = -1;
      } else {
        this.hsl.bgl = this.getThemeLightness();
      }
      this.updateRGB();
    },
  },
}
</script>

<style>
.form-items {
  display: grid;
  row-gap: 0.6rem;
  grid-template-columns: auto auto;
}


#settings {
  color: var(--base-color-contrast);
  background-color: var(--base-color-light);
  border: 1px var(--theme-color) solid;
  text-align: left;
  padding: 16px;
  box-shadow: 0 4px 8px 0 rgba(0, 0, 0, 0.2), 0 6px 20px 0 rgba(0, 0, 0, 0.19);
}

#searchInput {
  background: transparent url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' class='bi bi-search' viewBox='0 0 16 16'%3E%3Cpath d='M11.742 10.344a6.5 6.5 0 1 0-1.397 1.398h-.001c.03.04.062.078.098.115l3.85 3.85a1 1 0 0 0 1.415-1.414l-3.85-3.85a1.007 1.007 0 0 0-.115-.1zM12 6.5a5.5 5.5 0 1 1-11 0 5.5 5.5 0 0 1 11 0z'%3E%3C/path%3E%3C/svg%3E") no-repeat 13px center;
  /* the light background is hardcoded, so the text and the browser widgets of the field
     (the "clear" ✕, autofill) must stay in the light scheme, otherwise a device in dark
     mode paints white text on white */
  color-scheme: light;
  color: #111;
  background-color: white;
  padding-left: 40px;
  border: none;
  border-radius: var(--radius-sm);
  padding: 6px 4px 6px 40px;
}

/* the browser draws its own focus ring in the accent colour here, so it is blue in Chrome
   and Edge and dark in Firefox; the ring is pulled inside the box because the field sits
   on the dark toolbox, where a black ring would not be readable */
#searchInput:focus-visible {
  outline: 2px solid #111;
  outline-offset: -2px;
}

#w3review {
  /* paired colors: a hardcoded light background needs its own text color, dark mode would
     otherwise give white on #eee */
  color-scheme: light;
  color: #111;
  background-color: #eee;
  border: 2px solid #ccc;
  border-radius: 4px;
  resize: none;
  padding: 0.5rem;
}
#settingsClose {
  position: absolute;
  right: 15px;
}

#autoCheckbox {
  float: right;
}

@media (max-width: 360px), (max-height: 588px) {
  #settings {
    max-width: calc(100vw - 16px);
    max-height: calc(100vh - 16px);
    overflow: auto;
  }
}

@media (max-width: 240px) {
  .form-items {
    grid-template-columns: none;
  }
}
</style>
