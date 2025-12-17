package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Kullanım: go run main.go <url>")
		return
	}

	target := os.Args[1]
	if !strings.HasPrefix(target, "http") {
		target = "https://" + target
	}

	fmt.Printf("Hedef URL: %s\n", target)
	fmt.Println("Scraping islemi basladi...")
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var html string
	var links []string
	var screenshot []byte

	err := chromedp.Run(ctx,
		chromedp.Navigate(target),
		chromedp.WaitVisible(`body`, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),
		chromedp.OuterHTML("html", &html),
		chromedp.Evaluate(`Array.from(document.links).map(a => a.href)`, &links),
		chromedp.FullScreenshot(&screenshot, 90),
	)

	if err != nil {
		log.Fatalf("Eyvah, bir şeyler ters gitti: %v", err)
	}
	_ = os.WriteFile("site_data.html", []byte(html), 0644)
	fmt.Println("HTML içerigi 'site_data.html' dosyasina kaydedildi")

	_ = os.WriteFile("screenshot.png", screenshot, 0644)
	fmt.Println("Ekran goruntusu 'screenshot.png' dosyasina kaydedildi")
	if len(links) > 0 {
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Toplam %d adet URL bulundu:\n\n", len(links)))
		for i, link := range links {
			sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, link))
		}
		_ = os.WriteFile("url_list.txt", []byte(sb.String()), 0644)
		fmt.Printf("%d adet URL 'url_list.txt' dosyasina kaydedildi\n", len(links))
	}

	fmt.Println("\nScraping islemi tamamlandi!")
}
