// Demo of support-me: go run ./example, then open http://127.0.0.1:8178
package main

import (
	"bytes"
	_ "embed"
	"html/template"
	"image"
	"image/png"
	"log"
	"net/http"
	"os"
	"path/filepath"

	supportme "github.com/SORNISITH/support-me"
	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var pageText string

var page = template.Must(template.New("page").Parse(pageText))

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// demoKHQR [Private]: writes a small placeholder PNG so the example needs no external files.
func demoKHQR(dir string) (string, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 128, 128))); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "khqr.png")
	return path, os.WriteFile(path, buf.Bytes(), 0o600)
}

func main() {
	dir, err := os.MkdirTemp("", "support-me-example-")
	check(err)
	defer os.RemoveAll(dir)
	khqrPath, err := demoKHQR(dir)
	check(err)

	r := gin.New()
	check(themeui.New(themeui.Config{Router: r, Pick: func(c *gin.Context) themeui.Theme {
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		return theme
	}}).Init())
	r.GET("/", func(c *gin.Context) {
		if name, set := c.GetQuery("theme"); set {
			if theme, ok := themeui.Find(name); ok {
				c.SetCookie("theme", theme.Name, 0, "/", "", false, true)
			} else {
				c.SetCookie("theme", "", -1, "/", "", false, true)
			}
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(c.Writer, gin.H{"Themes": themeui.Themes, "Theme": theme}); err != nil {
			log.Print(err)
		}
	})
	check(supportme.New(supportme.Config{
		Router:  r,
		Prefix:  "/support-me",
		Name:    "Demo Creator",
		KHQR:    khqrPath,
		PayPal:  "democreator",
		Bitcoin: "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq",
		Crypto:  "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed",
		Solana:  "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
		Supporters: []supportme.Supporter{
			{Name: "Ann", Date: "2026-12-30", Way: "KHQR", Amount: "$5.00", Ref: "TX-1042"},
			{Date: "2026-12-29", Way: "PayPal", Amount: "$10.00"},
		},
	}).Init())
	check(r.Run("127.0.0.1:8178"))
}
