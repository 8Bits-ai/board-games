# Tanıtım Görselleri Üretim Raporu

Tarih: 2026-12-06  
Kaynak brief: `docs/image-brief.md`

## 1. Üretilen görseller özeti

Tüm görseller Antigravity `image-generator` alt ajanı (yerleşik `generate_image` aracı; araç yanıtında altta yatan model kimliği açıkça dönmemektedir) kullanılarak üretildi. Toplam 14 görselden **13'ü** üretilip optimize edildi; 14. görsel (`home-hero-mobile`) ve `yk-hero-mobile` 2. denemesi, görsel üretim modelinin saatlik/5 saatlik kotasının dolması (`ResourceExhausted / HTTP 429 — kota ~5 saat sonra yenilenecek`) nedeniyle üretilemedi.

| Ad | Oran | Durum | Deneme | Ham dosya | Kullanılan araç / model |
|---|---|---|---|---|---|
| `kb-hero` | 16:9 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/kb-hero.jpg` (1376×768) | Antigravity `generate_image` (model ID açık değil) |
| `kb-hero-mobile` | 9:16 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/kb-hero-mobile.jpg` (768×1376) | Antigravity `generate_image` (`kb-hero` referanslı) |
| `kb-table` | 16:9 | Üretildi & optimize edildi | 2 | `web/public/promo/raw/kb-table.jpg` (1376×768) | Antigravity `generate_image` |
| `kb-mico` | 3:4 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/kb-mico.jpg` (896×1200) | Antigravity `generate_image` (portre seti 1/3) |
| `kb-korsan` | 3:4 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/kb-korsan.jpg` (896×1200) | Antigravity `generate_image` (portre seti 2/3) |
| `kb-karasakal` | 3:4 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/kb-karasakal.jpg` (896×1200) | Antigravity `generate_image` (portre seti 3/3) |
| `kb-liman` | 2:3 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/kb-liman.png` (848×1264) | Antigravity `generate_image` (kart seti 1/2) |
| `kb-acikdeniz` | 2:3 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/kb-acikdeniz.png` (848×1264) | Antigravity `generate_image` (kart seti 2/2, `kb-liman` referanslı) |
| `kb-dutchman` | 16:9 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/kb-dutchman.jpg` (1376×768) | Antigravity `generate_image` |
| `kb-plank` | 16:9 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/kb-plank.jpg` (1376×768) | Antigravity `generate_image` |
| `yk-hero` | 16:9 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/yk-hero.jpg` (1376×768) | Antigravity `generate_image` |
| `yk-hero-mobile` | 9:16 | Üretildi & optimize edildi (kısmi notlu) | 1 (2. deneme HTTP 429) | `web/public/promo/raw/yk-hero-mobile.jpg` (768×1376) | Antigravity `generate_image` (`yk-hero` referanslı) |
| `home-hero` | 16:9 | Üretildi & optimize edildi | 1 | `web/public/promo/raw/home-hero.jpg` (1376×768) | Antigravity `generate_image` |
| `home-hero-mobile` | 9:16 | **Eksik (kota doldu)** | 0 (HTTP 429) | — | Kota sıfırlandıktan sonra üretilmeli |

---

## 2. Kullanılan son prompt'lar

Her prompt'un sonuna brief'teki ortak stil satırı aynen eklendi:
> `Style: moody painterly illustration, muted palette of deep ink navy (#0f1317), weathered charcoal and warm brass/gold accents (#d3a654), soft candle and lantern light, subtle paper grain, cinematic composition with generous empty dark space for text overlay, original character designs, no text, no letters, no logos, no watermark.`

Üretimde brief prompt'larına eklenen netleştirici detaylar (ör. üst-sol boş alan vurgusu, pusula/harita/telefonların yazısız olması, portre/kart seti tutarlılığı):

