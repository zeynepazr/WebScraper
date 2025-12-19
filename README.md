Web Scraper (Go + Chromedp)
Bu proje, Go programlama dili ve chromedp kütüphanesini kullanarak modern web sitelerinden veri çekmek, sayfa içeriğini analiz etmek ve görsel çıktı almak için geliştirilmiş hızlı bir araçtır.

Geleneksel HTTP istemcilerinin aksine, gerçek bir Chrome tarayıcı motoru üzerinde çalıştığı için JavaScript tabanlı içerikleri (React, Vue, vb.) sorunsuz bir şekilde işleyebilir.

🚀 Özellikler
Dinamik İçerik Desteği: JavaScript ile yüklenen içerikleri bekler ve tam HTML yapısını çeker.

Otomatik Ekran Görüntüsü: Hedef web sayfasının tam boy (full screenshot) ekran görüntüsünü alır.

Link Analizi: Sayfa içerisindeki tüm linkleri (href) otomatik olarak ayıklar ve listeler.

Dosya Çıktısı: Elde edilen verileri düzenli bir şekilde dosyalar halinde kaydeder (.html, .txt, .png).

🛠️ Kurulum
Go Yüklü Olmalıdır: Bilgisayarınızda Go'nun yüklü olduğundan emin olun.

Repoyu Klonlayın:

git clone https://github.com/zeynepazr/WebScraper.git

cd WebScraper

Bağımlılıkları Yükleyin:
go mod tidy

💻Kullanım
Programı çalıştırmak için hedef URL'yi argüman olarak vermeniz yeterlidir:
go run main.go google.com

Çıktılar
İşlem tamamlandığında proje dizininde şu dosyalar oluşacaktır:

1. site_data.html: Sayfanın o anki işlenmiş HTML içeriği.

2. screenshot.png: Sayfanın tam boyutlu ekran görüntüsü.

3. url_list.txt: Sayfada bulunan tüm linklerin numaralı listesi.

📦 Kullanılan Teknolojiler
Language: Go

Browser Driver: chromedp

Core Concepts: Context management, Headless Browser, Web Scraping.
