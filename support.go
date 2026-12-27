// Package supportme:
//
//	err := supportme.New(supportme.Config{Router: r, KHQR: "khqr.png", PayPal: "yourname", Crypto: "0x..."}).Init()
//	page, err := supportme.New(supportme.Config{PayPal: "yourname"}).Render()
//
// Routes: GET /support-me
// Custom: Config{Text: "Thanks for your support.", Networks: []string{"Ethereum", "Polygon"}, Supporters: list}
package supportme

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/sha3"
	"rsc.io/qr"
)

//go:embed web/page.html
var pageHTML string

//go:embed web/page.css
var pageCSS string

//go:embed web/page.js
var pageJS string

var pageTemplate = template.Must(template.New("page").Parse(pageHTML))

var (
	payPalName    = regexp.MustCompile(`^[A-Za-z0-9]{1,20}$`)
	cryptoAddress = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)
)

// Config [Public]: settings; an empty way to pay is not shown.
type Config struct {
	Router gin.IRouter `json:"-"` // not needed for Render
	// Prefix: "/support-me" (default)
	Prefix string
	// Name: "Ann" -> title of the browser tab
	Name string
	// Title: "Support" (default)
	Title string
	// Text: "Thanks for your support." (default)
	Text string
	// KHQR: "khqr.png" -> picture saved from the ABA app, png or jpg
	KHQR string
	// Banks: []Bank{{Name: "ABA", Picture: "khqr-aba.png"}} -> more than one KHQR
	Banks []Bank
	// PayPal: "yourname" -> https://paypal.me/yourname
	PayPal string
	// GooglePay: "https://..." -> payment link that takes Google Pay
	GooglePay string
	// Bitcoin: "bc1..." -> address copied from MetaMask
	Bitcoin string
	// Solana: "8zfy..." -> address copied from MetaMask, also gets USDT and USDC
	Solana string
	// Crypto: "0x..." -> Ethereum address copied from MetaMask, also gets USDT and USDC
	Crypto string
	// Networks: []string{"Ethereum"} (default) -> networks you use with this address
	Networks []string
	// HomeURL: "https://github.com/SORNISITH" -> back link
	HomeURL string
	// Theme: "light" (default) | "dark" | "auto"
	Theme string
	// Scale: 1.5 (default) -> size of everything, 0.5 to 3; small screens keep 1
	Scale float64
	// CSS: ":root{--blue:#a33}" -> added to the page
	CSS string
	// Supporters: []Supporter{{Name: "Ann", Amount: "$5.00"}} -> list below the ways to pay, in your order
	Supporters []Supporter
}

// Bank [Public]: one KHQR.
type Bank struct {
	Name    string // "ABA"
	Picture string // "khqr-aba.png", png or jpg
	Text    string // "Any bank app in Cambodia" (default)
}

// Supporter [Public]: one payment in the public list; an empty field shows "—".
type Supporter struct {
	Name   string // "Ann", "" -> "Anonymous"
	Date   string // "2026-12-25"
	Way    string // "KHQR"
	Amount string // "$5.00"
	Ref    string // "TX-1042", number of the transaction
	Link   string // "https://etherscan.io/tx/0x..."
}

// Module [Public]: page with ways to send money.
type Module struct{ config Config }

// stand [Private]: one way to pay on the page.
type stand struct {
	ID, Title, Text string
	Picture         template.URL
	Link, Action    string
	Copy            string
	Own             bool // true: a picture from the bank app, shown as it is
}

// card [Private]: ways to pay of one kind.
type card struct {
	Title  string
	Stands []stand
}

// cards [Private]: puts local banks, online payments and crypto on their own cards.
func cards(all []stand) []card {
	groups := []card{{Title: "Local bank"}, {Title: "Online"}, {Title: "Crypto"}}
	for _, s := range all {
		kind := 1
		if s.Own {
			kind = 0
		} else if s.Copy != "" {
			kind = 2
		}
		groups[kind].Stands = append(groups[kind].Stands, s)
	}
	return slices.DeleteFunc(groups, func(c card) bool { return len(c.Stands) == 0 })
}