- **`kb-hero` (16:9):**
  `A lone wooden sailing ship on a dark night sea under heavy clouds, a single black flag on the mast barely visible, lantern light glowing from the deck, a faint island silhouette with a warm light on the far horizon, calm but tense atmosphere, wide shot, ship placed in the lower third. Upper-left third kept dark and empty for title text overlay. Original historical sailing ship design, not resembling any movie ship.` + ortak stil
- **`kb-hero-mobile` (9:16, `kb-hero` referanslı):**
  `Same scene as above composed vertically: tall dark sky with heavy clouds in the upper half (generous empty dark space for title), the lone wooden sailing ship with a faint black flag and glowing deck lanterns small in the lower third on a dark night sea, faint island silhouette with warm light on the far horizon, calm but tense atmosphere. Original ship design, not from any film.` + ortak stil
- **`kb-table` (16:9, 2. deneme):**
  `Five to six friends sitting around a wooden table at night in a cozy dimly lit room, warm lamp light, faces lit with playful suspicion and laughter, smartphones lying face-down on the table (dark blank backs, no logos), one person leaning in whispering to another, an old weathered nautical map (pure abstract coastline lines with NO text or letters) and a simple brass compass (no letters) in the middle of the table, seen from slightly above, focus on human interaction not on screens, darker empty shadow space in the upper-left corner for text overlay.` + ortak stil
  *(Not: 1. denemede sol üst köşede doğal olmayan koyu bir boya lekesi oluştuğu için 2. denemede yenilendi; 2. deneme temiz ahşap oda duvarı ile geçti.)*
- **`kb-mico` (3:4, portre seti 1/3):**
  `Chest-up portrait of a young honest ship's deckhand, rolled-up sleeves, simple linen shirt, coil of rope on the shoulder, determined hopeful expression, small plain brass anchor pendant, soft muted teal rim light from the side, dark ink navy charcoal background, centered slightly below top edge with breathing room above head.` + ortak stil
- **`kb-korsan` (3:4, portre seti 2/3):**
  `Chest-up portrait of a sly sailor hiding his true loyalty, half of the face in shadow, a faint smirk, a small plain black cloth tucked in the belt, holding a plain weathered brass coin between cleanly drawn natural fingers, muted deep red rim light from the side, dark ink navy charcoal background, matching the framing and style of the deckhand portrait.` + ortak stil
- **`kb-karasakal` (3:4, portre seti 3/3):**
  `Chest-up portrait of a feared pirate captain with a long thick black beard braided with small dark ribbons, wide-brimmed dark weathered hat, eyes calm and calculating, faint wisps of lantern smoke around him, muted deep red and warm brass accents, dark ink navy charcoal background, original character design completely distinct from any actor or film pirate captain, matching the framing and style of the previous two portraits.` + ortak stil
- **`kb-liman` (2:3, kart seti 1/2):**
  `Illustrated playing card art: a peaceful harbor at dawn, small stone lighthouse, calm dark-teal water, moored wooden boats, soft muted sea-green and warm golden dawn tones, surrounded by an elegant ornate thin antique brass border frame on a deep ink navy edge, centered composition, completely text-free with no title banner or numbers.` + ortak stil
- **`kb-acikdeniz` (2:3, kart seti 2/2, `kb-liman` referanslı):**
  `Illustrated playing card art sharing the exact same ornate thin antique brass border frame and deep ink navy outer edge as the harbor card: a stormy open sea with tall dark rolling waves and a tiny wooden sailing ship in the distance, deep muted crimson and ink navy tones with warm lantern glimmer, centered composition, completely text-free with no title banner or numbers.` + ortak stil
- **`kb-dutchman` (16:9):**
  `A ghostly translucent historical wooden sailing ship emerging from thick swirling fog on a dark night sea, tattered pale sails, soft cold muted green-grey ghostly glow, eerie and silent, viewed from the wooden deck railing of another ship in the lower foreground, dark empty foggy sky in the upper-left third for text overlay. Completely original traditional tall-ship silhouette, NOT resembling any movie ghost ship (no barnacle monsters, no movie ship bow).` + ortak stil
