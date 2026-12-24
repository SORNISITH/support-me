// Package supportme:
//
//	err := supportme.New(supportme.Config{Router: r, KHQR: "khqr.png", PayPal: "yourname", Crypto: "0x..."}).Init()
//	page, err := supportme.New(supportme.Config{PayPal: "yourname"}).Render()
//
// Routes: GET /support-me
// Custom: Config{Title: "Buy me a coffee", Networks: []string{"Ethereum", "Polygon"}, CSS: ":root{--counter:#234}"}
package supportme

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"regexp"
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
	// Name: "Nisith" -> "Thank you, Nisith"
	Name string
	// Title: "Support me" (default)
	Title string
	// Text: "I make free Go modules."
	Text string
	// KHQR: "khqr.png" -> picture saved from the ABA app, png or jpg
	KHQR string
	// PayPal: "yourname" -> https://paypal.me/yourname
	PayPal string
	// GooglePay: "https://..." -> payment link that takes Google Pay
	GooglePay string
	// Crypto: "0x..." -> address copied from MetaMask
	Crypto string
	// Networks: []string{"Ethereum"} (default) -> networks you use with this address
	Networks []string
	// HomeURL: "https://github.com/SORNISITH" -> back link
	HomeURL string
	// Theme: "auto" (default) | "light" | "dark"
	Theme string
	// Scale: 1.5 (default) -> size of everything, 0.5 to 3; small screens keep 1
	Scale float64
	// CSS: ":root{--counter:#234}" -> added to the page
	CSS string
}

// Module [Public]: page with ways to send money.
type Module struct{ config Config }

// stand [Private]: one way to pay on the page.
type stand struct {
	ID, Title, Text string
	Picture         template.URL
	Link, Action    string
	Copy            string
	Own             bool // true: the picture has its own frame
}

// New [Public]: creates the module.
func New(config Config) *Module {
	for field, value := range map[*string]string{&config.Prefix: "/support-me", &config.Title: "Support me", &config.Theme: "auto"} {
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
	if c := m.config; c.KHQR+c.PayPal+c.GooglePay+c.Crypto == "" {
		return errors.New("support-me: set KHQR, PayPal, GooglePay or Crypto")
	}
	page, err := m.Render()
	if err != nil {
		return err
	}
	m.config.Router.GET("/"+strings.Trim(m.config.Prefix, "/"), func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", page) })
	return nil
}

// Render [Public]: returns the page as one HTML file; without a way to pay it says "coming soon".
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
	stands, err := m.stands()
	if err != nil {
		return nil, err
	}
	var page bytes.Buffer
	err = pageTemplate.Execute(&page, struct {
		Config
		Stands    []stand
		Base, CSS template.CSS
		JS        template.JS
	}{c, stands, template.CSS(pageCSS), template.CSS(c.CSS), template.JS(pageJS)})
	return page.Bytes(), err
}

// stands [Private]: checks every way to pay and makes its picture.
func (m *Module) stands() ([]stand, error) {
	c := m.config
	var all []stand
	if c.KHQR != "" {
		source, err := os.ReadFile(c.KHQR)
		if err != nil {
			return nil, fmt.Errorf("support-me: KHQR: %w", err)
		}
		kind := http.DetectContentType(source)
		if kind != "image/png" && kind != "image/jpeg" || len(source) > 2<<20 {
			return nil, errors.New("support-me: KHQR must be a png or jpg picture up to 2 MB")
		}
		all = append(all, stand{ID: "khqr", Title: "KHQR", Text: "Any bank app in Cambodia", Picture: dataURL(kind, source), Action: "Save picture", Own: true})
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
	if c.Crypto != "" {
		if !cryptoAddress.MatchString(c.Crypto) || c.Crypto != checksum(c.Crypto) {
			return nil, errors.New("support-me: Crypto has a typing mistake, copy the address from MetaMask again")
		}
		all = append(all, stand{ID: "crypto", Title: "Crypto", Text: "Only on " + strings.Join(c.Networks, ", "), Copy: c.Crypto})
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
