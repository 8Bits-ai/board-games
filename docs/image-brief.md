# Görsel üretim brief'i (tanıtım sayfaları)

Bu dosya bir yapay zekâ ajanının (ör. Antigravity + Gemini / Nano Banana) tanıtım
görsellerini **tek başına** üretip repoya doğru yere koyması için yazıldı. Sırayla uygula.

## 0. Kapsam ve kurallar (ajan için)

- **Sadece** şu yollara dosya yaz:
  - `web/public/promo/raw/` (ham üretimler)
  - `web/public/promo/` (optimize edilmiş çıktılar ve `manifest.json`, ikisini de script üretir)
  - `web/public/promo/REPORT.md` (sonunda yazacağın rapor)
- Kod dosyalarına, `package.json`'a, sunucuya, ayarlara **dokunma**. Commit / push / deploy **yapma**.
- Görsellerde **yazı, harf, rakam, logo, filigran olmayacak**. Metni uygulama ekliyor.
- **Özgünlük ve lisans:** Var olan bir filmin, oyunun ya da gerçek bir kişinin karakterine, kostümüne
  veya görünümüne benzeyen bir şey üretme. Özellikle Karasakal ve hayalet gemi hiçbir film
  karakterine veya film gemisine (ör. bilinen korsan filmleri) benzememeli. Bilinen bir kutu oyununun
  (gizli rol oyunları dahil) kart ve kutu stilini taklit etme. Benzer çıkarsa yeniden üret.
- Kan, şiddet ayrıntısı ve korku öğesi yok. Atmosfer gerilimli olabilir ama aile dostu kalmalı.

## 1. Ortak stil (her prompt'un SONUNA aynen ekle)

```
Style: moody painterly illustration, muted palette of deep ink navy (#0f1317), weathered charcoal and warm brass/gold accents (#d3a654), soft candle and lantern light, subtle paper grain, cinematic composition with generous empty dark space for text overlay, original character designs, no text, no letters, no logos, no watermark.
```

Uygulamanın teması koyu (arka plan `#0f1317`, vurgu pirinç `#d3a654`, yazı kırık beyaz `#ebe5d9`).
Görseller bu zemine oturmalı: **koyu, düşük doygunluklu, sıcak ışıklı**. Neon, mor gradyan ve parlak
"yapay zekâ" estetiği istemiyoruz.

## 2. Üretilecek görseller

Her satır için: prompt + ortak stil, belirtilen **oran**da, modelin verebildiği **en yüksek
çözünürlükte** üret. Ham dosyayı tam olarak belirtilen adla kaydet:
`web/public/promo/raw/<ad>.png` (jpg ve webp de kabul edilir).

Kompozisyon notu: ana konu **merkezden biraz aşağıda / yanda** dursun; script kenarlardan kırpabilir.
16:9 görsellerde üst-sol üçte birlik alan başlık için **boş ve koyu** kalsın.

### Kara Bayrak (gizli rollü korsan oyunu)

| Ad | Oran | Prompt |
|---|---|---|
| `kb-hero` | 16:9 | A lone wooden sailing ship on a dark night sea under heavy clouds, a single black flag on the mast barely visible, lantern light glowing from the deck, a faint island silhouette with a warm light on the far horizon, calm but tense atmosphere, wide shot, ship placed in the lower third. |
| `kb-hero-mobile` | 9:16 | Same scene as above composed vertically: tall dark sky with heavy clouds in the upper half (empty space for title), the ship small in the lower third, warm island light on the horizon. |
| `kb-table` | 16:9 | Five to six friends sitting around a wooden table at night in a cozy room, warm lamp light, faces lit with suspicion and laughter, smartphones lying face-down on the table, one person whispering to another, an old nautical map and a brass compass in the middle of the table, seen from slightly above, focus on human interaction not on screens. |
| `kb-mico` | 3:4 | Portrait of a young honest ship's deckhand, rolled-up sleeves, simple linen shirt, coil of rope on the shoulder, determined hopeful expression, small brass anchor pendant, soft teal rim light from the side, dark background. |
| `kb-korsan` | 3:4 | Portrait of a sly sailor hiding his true loyalty, half of the face in shadow, a faint smirk, a small black cloth tucked in the belt, holding a coin between fingers, muted red rim light, dark background. |
| `kb-karasakal` | 3:4 | Portrait of a feared pirate captain with a long thick black beard braided with small ribbons, wide-brimmed dark hat, eyes calm and calculating, faint smoke around him, deep red and brass accents, dark background, original character, not resembling any actor or film character. |
| `kb-liman` | 2:3 | Illustrated playing card art: a peaceful harbor at dawn, small lighthouse, calm water, moored boats, soft sea-green tones, ornate thin brass border, centered composition. |
| `kb-acikdeniz` | 2:3 | Illustrated playing card art: a stormy open sea with tall dark waves and a tiny ship in the distance, deep crimson and ink tones, ornate thin brass border, centered composition. |
| `kb-dutchman` | 16:9 | A ghostly translucent sailing ship emerging from thick fog on a dark sea, tattered pale sails, cold green-grey glow, eerie and silent, seen from the deck of another ship. Original ship design, not from any film. |
| `kb-plank` | 16:9 | Silhouette of a blindfolded sailor standing at the end of a wooden plank over dark water at night, crew silhouettes watching from the deck, lantern light, dramatic but not gory. |