- **`kb-plank` (16:9):**
  `Dramatic silhouette of a blindfolded sailor standing at the end of a wooden plank extending over dark calm night water, ship crew silhouettes watching from the wooden deck on the right side, warm hanging brass lantern light illuminating the mist, generous dark empty night sky in the upper-left third for text overlay, dramatic and tense theatrical atmosphere but completely family-friendly and not gory or violent.` + ortak stil
- **`yk-hero` (16:9):**
  `Friends in a cozy dimly lit living room laughing hard at night, one person gesturing enthusiastically trying to describe something, two teammates leaning forward eagerly guessing, a rival player pointing playfully with a raised finger, a classic brass-and-glass hourglass on the wooden coffee table, warm evening table-lamp light, main group placed slightly lower-right so the upper-left third has generous dark moody shadowed wall space for title text overlay.` + ortak stil
- **`yk-hero-mobile` (9:16, `yk-hero` referanslı):**
  `Same cozy living-room game night scene composed vertically: the laughing friends gesturing, guessing, and playfully pointing around the coffee table with the brass hourglass in the lower half, and a tall dark moody dimly lit wall with soft warm lamp glow in the upper half providing generous empty dark space for a title.` + ortak stil
- **`home-hero` (16:9):**
  `A cozy game night dark wooden table seen from directly above: scattered smartphones glowing softly with abstract warm dark light (NO readable UI, NO text, NO icons), small bowls of snacks, Turkish-style curved glass tea cups with dark amber tea, an old nautical map (pure coastline lines, NO text or labels), a plain antique brass compass (NO letters), a brass-and-glass hourglass, natural hands of several friends reaching in from the bottom and right edges, warm overhead lamp pool of light, inviting atmosphere. Keep the upper-left third darker and clear dark wood surface for title text overlay.` + ortak stil
- **`home-hero-mobile` (9:16 — üretilemedi, önerilen hazır prompt):**
  `Same top-down game night dark wooden table composed vertically: scattered softly glowing blank smartphones (no readable screens, no text, no icons), small bowls of nuts and snacks, Turkish curved glass tea cups with amber tea, an old nautical map (pure coastline lines, NO text or labels), a plain antique brass compass (NO letters), a brass-and-glass hourglass, warm glowing candles, and friends' natural hands reaching in from the bottom and side edges — all objects concentrated in the lower two thirds of the frame, leaving a generous clean dark shadowed wooden plank table surface in the upper third completely empty for title text overlay.` + ortak stil

---

## 3. Kalite kontrolü notları ve şüpheli noktalar

Tüm 13 üretilen görsel tek tek görsel olarak incelendi:
- **Yazı / harf / rakam / logo / filigran:** 13 görselin hiçbirinde yok (haritalar, pusulalar, kartlar, madeni para, kolye, bayrak ve telefon ekranları tamamen yazısız/logosuz).
- **Özgünlük & aile dostu ton:** Karasakal, Uçan Hollandalı ve diğer tüm karakter/gemi/kart tasarımları özgün; kan, şiddet veya korku öğesi yok.
- **Palet & boşluk:** Koyu mürekkep laciverti / kömür tonları ve sıcak pirinç/lamba ışığı tüm sette tutarlı; neon veya mor gradyan yok. 16:9 ve 9:16 görsellerde başlık için koyu boş alan ayrıldı.
- **Set tutarlılığı:**
  - `kb-mico`, `kb-korsan`, `kb-karasakal`: aynı oturumda arka arkaya üretildi; ışık yönü (sağdan rim ışığı, sol önden sıcak ışık), göğüs hizası kadraj ve koyu arka plan tonu uyumlu. *(Küçük not: `kb-mico` arka planında çok hafif koyu gemi güvertesi/halat dokusu varken `kb-korsan` ve `kb-karasakal` düz koyu arka plana sahip; yine de ton olarak yan yana çok uyumlu.)*
  - `kb-liman` ve `kb-acikdeniz`: birebir aynı ince pirinç çerçeve ve köşe süslemelerini paylaşıyor. Ham JPEG çıktılarında yuvarlatılmış kart köşelerinin dışında kalan ufak beyaz üçgenler, koyu tema zemini (`#0f1317`) üzerinde parlama yapmaması için ham PNG'de kartın kendi koyu kenar rengiyle (`#0D141A` / `#0C151C`) temizlendi.
