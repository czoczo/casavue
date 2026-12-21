# CasaVue Changelog

[ Application Changelog ] | [ [Helm Chart Changelog](./deployment/helm/CHANGELOG.md) ]

## 0.1.5
- App:
  - Every answer carries a `Content-Security-Policy` (`default-src 'self'`, images and icons from any origin), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY` and `Referrer-Policy: no-referrer`, so the dashboard cannot be framed and injected markup has no way to load.
  - An own `customization.logo` which the icon generation paints nothing of is refused for the PWA icons instead of turning them into a plain theme color: the icons keep the logo of CasaVue and the log names the reason and the fix (SVG text, `<image>` and filters are not drawn, so the text of the logo has to be exported as paths, e.g. in Inkscape `Path > Object to Path`).
  - The pure black of an own logo - `#000` as well as `#000000`, in a `fill`, a `stroke` or a gradient stop, written as an attribute of its own or inside `style` the way Inkscape exports - is repainted with the colour of the dashboard title, in the header too: the header shows an own logo as an `<img>`, so nothing recoloured it there before, and only the one spelling `fill="#000000"` was recognised in the icons.
  - The rendered favicon and PWA icons are rounded squares again, with the corners of their canvas left transparent like `favicon.svg` always had them; the radius of that SVG background is a percentage now, so an own logo with a small viewBox keeps the proportion instead of nearly a circle.
  - The PWA icons of the logo of CasaVue are reduced by 30% like an own `customization.logo` already were: the round crop Android applies to an installed icon shows only the central third of an icon and cut the edges of the logo, which fills its canvas edge to edge. The favicons keep the logo at the size they always had.
- WebUI:
  - `customization.logo` is no longer inserted with `v-html`: the own logo is an `<img>`, so a `logo.svg` coming through the API cannot run scripts in the dashboard.
  - The logo of the header stays inside its own box and centered next to the title whatever proportion it has: before, an overriding logo wider than 90px ran into the title and one filling the bar height hung below it. The title is centered on its cap height (`text-box`, where supported) so its letters and the logo line up.
  - The settings panel is a native `<dialog>`: the page behind it is blocked, the focus stays inside, `Esc` closes it and the focus returns to the button which opened it.
  - The brush opening the settings and the show/hide-all buttons are real buttons with names, and the status icons of an item are named (`Site unavailable`, `No TLS encryption`, `Invalid TLS certificate`, `Status unknown`) instead of being colour only.
  - The typed text of the search field and of the config box of the settings is readable on a device in dark mode: both have a hardcoded light background, so their text color is set too (and `color-scheme: light` for the widgets the browser draws inside the field); in dark mode it was white on white before.
  - The keyboard focus is visible again (a global `input:focus { outline: none }` was removed), the sliders and both checkboxes of the settings have labels and the native controls follow the theme (`color-scheme`, `accent-color`).
  - The ring around the focused search field is the same dark colour in every browser: left to the browser it is drawn in the accent colour, which is blue in Chrome and Edge and dark in Firefox.
  - A collapsed namespace uses the `hidden` attribute: its links were invisible but still in the tab order before.
  - The dashboard does not poll while its tab is in the background, waits for a finished round before starting the next one and checks all items in parallel (one status round of 39 items: 1.4 s -> 6 ms); its timer is stopped when the component goes away.
  - The heading is set in Roboto Condensed Black, which belongs to the dashboard now (`src/assets/fonts`, OFL licensed): heavy and about a quarter narrower than the Archivo Black which used to be fetched from Google Fonts, and its subsets cover Latin, Latin Extended, Vietnamese, Greek and Cyrillic, so a dashboard name in those scripts is set in the heading font too. No third party stylesheet blocks the first paint, and every subset a page needs is precached for the offline PWA. Small font files stay files of their own (`asset/resource` for the font rule of webpack): inlined as a `data:` URI the Content-Security-Policy refuses them and the browser is left without those subsets.
  - The dashboard does not scroll sideways inside its own box between 481px and 504px of width anymore.
  - Item icons have an empty `alt` (their name stands next to them), are loaded lazily and decoded async.
  - `<html lang="en">` is set, the dead `X-UA-Compatible` meta is gone and the `theme-color` of the tab follows the theme color of the dashboard.
  - `prefers-reduced-motion` is respected: the transitions of the dashboard are switched off then.
  - The CSS of the icons ships inside the bundle instead of being injected at runtime, which the Content-Security-Policy refuses.
  - Dead code removed: `--theme-color-lowest` which was never defined, an `apiBaseUrl` with equal branches, an unused `staticMode`, `location.reload(true)`, commented out experiments; the `beforeinstallprompt` listener is removed when the install prompt goes away.