// New [Public]: creates the module.
func New(config Config) *Module {
	for field, value := range map[*string]string{&config.Prefix: "/support-me", &config.Title: "Support", &config.Text: "Thanks for your support.", &config.Theme: "light"} {
		if *field == "" {
			*field = value
		}
	}
	if len(config.Networks) == 0 {
		config.Networks = []string{"Ethereum"}
	}
	if config.Scale == 0 {
		config.Scale = 1.5
	}
	return &Module{config: config}
}

// Init [Public]: checks the settings and mounts the page.
func (m *Module) Init() error {
	if m.config.Router == nil {
		return errors.New("support-me: Router is required")
	}
	if c := m.config; len(c.Banks) == 0 && c.KHQR+c.PayPal+c.GooglePay+c.Bitcoin+c.Crypto+c.Solana == "" {
		return errors.New("support-me: set KHQR, Banks, PayPal, GooglePay, Bitcoin, Crypto or Solana")
	}
	page, err := m.Render()
	if err != nil {
		return err
	}
	script := sha256.Sum256([]byte(pageJS))
	policy := "base-uri 'self'; object-src 'none'; frame-ancestors 'self'; script-src 'sha256-" + base64.StdEncoding.EncodeToString(script[:]) + "'"
	m.config.Router.GET("/"+strings.Trim(m.config.Prefix, "/"), func(c *gin.Context) {
		c.Header("Content-Security-Policy", policy)
		c.Data(http.StatusOK, "text/html; charset=utf-8", page)
	})
	return nil
}

// Render [Public]: returns the page as one HTML file; without a way to pay it says "Not open yet.".
func (m *Module) Render() ([]byte, error) {
	c := m.config
	if c.Theme != "auto" && c.Theme != "light" && c.Theme != "dark" {
		return nil, fmt.Errorf("support-me: unknown Theme %q", c.Theme)
	}
	if !(c.Scale >= 0.5 && c.Scale <= 3) {
		return nil, errors.New("support-me: Scale must be 0.5 to 3")
	}
	if c.HomeURL != "" && !webLink(c.HomeURL) {
		return nil, errors.New("support-me: HomeURL must start with https://")
	}
	for _, s := range c.Supporters {
		if s.Link != "" && !webLink(s.Link) {
			return nil, fmt.Errorf("support-me: the Link of supporter %q must start with https://", s.Name)
		}
	}
	stands, err := m.stands()
	if err != nil {
		return nil, err
	}
	var page bytes.Buffer
	err = pageTemplate.Execute(&page, struct {
		Config
		Cards     []card
		Base, CSS template.CSS
		JS        template.JS
	}{c, cards(stands), template.CSS(pageCSS), template.CSS(c.CSS), template.JS(pageJS)})
	return page.Bytes(), err
}