Portreler (`kb-mico`, `kb-korsan`, `kb-karasakal`) **aynı oturumda arka arkaya** üretilsin:
aynı ışık yönü, aynı çerçeve (göğüs hizası), aynı arka plan tonu. Üçü yan yana durduğunda bir set
gibi görünmeli. İki kart (`kb-liman`, `kb-acikdeniz`) de aynı çerçeve (border) tasarımını paylaşmalı.

### Yasaklı Kelime (takımla kelime anlatma oyunu)

| Ad | Oran | Prompt |
|---|---|---|
| `yk-hero` | 16:9 | Friends in a living room laughing hard, one person gesturing wildly trying to describe something, two teammates leaning forward guessing, a rival player pointing playfully with a raised finger, an hourglass on the coffee table, warm evening light. |
| `yk-hero-mobile` | 9:16 | Same living-room scene composed vertically, people in the lower half, warm empty wall and lamp light in the upper half for the title. |

### Platform ana sayfası

| Ad | Oran | Prompt |
|---|---|---|
| `home-hero` | 16:9 | A cozy game night table seen from above: scattered smartphones glowing softly, snacks, tea glasses, an old map, a brass compass, an hourglass, hands of several friends reaching in, warm lamp light, inviting atmosphere. |
| `home-hero-mobile` | 9:16 | Same top-down game night table composed vertically, objects concentrated in the lower two thirds, dark wooden table surface in the upper third for the title. |

Toplam **14 görsel**.

## 3. Kalite kontrolü (her görsel için, kaydetmeden önce)

Bir görsel aşağıdakilerden birine takılırsa **yeniden üret** (en fazla 3 deneme; olmazsa en iyisini
kaydet ve raporda belirt):

- [ ] Görselde okunabilir ya da bozuk **yazı/harf/rakam/logo** var mı? → olmamalı
- [ ] Eller, parmaklar ve yüzler bozuk mu (fazla parmak, erimiş yüz)? → olmamalı
- [ ] Bilinen bir film, oyun karakteri ya da ünlü kişiye benziyor mu? → benzememeli
- [ ] Palet koyu, sıcak ve düşük doygunlukta mı? Neon veya mor yok mu?
- [ ] 16:9 / 9:16 görsellerde başlık için boş, koyu alan var mı?
- [ ] Kan veya korkutucu ayrıntı yok mu?

## 4. Optimize et

Ham görseller hazır olunca **repo kökünden** çalıştır:

```bash
bash scripts/optimize-promo.sh
```

Script her görseli, uygulamanın kullandığı tam boyutlara (WebP, merkezden kırpılmış) çevirir ve
`web/public/promo/manifest.json` dosyasını yazar. Eksik ham görsel varsa sonda listeler.
ImageMagick gerekir (`magick`; bu makinede kurulu). Boyutlar script'in başındaki tabloda;
**değiştirme**.

Beklenen çıktı örneği: `web/public/promo/kb-hero-1920.webp`, `kb-hero-960.webp`, …
Hedef dosya boyutu: hero ≤ 350 KB, portre/kart ≤ 180 KB. Aşan varsa, görsel çok gürültülüdür
(ince doku, kumlanma). Daha sade bir versiyonunu üretmeyi dene.

## 5. Rapor

`web/public/promo/REPORT.md` dosyasına şunu yaz:

- Üretilen görseller listesi (ad, kaç denemede, kullanılan model)
- Her görsel için **kullandığın son prompt** (değiştirdiysen)
- Kalite kontrolünden kalan şüpheli noktalar (ör. "kb-table: arka plandaki kişinin eli hafif bozuk")
- `scripts/optimize-promo.sh` çıktısının son satırları (dosya boyutları, eksikler)

Raw klasörü (`web/public/promo/raw/`) git'e ve deploy'a girmez; optimize edilmiş `.webp` dosyaları
ve `manifest.json` girer.

## 6. Bu görseller nerede kullanılacak (bilgi için; ajan kod yazmayacak)

- Oyun tanıtım sayfası `/oyun/kara-bayrak`: hero, masa sahnesi, rol portreleri, iki kart, Uçan
  Hollandalı ve tahta sahneleri "nasıl oynanır" adımlarında.
- Yasaklı Kelime tanıtım sayfası ve ana sayfa: kendi hero görselleri.
- Lobideki oyun kartları ve oyun içindeki rol pop-up'ı: küçük boyutlu varyantlar.

Bu kısmı görseller geldikten sonra Claude Code entegre edecek (`manifest.json` üzerinden).