## 0.1.4
- App:
  - Fixed process crash when the dashboard API read items while they were updated.
  - Fixed crash on Ingress without rules and on delete events after a watch reconnect.
  - Fixed items coming back after delete or rename when a late icon crawl wrote them back.
  - Items are keyed by namespace and object name, so the same name in two namespaces no longer overwrites itself.
  - Icon crawls are limited to 8 at a time and to 2 MB per page, so a big site cannot exhaust container memory.
  - Dashboard items are no longer re-crawled on Kubernetes watch events which change nothing on the dashboard (e.g. status only updates).
  - HTTPRoute links are `https://` when a listener of the Gateway they attach to terminates TLS for their hostname, like an Ingress with a `tls` section.
  - Fixed static mode (`-static`) crashing when the avatars folder does not exist.
  - Fixed static mode saving an error page or a truncated file as an icon; the original icon URL is kept when the download fails.
  - Fixed `casavue.app/enable=false` not hiding an item in `ingressAnnotation` mode.
  - Fixed icons which the crawling found but the browser never showed: the dashboard now loads every icon through CasaVue (`/icons/`) instead of from the application itself. Icons of `http://` items are no longer dropped as mixed content by an `https://` dashboard.
  - A vector icon is preferred over the raster icons of a page even when its file name does not end in `.svg` and only the `type` attribute of the link or of the manifest entry says it is one.
  - `customization.logo` in `main.yaml` replaces the CasaVue logo with an own SVG (base64 encoded, e.g. `base64 -w0 logo.svg`); it is the source of the favicon, the mask icon and all the PWA icons.
  - Generated avatars are cached by the browser for a day instead of being generated again on every view.
  - Configuration is reloaded when `main.yaml` or `items.yaml` change, so a new ConfigMap applied to Kubernetes is used without restarting CasaVue.
  - Newlines and spaces are removed from the `content_filters` patterns when `main.yaml` is read, so a long regular expression can be written over several lines for readability.
  - An item answering `403 Forbidden` is reported as up, like the ones answering 200 or 401.
  - `/statusCheck/` answers `424 Failed Dependency` when an HTTPS item presents a TLS certificate which cannot be trusted (unknown issuer, expired, for another host).
- WebUI:
  - Fixed dashboard breaking after an item was removed while its status was being checked.
  - Status of removed items is no longer kept and re-checked.
  - An HTTPS item with an untrusted certificate shows `Invalid TLS certificate` instead of `Site unavailable`.
  - Dashboard cards are rounded with a softer shadow and a hover state, the search field is rounded and the footer text is muted.

## 0.1.3
- WebUI: Fixed items not showing on dashboard when no labels on Ingress resource.
- App:
  - Updated icon source from "https://github.com/walkxcode/dashboard-icons" to "https://github.com/homarr-labs/dashboard-icons".
  - Added support for overriding icons in static item entries.
  - Added library version locks.


## 0.1.2
- WebUI: Fixed dashboard items update - prevented caching of API endpoint by ServiceWorker.

## 0.1.1
- App: added self skip on Kubernetes Ingress crawl.
- WebUI: added auto refresh after PWA update button click.

## 0.1.0
- Initial release.