- **Kalan şüpheli noktalar / eksikler:**
  - **`yk-hero-mobile`:** Sağ kenardaki el kol hareketiyle anlatan kadın kadrajın dışında kalmış; yalnızca sağ kenardan giren eli görünüyor. 3 arkadaş, kum saati, sıcak lamba ışığı ve üst yarıdaki boş koyu duvar temiz; ancak tüm 4 arkadaşın kadraja sığması için 2. deneme istendiğinde kota (`HTTP 429`) dolduğu için 1. deneme kaydedildi. Kota sıfırlandığında istenirse yeniden üretilebilir.
  - **`home-hero-mobile`:** Görsel üretim kotası (`HTTP 429: ResourceExhausted`, ~5 saatlik yenilenme süresi) dolduğu için üretilemedi. Kota açıldığında `web/public/promo/raw/home-hero.jpg` referans verilerek tek görsel üretilip `bash scripts/optimize-promo.sh` yeniden çalıştırılmalıdır.
  - **`home-hero`:** Sol alttaki ince belli çay bardağında küçük bir cam kulp görülüyor (anatomik veya metin hatası değil, küçük stil detayı).
  - **Ham çözünürlükler:** `generate_image` aracı 16:9 için `1376×768`, 9:16 için `768×1376`, 3:4 için `896×1200`, 2:3 için `848×1264` çözünürlük üretti; `optimize-promo.sh` bu ham dosyalardan hedef WebP boyutlarını oluşturdu. Tüm WebP çıktıları hedef boyut sınırlarının (`hero ≤ 350 KB`, `portre/kart ≤ 180 KB`) oldukça altında kaldı.

---

## 4. `scripts/optimize-promo.sh` çıktısı

```text
  web/public/promo/kb-hero-1920.webp     41 KB
  web/public/promo/kb-hero-960.webp     18 KB
  web/public/promo/kb-hero-mobile-1080.webp     37 KB
  web/public/promo/kb-hero-mobile-720.webp     23 KB
  web/public/promo/kb-table-1600.webp     81 KB
  web/public/promo/kb-table-800.webp     36 KB
  web/public/promo/kb-mico-900.webp     40 KB
  web/public/promo/kb-mico-450.webp     16 KB
  web/public/promo/kb-korsan-900.webp     30 KB
  web/public/promo/kb-korsan-450.webp     12 KB
  web/public/promo/kb-karasakal-900.webp     44 KB
  web/public/promo/kb-karasakal-450.webp     18 KB
  web/public/promo/kb-liman-800.webp     42 KB
  web/public/promo/kb-liman-400.webp     15 KB
  web/public/promo/kb-acikdeniz-800.webp     31 KB
  web/public/promo/kb-acikdeniz-400.webp     12 KB
  web/public/promo/kb-dutchman-1600.webp     52 KB
  web/public/promo/kb-dutchman-800.webp     22 KB
  web/public/promo/kb-plank-1600.webp     44 KB
  web/public/promo/kb-plank-800.webp     18 KB
  web/public/promo/yk-hero-1920.webp     77 KB
  web/public/promo/yk-hero-960.webp     35 KB
  web/public/promo/yk-hero-mobile-1080.webp     56 KB
  web/public/promo/yk-hero-mobile-720.webp     35 KB
  web/public/promo/home-hero-1920.webp    128 KB
  web/public/promo/home-hero-960.webp     58 KB
manifest: web/public/promo/manifest.json
Eksik ham görseller (1): home-hero-mobile
```
