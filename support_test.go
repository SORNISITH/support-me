package supportme

import (
	"bytes"
	"image"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const address = "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed" // example of EIP-55

func picture(t *testing.T) string {
	t.Helper()
	var source bytes.Buffer
	if err := png.Encode(&source, image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "khqr.png")
	if err := os.WriteFile(file, source.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	c := Config{Router: r.Group("/v1"), Name: "<b>Ann", KHQR: picture(t), PayPal: "https://www.paypal.com/paypalme/annshop", GooglePay: "https://pay.example.com/a?b=1&c=2", Crypto: address, Networks: []string{"Ethereum", "Polygon"},
		Supporters: []Supporter{{Name: "<i>Bo", Amount: "$5.00", Ref: "TX-1", Link: "https://example.com/tx/1"}, {}}}
	if err := New(c).Init(); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/v1/support-me", nil))
	page := w.Body.String()
	for _, want := range []string{"&lt;b&gt;Ann", `href="https://paypal.me/annshop"`, `href="https://pay.example.com/a?b=1&amp;c=2"`, `data-copy="` + address + `"`, "Only on Ethereum, Polygon", `download="khqr"`, "&lt;i&gt;Bo", `<a href="https://example.com/tx/1" rel="noopener">TX-1</a>`, "Anonymous"} {
		if !strings.Contains(page, want) {
			t.Errorf("%s is missing", want)
		}
	}
	if w.Code != 200 || strings.Count(page, `src="data:image/png;base64,`) != 4 || strings.Contains(page, "ZgotmplZ") {
		t.Fatal(w.Code, strings.Count(page, "data:image"))
	}
	one, err := New(Config{PayPal: "ann"}).Render()
	if err != nil || strings.Count(string(one), `class="way"`) != 1 {
		t.Fatal(err)
	}
}

const (
	bitcoin = "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq"  // example of the Bitcoin docs
	solana  = "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA" // token program
)

func TestCoinsAndBanks(t *testing.T) {
	file := picture(t)
	page, err := New(Config{KHQR: file, Banks: []Bank{{Name: "ABA", Picture: file}, {Name: "ACLEDA", Picture: file, Text: "Only USD"}}, Bitcoin: bitcoin, Crypto: address, Solana: solana}).Render()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`id="khqr"`, `id="khqr-2"`, `id="khqr-3"`, "Only USD", bitcoin, solana, "ETH, USDT or USDC, only on Ethereum", "SOL, USDT or USDC, only on Solana"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("%s is missing", want)
		}
	}
	if strings.Count(string(page), "<h2>") != 2 || !strings.Contains(string(page), "<h2>Local bank ") || !strings.Contains(string(page), "<h2>Crypto ") {
		t.Error("want one card for banks and one for crypto")
	}
	if !bitcoinAddress("bc1p5cyxnuxmeuwuvkwfem96lqzszd02n6xdcjrs20cac6yqjjwudpxqkedrcr") { // example of BIP-86
		t.Error("taproot address refused")
	}
}

func TestMistakes(t *testing.T) {
	text := filepath.Join(t.TempDir(), "khqr.png")
	if err := os.WriteFile(text, []byte("<svg onload=alert(1)>"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]Config{
		"one wrong letter":  {Crypto: strings.Replace(address, "6053", "6054", 1)},
		"small letters":     {Crypto: strings.ToLower(address)},
		"short address":     {Crypto: address[:41]},
		"private key":       {Crypto: "0x" + strings.Repeat("a1", 32)},
		"bitcoin letter":    {Bitcoin: strings.Replace(bitcoin, "srrr", "srry", 1)},
		"bitcoin old":       {Bitcoin: "1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN2"},
		"solana short":      {Solana: solana[:40]},
		"solana letter":     {Solana: strings.Replace(solana, "keg", "k0g", 1)},
		"bank picture":      {Banks: []Bank{{Name: "ABA", Picture: "missing.png"}}},
		"PayPal email":      {PayPal: "user@example.com"},
		"PayPal other site": {PayPal: "https://example.com/ann"},
		"Google Pay script": {GooglePay: "javascript:alert(1)"},
		"Google Pay http":   {GooglePay: "http://pay.example.com"},
		"no picture":        {KHQR: "missing.png"},
		"not a picture":     {KHQR: text},
		"theme":             {PayPal: "ann", Theme: "blue"},
		"scale":             {PayPal: "ann", Scale: 9},
		"supporter link":    {PayPal: "ann", Supporters: []Supporter{{Link: "javascript:alert(1)"}}},
		"home":              {PayPal: "ann", HomeURL: "javascript:alert(1)"},
	} {
		if _, err := New(c).Render(); err == nil {
			t.Errorf("%s works", name)
		}
	}
	if page, err := New(Config{}).Render(); err != nil || !strings.Contains(string(page), "Not open yet.") {
		t.Error("empty page", err)
	}
	if New(Config{Router: gin.New()}).Init() == nil {
		t.Error("Init without a way to pay works")
	}
	if New(Config{PayPal: "ann"}).Init() == nil {
		t.Error("Init without Router works")
	}
}

func TestChecksum(t *testing.T) {
	for _, want := range []string{address, "0xfB6916095ca1df60bB79Ce92cE3Ea74c37c5d359", "0xdbF03B407c01E7cD3CBea99509d93f8DDDC8C6FB", "0xD1220A0cf47c7B9Be7A2E6BA89F429762e7b9aDb"} {
		if got := checksum(strings.ToLower(want)); got != want {
			t.Errorf("%s, want %s", got, want)
		}
	}
}