// stands [Private]: checks every way to pay and makes its picture.
func (m *Module) stands() ([]stand, error) {
	c := m.config
	var all []stand
	banks := c.Banks
	if c.KHQR != "" {
		banks = append([]Bank{{Name: "KHQR", Picture: c.KHQR}}, banks...)
	}
	for i, bank := range banks {
		source, err := os.ReadFile(bank.Picture)
		if err != nil {
			return nil, fmt.Errorf("support-me: KHQR: %w", err)
		}
		kind := http.DetectContentType(source)
		if kind != "image/png" && kind != "image/jpeg" || len(source) > 2<<20 {
			return nil, errors.New("support-me: KHQR must be a png or jpg picture up to 2 MB")
		}
		id := "khqr"
		if i > 0 {
			id = fmt.Sprintf("khqr-%d", i+1)
		}
		text := "Any bank app in Cambodia"
		if bank.Text != "" {
			text = bank.Text
		}
		all = append(all, stand{ID: id, Title: bank.Name, Text: text, Picture: dataURL(kind, source), Own: true})
	}
	if c.PayPal != "" {
		name := strings.TrimSuffix(c.PayPal, "/")
		for _, start := range []string{"https://", "www.", "paypal.me/", "paypal.com/paypalme/"} {
			name = strings.TrimPrefix(name, start)
		}
		if !payPalName.MatchString(name) {
			return nil, fmt.Errorf("support-me: PayPal must be your paypal.me name, not %q", c.PayPal)
		}
		all = append(all, stand{ID: "paypal", Title: "PayPal", Text: "paypal.me/" + name, Link: "https://paypal.me/" + name, Action: "Open PayPal"})
	}
	if c.GooglePay != "" {
		if !webLink(c.GooglePay) {
			return nil, errors.New("support-me: GooglePay must be a payment link that starts with https://")
		}
		all = append(all, stand{ID: "google-pay", Title: "Google Pay", Text: "Pay on a safe payment page", Link: c.GooglePay, Action: "Pay with Google Pay"})
	}
	if c.Bitcoin != "" {
		if !bitcoinAddress(c.Bitcoin) {
			return nil, errors.New("support-me: Bitcoin must be an address that starts with bc1, copy it again")
		}
		all = append(all, stand{ID: "bitcoin", Title: "Bitcoin", Text: "BTC, only on Bitcoin", Copy: c.Bitcoin})
	}
	if c.Crypto != "" {
		if !cryptoAddress.MatchString(c.Crypto) || c.Crypto != checksum(c.Crypto) {
			return nil, errors.New("support-me: Crypto has a typing mistake, copy the address from MetaMask again")
		}
		way := stand{ID: "crypto", Title: "Crypto", Text: "Only on " + strings.Join(c.Networks, ", "), Copy: c.Crypto}
		if way.Text == "Only on Ethereum" {
			way.Title, way.Text = "Ethereum", "ETH, USDT or USDC, only on Ethereum (ERC-20)"
		}
		all = append(all, way)
	}
	if c.Solana != "" {
		if !solanaAddress(c.Solana) {
			return nil, errors.New("support-me: Solana has a typing mistake, copy the address again")
		}
		all = append(all, stand{ID: "solana", Title: "Solana", Text: "SOL, USDT or USDC, only on Solana", Copy: c.Solana})
	}
	for i := range all {
		if text := all[i].Link + all[i].Copy; text != "" {
			code, err := qr.Encode(text, qr.M)
			if err != nil {
				return nil, fmt.Errorf("support-me: %s: %w", all[i].Title, err)
			}
			all[i].Picture = dataURL("image/png", code.PNG())
		}
	}
	return all, nil
}

// webLink [Private]: reports whether a text is a full https address.
func webLink(text string) bool {
	u, err := url.Parse(text)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

// dataURL [Private]: puts a picture inside the page.
func dataURL(kind string, source []byte) template.URL {
	return template.URL("data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(source))
}

// bitcoinAddress [Private]: checks the letters and the checksum of a bc1 address (BIP-173, BIP-350).
func bitcoinAddress(address string) bool {
	const letters = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
	data, ok := strings.CutPrefix(address, "bc1")
	if !ok || len(data) != 39 && len(data) != 59 {
		return false
	}
	sum := uint32(1)
	add := func(value int) {
		top := sum >> 25
		sum = sum&0x1ffffff<<5 ^ uint32(value)
		for i, part := range []uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3} {
			if top>>i&1 == 1 {
				sum ^= part
			}
		}
	}
	for _, value := range []int{3, 3, 0, 2, 3} { // "bc"
		add(value)
	}
	for _, letter := range data {
		value := strings.IndexRune(letters, letter)
		if value < 0 {
			return false
		}
		add(value)
	}
	if data[0] == 'q' {
		return sum == 1
	}
	return data[0] == 'p' && sum == 0x2bc830a3
}

// solanaAddress [Private]: reports whether a text is 32 bytes in base58.
// shortcut: Solana has no checksum, so a wrong letter is not always found, scan the QR code after a change.
func solanaAddress(address string) bool {
	const letters = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	if len(address) < 32 || len(address) > 44 {
		return false
	}
	number := new(big.Int)
	for _, letter := range address {
		value := strings.IndexRune(letters, letter)
		if value < 0 {
			return false
		}
		number.Add(number.Mul(number, big.NewInt(58)), big.NewInt(int64(value)))
	}
	zeros := len(address) - len(strings.TrimLeft(address, "1"))
	return zeros+(number.BitLen()+7)/8 == 32
}

// checksum [Private]: writes an address with the big letters of EIP-55, they show typing mistakes.
func checksum(address string) string {
	letters := []byte(strings.ToLower(address[2:]))
	hash := sha3.NewLegacyKeccak256()
	hash.Write(letters)
	digits := hex.EncodeToString(hash.Sum(nil))
	for i, letter := range letters {
		if letter >= 'a' && digits[i] >= '8' {
			letters[i] = letter - 'a' + 'A'
		}
	}
	return "0x" + string(letters)
}
