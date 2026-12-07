# Widget

`<leave-word>`, a Web Component without runtime dependencies. The server delivers the built script,
so build the widget before the server.

```sh
pnpm install
pnpm run check
pnpm run test
pnpm run build      # writes ../server/internal/widgetjs/dist/widget.js
```

## Embedding

```html
<script type="module" src="https://feedback.example.org/v1/widget.js"></script>
<leave-word form="FORM_ID"></leave-word>
```

| Attribute | Effect |
|---|---|
| `form` | ID of the form |
| `server` | address of the leaveword server, such as `https://feedback.example.org`. Without it, the server the script came from. Only a bare `https` address counts (`http` for `localhost`); anything else is ignored with a warning in the console |
| `lang` | language, otherwise the language of the page; English if unknown |
| `formal` | formal address where the language has one |
| `beam` | light running around the border |

`widget.js` starts with a comment that names the licence. Keep it if you serve a copy.

If you serve a copy of `widget.js` yourself, set `server`, otherwise the widget talks to the host of the
copy. The address of your page still has to be among the websites of the form.

Colours: `--lw-accent`, `--lw-on-accent`, `--lw-bg`, `--lw-text`. Check the contrast of your choice,
it is not enforced yet.

## Try it locally

```sh
pnpm run build
cd ../server
go run ./cmd/leaveword form add -name Demo -origin http://localhost:8000   # prints the form ID
go run ./cmd/leaveword serve
# in a second terminal
python3 -m http.server 8000 --bind 127.0.0.1 --directory ../widget/demo
```

Open `http://localhost:8000/?form=FORM_ID`.

## A new language

Copy `src/locales/en.json`, translate it, and register the file in `src/i18n.ts`. A test compares
the keys.
