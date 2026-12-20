<template>
  <div id="toolbox">
  <input id="searchInput" type="search" v-model="searchText" placeholder="Search by name" aria-label="Search by name" autofocus /> | 
  <button aria-label="Show all namespaces" @click="showAllNamespaces">
    <font-awesome-icon icon="fa-solid fa-maximize" />
  </button>
  <button aria-label="Hide all namespaces" @click="hideAllNamespaces">
    <font-awesome-icon icon="fa-solid fa-minimize" />
  </button>
  </div>

  <ErrorBox v-if="dataMissing"/>

  <div id="items">

    <div v-for="namespace in sortedNamespaces" :key="namespace" class="namespace-container">
      <div class="namespace-header">
        <div class="namespace-name">{{ namespace }}</div>
        <div class="input-wrap">
          <label class="switch">
            <input type="checkbox" v-model="visibleNamespaces[namespace]" :aria-label="'Show ' + namespace + ' items'">
            <span class="slider round"></span>
          </label>
        </div>
      </div>

      <div class="namespace-items" :hidden="!isNamespaceVisible(namespace)">
        <NamespaceItem v-for="item in groupedData[namespace]" :key="item.name" :item="item" :itemsStatus="itemsStatus" />
      </div>

    </div>
  </div>

</template>

<script>
import axios from 'axios';
import ErrorBox from './ErrorBox.vue'
import NamespaceItem from './NamespaceItem.vue'

export default {
  data() {
    return {
      apiBaseUrl: './api/v1',
      data: {},
      searchText: '',
      visibleNamespaces: {},
      itemsStatus: {},
      refreshCounter: 0,
      fetching: false,
      refresh: null,
    };
  },

  components: {
    NamespaceItem,
    ErrorBox,
  },
  computed: {
    filteredData() {
      if (!this.searchText) {
        return this.data;
      }

      const searchLowerCase = this.searchText.toLowerCase();
      const filteredRecords = {};

      for (const key in this.data) {
        if (key.toLowerCase().includes(searchLowerCase)) {
          filteredRecords[key] = this.data[key];
        }
      }
      return filteredRecords;
    },

    groupedData() {
      const grouped = {};
      for (var key in this.filteredData){
        if (!grouped[this.filteredData[key].namespace]) {
          grouped[this.filteredData[key].namespace] = [];
        }
        grouped[this.filteredData[key].namespace].push({name: key, data: this.filteredData[key]});
      }


      return grouped;
    },

    sortedNamespaces() {
      const uniqueNamespaces = new Set();

        // Iterate through the object and collect unique "namespace" values
        for (const key in this.data) {
          if ((Object.prototype.hasOwnProperty.call(this.data, key)) && (this.groupedData[this.data[key].namespace])) {
            uniqueNamespaces.add(this.data[key].namespace);
          }
        }

        // Convert the set to an array and sort alphabetically
        const sortedNamespaces = Array.from(uniqueNamespaces).sort();

        return sortedNamespaces;
    },
    
    dataMissing() {
      return !Object.keys(this.data).length
    }
  },
  methods: {
    fetchData() {
      // a cycle may outlive the interval (a status check waits for the ingress), and a
      // tab in the background does not need refreshing
      if (this.fetching || document.hidden) {
        return
      }
      this.fetching = true
      axios.get(`${this.apiBaseUrl}`)
        .then(response => {
          this.data = response.data;
          for (var key in this.data){
            if (this.visibleNamespaces[this.data[key].namespace] == null) {
              this.visibleNamespaces[this.data[key].namespace] = true;
            }
            if (!this.itemsStatus[key]) {
              this.itemsStatus[key] = {name: key, status: "gray"};
            }
          }

          // drop status of items which disappeared from the dashboard,
          // so they are not checked forever
          for (const key in this.itemsStatus) {
            if (!this.data[key]) {
              delete this.itemsStatus[key];
            }
          }

          // refresh ingress status every 3 minutes (180sec / 5sec of API refresh time)
          if ((!this.config.staticMode) && (this.refreshCounter % 36 == 0)) {
            this.checkSiteAvailability();
          }
          this.refreshCounter++;

        })
        .catch(error => {
          console.error('Error fetching data:', error);
        })
        .finally(() => { this.fetching = false });
    },
    hideAllNamespaces() {
      Object.keys(this.visibleNamespaces).forEach((namespace) => {
        this.visibleNamespaces[namespace] = false
      });
    },
    showAllNamespaces() {
      Object.keys(this.visibleNamespaces).forEach((namespace) => {
        this.visibleNamespaces[namespace] = true
      });
    },
    isNamespaceVisible(namespace) {
      return this.visibleNamespaces[namespace];
    },



    // the checks run in parallel: awaited one after another they could not finish before
    // the next cycle started
    checkSiteAvailability() {
      return Promise.all(Object.keys(this.itemsStatus).map(item =>
        axios.head('/statusCheck/?item=' + encodeURIComponent(item))
          .then(response => this.updateSiteStatus(item, response.status))
          .catch(error => this.updateSiteStatus(item, error.response ? error.response.status : 'unknown'))
      ));
    },
    updateSiteStatus(name, status) {
      if (!this.itemsStatus[name]) {
        // the item left the dashboard while its check was running
        return;
      }
      // 424 comes from CasaVue: the site answered, with an untrusted certificate
      if (status === 424) {
        this.itemsStatus[name].status = 'badcert';
        return;
      }
      const validStatusCodes = [200, 401];
      this.itemsStatus[name].status = validStatusCodes.includes(status) ? 'green' : 'red';
    },
  },
  created() {
    this.fetchData();
    // Fetch data every 5 seconds
    this.refresh = setInterval(this.fetchData, 5000);
  },
  beforeUnmount() {
    clearInterval(this.refresh);
  },
};
</script>

