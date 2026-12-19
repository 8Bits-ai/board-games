# Yapılacaklar

> 2026-12-19: 1–4 yapıldı (oturma sırası, dürbün hatırlatması, çapraz döngü, adil dağıtım).
> Adil dağıtım kural değil ağırlık: son oyunlarda korsan tarafında olanın ihtimali düşer
> (5 kişide aynı Karasakal %20 → ~%12), kimse dışlanmaz. Test: `internal/app/fairdeal_test.go`.

## Kara Bayrak (2026-12-15'te not alındı)

### 1. Lobide oturma sırası
Oda sahibi lobide oyuncuları masadaki oturma sırasına göre dizebilsin (sürükle-bırak ya da
yukarı/aşağı). Kaptanlık bu sırayla döner.

- Şu an: `Setup` koltukları rastgele karıştırıyor (`server/games/blackflag/game.go`,
  `env.Rand.Shuffle(n, … s.Seats …)`), lobideki sıra dikkate alınmıyor.
- Yapılacak: sıra lobi ayarlarında (ya da oda üyelerinin sırasında) tutulsun; `Setup` bu sırayı
  kullansın. Roller yine rastgele dağıtılır, sadece koltuk sırası sabitlenir.
  İlk kaptan rastgele seçilebilir.

### 2. Dürbün: sıradaki kaptanı hatırlat
Dürbün kullanan kaptan destenin üstündeki 3 karta bakıyor. Bu 3 kart bir sonraki seçilen kaptana
gidecek. Pop-up "Sıradaki kaptan: X" desin ki kaptan bunu bilerek blöf yapabilsin.

- Not: sıradaki kaptan, koltuk sırasında bir sonraki *canlı* oyuncu. Oylama reddedilirse kartlar
  ondan sonrakine kayabilir; metin bunu da söylesin ("Seçim reddedilirse kartlar sonrakine geçer").

### 3. Çapraz döngü (bug)
A kaptan, B dümenci. Sonraki tur B kaptan olunca A'yı dümenci gösterebiliyor; ikisi sırayla
birbirini seçerek oyunu kilitliyor.

- Sebep: `eligible()` önceki kaptanı sadece 5'ten fazla canlı oyuncu varken hariç tutuyor
  (`if alive > 5 { prevCap = s.PrevCaptain }`). 5 kişilik oyunda bu döngü serbest.
- Öneri: önceki kaptan her oyuncu sayısında dümenci olamasın (önceki dümenci zaten olamıyor).
  Aday kalmazsa mevcut gevşetme (`strict=false`) devreye girer.
- Test: 5 kişilik oyunda A→B kabul, ardından B kaptan olduğunda A seçilemez.
- Rehber ve PDF'teki "Son dümenci (5'ten fazla kişi varsa son kaptan da)" cümlesini güncelle.

### 4. "Korsan ve Karasakal üst üste aynı kişiler çıkıyor" (2026-12-15 araştırıldı)
Kullanıcı birkaç oyunda 3–4 kez üst üste aynı kişilerin korsan/Karasakal olduğunu gördü.

Araştırma sonucu: **rastgelelikte hata yok.**
- Rastgelelik: oda kurulurken `Seed = mrand.Int64()`, her işlemde
  `mrand.NewPCG(Seed, Version)` (`internal/app/rooms.go`). Her yeni oyun farklı `Version` ile
  kuruluyor; istemci rol bilgisini saklamıyor ("Tekrar oyna" doğrudan `start` gönderiyor).
- Ölçüm (gerçek `RoomService`, 5 oyuncu, 50 oda × 40 tekrar = 2000 oyun):
  - Karasakal sayıları: 391 / 407 / 391 / 400 / 411 (beklenen ~400). Dengeli.
  - Bir önceki oyunla aynı Karasakal+Korsan ikilisi: %4,9 (beklenen %5,0).
  - 20 olası ikilinin hepsi çıktı.
- Neden öyle hissettiriyor: 5 kişide korsan tarafı 2 kişi, yani herkes her oyunda %40 ihtimalle
  korsan tarafında. Biri 3 oyun üst üste korsan tarafında olma ihtimali %6,4; 5 kişiden en az
  birinin buna denk gelmesi yaklaşık %28. Küçük masada sık yaşanan bir tesadüf.

Öneri (özellik): **adil dağıtım.** Oda son oyunun korsan tarafını hatırlasın, bir sonraki
oyunda aynı kişilerin korsan tarafına düşme ihtimali düşürülsün (ör. ağırlıklı çekiliş ya da
son oyunda Karasakal olan tekrar Karasakal olamaz). Rol bilgisi oyun bitince zaten açık
olduğu için gizlilik sorunu yok. Lobide "Adil dağıtım" ayarı olarak açılıp kapatılabilir.
