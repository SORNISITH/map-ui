# map-ui: Choose a place on a map

**[Example](https://sornisith.github.io/example/map-ui)**

A window where a person pins a place: with the position of the phone, or by moving the map. Your page gets the latitude and longitude and a link for map apps. The map comes from [OpenFreeMap](https://openfreemap.org), free and without a key.

## Configuration

```go
err := mapui.New(mapui.Config{Router: r}).Init()
```

```js
const { pick, link } = await import("/map/pin.js")
const point = await pick({ point: "11.55640,104.92820" }) // or null after Cancel
a.href = link(point) // https://www.google.com/maps?q=11.55640%2C104.92820
```

### Config

| Field | Type | Default |
| --- | --- | --- |
| `Router` | `gin.IRouter` | required |
| `Prefix` | `string` | `"/map"` |
| `Style` | `string` | `"https://tiles.openfreemap.org/styles/liberty"`, a MapLibre style |
| `Lat` `Lng` | `float64` | `11.5564` `104.9282` |
| `CSS` | `string` | none; `":host{--primary:#a30}"` |
| `Texts` | `map[string]map[string]string` | English, `km`, `vi`, `zh` by the `lang` of the page |

## Custom

```go
ecommerceui.Config{MapURL: "/map/pin.js"} // button "Pin location" at the checkout
userui.Config{MapURL: "/map/pin.js"}      // and in the addresses of the profile
```

## API

- `mapui.New(config Config) *Module`, `(m *Module) Init() error`
- `pick({point, lang}) Promise<string | null>`, `link(point) string` in `pin.js`

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `/map/pin.js` `/map/pin.css` `/map/maplibre-gl*` | files |
| `GET` | `/map/settings.json` | style, first place and texts |

## Limits

- "This location" needs `https` and the header `Permissions-Policy: geolocation=(self)`; `guard-api` forbids it by default.
- The browser loads the map from the server of `Style`, so that server sees which area the person looks at.
- MapLibre GL JS: see [THIRD_PARTY.md](THIRD_PARTY.md).
