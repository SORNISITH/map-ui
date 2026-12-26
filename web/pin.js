const S = await (await fetch(new URL("./settings.json", import.meta.url))).json()
const file = (name) => new URL("./" + name, import.meta.url).href
const read = (point) => /^-?\d+(\.\d+)?,-?\d+(\.\d+)?$/.test(point || "") ? point.split(",").map(Number) : null
const write = (lat, lng) => `${lat.toFixed(5)},${lng.toFixed(5)}`

// link: "11.55640,104.92820" -> an address that opens the place in a map app.
export const link = (point) => "https://www.google.com/maps?q=" + encodeURIComponent(point)

// pick: opens the window, gives "11.55640,104.92820" or null.
export function pick({ point = "", lang = document.documentElement.lang } = {}) {
  const t = (text) => S.texts[lang]?.[text] || text
  const host = document.createElement("div"), root = host.attachShadow({ mode: "open" })
  root.innerHTML = `<link rel="stylesheet" href="${file("maplibre-gl.css")}"><link rel="stylesheet" href="${file("pin.css")}"><style></style>
<dialog aria-labelledby="title"><h2 id="title"></h2>
<button type="button" id="here"><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="6"/><path d="M12 2v4M12 18v4M2 12h4M18 12h4"/></svg><span></span></button>
<div class="box"><div id="map"></div><svg id="pin" viewBox="0 0 24 32" aria-hidden="true"><path d="M12 31C12 31 23 19 23 11.500a11 11 0 0 0-22 0C1 19 12 31 12 31z"/><circle cx="12" cy="11.500" r="4"/></svg></div>
<p id="say" role="status"></p><div class="row"><button type="button" id="cancel"></button><button type="button" id="save" disabled></button></div></dialog>`
  const $ = (id) => root.getElementById(id), dialog = root.querySelector("dialog")
  root.querySelector("style").textContent = S.css
  $("title").textContent = t("Pin location"); $("here").querySelector("span").textContent = t("This location"); $("cancel").textContent = t("Cancel"); $("save").textContent = t("Save this place")
  const say = (text) => { $("say").textContent = t(text) }
  let map = null, chosen = read(point), moved = !!chosen, result = null
  // A place seen from far away is no address.
  const check = () => {
    if (map) { const c = map.getCenter().wrap(); if (moved) chosen = [c.lat, c.lng] }
    const near = !map || map.getZoom() >= 14
    $("save").disabled = !chosen || !near
    return near
  }
  // The map measures its box once, so the styles must be there first.
  const styled = [...root.querySelectorAll("link")].map((link) => new Promise((done) => { link.onload = link.onerror = done }))
  const ready = Promise.all([import(file("maplibre-gl.mjs")), ...styled]).then(([gl]) => {
    if (!dialog.open) return
    const [lat, lng] = chosen || [S.lat, S.lng]
    const m = new gl.Map({ container: $("map"), style: S.style, center: [lng, lat], zoom: chosen ? 17 : 12 })
    m.addControl(new gl.NavigationControl({ showCompass: false }), "top-right")
    m.on("click", (e) => { moved = true; m.easeTo({ center: e.lngLat, zoom: Math.max(m.getZoom(), 16) }) })
    m.on("moveend", (e) => { if (e.originalEvent) moved = true; if (!check() && moved) say("Come closer until you see your house."); else if (e.originalEvent) say("Is the pin on your house? Then save it.") })
    m.on("error", (e) => console.warn("map:", e.error?.message))
    map = m
    check()
  }).catch((error) => { console.warn("map:", error); if (dialog.open) { $("map").parentNode.hidden = true; say("The map does not open here. Use “This location”.") } })
  say("Move the map until the pin is on your house.")
  $("here").onclick = () => {
    $("here").disabled = true; say("We look for you…")
    navigator.geolocation.getCurrentPosition(async ({ coords: c }) => {
      await ready
      $("here").disabled = false
      const exact = c.accuracy <= 200
      if (!exact) chosen = null
      if (map) { moved = exact; map.once("moveend", check); map.jumpTo({ center: [c.longitude, c.latitude], zoom: exact ? 17 : 14 }) } else if (exact) chosen = [c.latitude, c.longitude]
      check()
      say(exact && !map ? "We found your place." : exact ? "Is the pin on your house? Then save it." : map ? "We only found your area. Move the map to your house." : "We only found your area. Please write the address.")
    }, () => { $("here").disabled = false; say("We cannot see your place. Allow it in the browser, or move the map.") }, { enableHighAccuracy: true, timeout: 15000 })
  }
  if (!navigator.geolocation) $("here").hidden = true
  $("save").onclick = () => { result = write(...chosen); dialog.close() }
  $("cancel").onclick = () => dialog.close()
  document.body.append(host)
  dialog.showModal()
  return new Promise((done) => { dialog.onclose = () => { map?.remove(); host.remove(); done(result) } })
}