<style scoped>
a:link { text-decoration: none; }
a:visited { text-decoration: none; }
a:hover { text-decoration: none; }
a:active { text-decoration: none; }

#toolbox {
  background: var(--theme-color);
  padding: 4px 0px;
  width: 100%;
  display: block;
  text-align: right;
  position: -webkit-sticky; /* Safari */
  position: sticky;
  top: 0;
  z-index: 1;
  box-shadow: 0px 4px 3px 1px rgb(0 0 0 / 20%);
}

#items {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  gap: .1rem;
  margin: 0 auto;
  overflow: auto;
  /* #items clips what its overflow:auto box shows, so the hover shadow of the outer cards
     (--shadow-2 reaches ~22px below a card) is cut without this padding */
  padding: 12px 12px 22px;
  display: grid;
  /* min(): below 480px of available width a 480px track would not fit and the box would
     scroll sideways instead of shrinking */
  grid-template-columns: repeat(auto-fill, minmax(min(480px, 100%), 1fr));
}

.namespace-container {
  margin: 4px;
}

/* not `.namespace-items { display: grid }` + a class for the collapsed state: the hidden
   attribute of the platform removes the subtree from the accessibility tree and the tab
   order, and an author display rule would win over it */
.namespace-items:not([hidden]) {
  display: grid;
  grid-template-columns: repeat(var(--col-count,2),minmax(0,1fr));
}

/* shortcut: collapsed namespaces use the hidden attribute (display: none), so the
   collapse is not animated; upgrade with @starting-style + transition-behavior if the
   animation is wanted */

.namespace-header {
  padding: 5px;
  font-weight: bold;
  font-size: 1.5rem;
  display: grid;
  gap: .1rem;
  margin: 0 auto;
  overflow: auto;
  display: grid;
  grid-template-columns: 3fr 1fr;
}

.namespace-name {
  display: inline-block;
  color: var(--base-color-contrast);
}

.input-wrap {
  height: 0px;
  text-align: right;
}
@media (max-width: 480px) {
  #app {
    grid-template-columns: 1fr;
  }

  #items {
    grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  }

  .namespace-items {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 240px) {
  #items {
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  }
}
</style>

