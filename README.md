# support-me: Page to receive support

One page with your ways to get money: KHQR, PayPal, Google Pay and crypto. Use it in a Gin app, or as a free page on GitHub. It takes no payment itself and saves nothing.

![support-me](screenshot.png)

## Configuration

In a Gin app:

```go
err := supportme.New(supportme.Config{
	Router: router, Name: "Your name", KHQR: "khqr.png", PayPal: "yourname", Crypto: "0x...",
}).Init()
```

On GitHub Pages:

- Write your data in `support.json`, put `khqr.png` next to it.
- Repo **Settings**, **Pages**, **Source**: `GitHub Actions`.
- Push: the page opens on `https://<you>.github.io/support-me/`.

```bash
go run ./cmd/build -config support.json -out public # writes public/index.html
```

### Config

| Field | Type | Default |
| --- | --- | --- |
| `Router` | `gin.IRouter` | needed for `Init`, not for `Render` |
| `Prefix` | `string` | `"/support-me"` |
| `KHQR` | `string` | none; file name of the picture saved from the ABA app, png or jpg |
| `PayPal` | `string` | none; your `paypal.me` name |
| `GooglePay` | `string` | none; `https://` payment link that takes Google Pay |
| `Crypto` | `string` | none; `0x...` address copied from MetaMask |
| `Networks` | `[]string` | `["Ethereum"]`, networks you use with this address |
| `Name` | `string` | none |
| `Title` | `string` | `"Support me"` |
| `Text` | `string` | none |
| `HomeURL` | `string` | none; `https://` back link |
| `Theme` | `string` | `"auto"`, `"light"`, `"dark"` |
| `Scale` | `float64` | `1.5`; `1` = normal size, `0.5` to `3`; screens under 1000px always `1` |
| `CSS` | `string` | none; added to the page |

## Custom

```go
supportme.Config{
	Title: "Buy me a coffee",
	CSS:   ":root{--wall:#f6d5b8;--counter:#5a2d1a}",
}
```

## API

- `supportme.New(config Config) *Module`
- `(m *Module) Init() error`
- `(m *Module) Render() ([]byte, error)`

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `/support-me` | page |

## Limits

- Everything on the page is public: your bank name and your crypto address too.
- Google Pay has no personal address: use a payment link from a payment company.
- Use a KHQR without an amount, a KHQR with an amount can end.
- Crypto: only addresses that start with `0x`. Money sent on another network can be lost.
- **Never write a secret phrase or a private key anywhere in this repo.**
