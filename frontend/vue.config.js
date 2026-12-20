const { defineConfig } = require('@vue/cli-service')
module.exports = defineConfig({
  transpileDependencies: true,
  //publicPath: process.env.NODE_ENV === 'production'
  //  ? '/demo/'
  //  : '/',
  publicPath: './',
  chainWebpack: config => {
    // the subsets of the heading font are small files, and webpack would inline the small
    // ones as data: URIs - which the browser refuses to use as fonts, because the
    // Content-Security-Policy of the app allows no data: fonts
    config.module.rule('fonts').set('type', 'asset/resource')
  },
  pwa: {
    workboxOptions: {
      exclude: [/^api\/v1$/,]
    //  skipWaiting: true
    },
    name: "CasaVue",
    themeColor: "#fe0102",
    msTileColor: "#fe0102",
    manifestOptions: {
      background_color: "#fe0102"
    }
  }
})
