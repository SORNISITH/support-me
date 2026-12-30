# support-me: Page to receive support

**[Example](https://sornisith.github.io/example/support-me)**

One plain page with your ways to get support: KHQR, PayPal, Google Pay and crypto, and a list of your supporters. Use it in a Gin app, or as a free page on GitHub. It takes no payment itself and saves nothing.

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
| `Banks` | `[]Bank` | none; more than one KHQR: `Name`, `Picture`, `Text` |
| `PayPal` | `string` | none; your `paypal.me` name |
| `GooglePay` | `string` | none; `https://` payment link that takes Google Pay |
| `Bitcoin` | `string` | none; `bc1...` address, only BTC |
| `Crypto` | `string` | none; `0x...` Ethereum address, also gets USDT and USDC |
| `Solana` | `string` | none; Solana address, also gets USDT and USDC |
| `Networks` | `[]string` | `["Ethereum"]`, networks you use with this address |
| `Name` | `string` | none; title of the browser tab |
| `Title` | `string` | `"Support"` |
| `Text` | `string` | `"Thanks for your support."` |
| `Supporters` | `[]Supporter` | none = no list; `Name`, `Date`, `Way`, `Amount`, `Ref`, `Link` |
| `HomeURL` | `string` | none; `https://` back link |
| `Theme` | `string` | `"light"`, `"dark"`, `"auto"` |
| `Scale` | `float64` | `1.5`; `1` = normal size, `0.5` to `3`; screens under 1000px always `1` |
| `CSS` | `string` | none; added to the page |

## Custom

```go
supportme.Config{
	Text: "Thanks for supporting my free Go modules.",
	CSS:  ":root{--blue:#a33}",
}
```

List of supporters, in `support.json`:

```json
"Supporters": [
  {"Name": "Ann", "Date": "2026-12-25", "Way": "KHQR", "Amount": "$5.00", "Ref": "TX-1042"},
  {"Date": "2026-12-20", "Way": "Crypto", "Amount": "0.01 ETH", "Ref": "0x5c50...", "Link": "https://etherscan.io/tx/0x5c50..."}
]
```

Cards: `Local bank` (`KHQR`, `Banks`), `Online` (`PayPal`, `GooglePay`), `Crypto`. Side by side on a computer, below each other on a phone; an empty card is not shown.

## Theme

Colors, font, gap, corners, borders and shadows come from [theme-ui](https://github.com/SORNISITH/theme-ui). Without it: the default look, light or dark.

```go
themeui.New(themeui.Config{Router: router, Theme: themeui.Nord}).Init() // all UI modules
supportme.Config{CSS: themeui.Dracula.CSS()}   // only this one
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
- Supporters: write a name only when the person agrees, without it the page says "Anonymous".
- The list is written by hand, the page does not read your bank.
- Google Pay has no personal address: use a payment link from a payment company.
- Use a KHQR without an amount, a KHQR with an amount can end.
- USDT and USDC have no own address: they use the Ethereum or Solana address. MetaMask shows them after the first payment, or with "Import tokens".
- Bitcoin: only `bc1` addresses. `Crypto`: only `0x` addresses. Money sent on another network can be lost.
- Bank pictures are shown whole: a picture with account numbers shows them to everyone.
- **Never write a secret phrase or a private key anywhere in this repo.**
