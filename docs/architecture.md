# Mimari

Online parti oyunları platformu. Fiziksel kart, kağıt ve kalem yerine herkes kendi telefonunu kullanır.
Sunucu **hakemdir** (authoritative): gizli bilgiler (roller, kartlar) yalnızca görmesi gereken oyuncuya gönderilir.

## Genel görünüm

```
 Telefon (React PWA / ileride Capacitor app)
   │  HTTPS  /api/*   profil, kayıt, KVKK işlemleri
   │  WSS    /ws      oda + oyun (gerçek zamanlı)
   ▼
 Go sunucu (Cloud Run)
   in-adapters ── httpapi, ws
        │
   app ─┤ UserService, RoomService
        │
   ports (arayüzler) ── UserRepo, IdentityRepo, AuthVerifier,
        │                RoomStore, EventBus, Scheduler, ContentRepo, Clock
        ▼
   out-adapters ── firestore, firebaseauth, memory, devauth, content(embed)
```

Hexagonal yapı: `internal/app` sadece `internal/ports` arayüzlerine bağımlıdır. Adapter seçimi `cmd/api/main.go` içinde
ortam değişkenleriyle yapılır.

| Port | Şimdiki adapter | İleride |
|---|---|---|
| AuthVerifier | `firebaseauth` (Google, e-posta; Apple/telefon da aynı token) · `devauth` (yerel) | başka IdP |
| UserRepo / IdentityRepo | `firestore` · `memory` | Postgres vb. |
| RoomStore | `memory` (JSON + versiyon, CAS) | Redis |
| EventBus | `memory` | Redis pub/sub |
| Scheduler | `memory` (time.AfterFunc) | Redis sorted set |
| ContentRepo | `content` (binary'ye gömülü JSON paketleri) | Firestore/GCS |

## Kimlik doğrulama

- Kayıt ve giriş istemcide Firebase Auth ile yapılır. Sunucu ID token'ı doğrular.
- Domain'de Firebase UID kullanılmaz. `identities/{provider:subject} → userId` eşlemesi tutulur, böylece auth sağlayıcısı değiştirilebilir.
- Kayıt iki adımlıdır: Firebase hesabı + `POST /api/me` (görünen ad ve aydınlatma metni onay sürümü).

## KVKK (minimum)

- Sunucu sadece şunları saklar: `users{id, displayName, createdAt, consentVersion, consentAt}` ve `identities`. E-posta ve telefon Firebase'de kalır.
- `GET /api/me/export`: verilerimi indir. `DELETE /api/me`: hesabı sil (Firebase hesabı dahil).
- Odalar bellekte tutulur ve 2 saat hareketsiz kalırsa silinir.
- Onay metni sürümü `app.ConsentVersion`. Metin değişince sürüm artırılır.
- Yayın öncesi yapılacaklar: aydınlatma metninin hukuki kontrolü, yurt dışı aktarım için standart sözleşme + Kurul bildirimi, reklam eklenirse çerez rızası.

## Gerçek zamanlı oda modeli

- Her değişiklik `oku → değiştir → CompareAndSet(version)` döngüsüyle yapılır, sonra `EventBus.Publish(code)` çağrılır.
  Yayınlanan sinyal içerik taşımaz. Her bağlantı odayı yeniden okur ve **kendi oyuncusuna özel tam görünümü** (`room` mesajı) gönderir.
  İstemci diff birleştirmez, sadece state'i değiştirir.
- **Yeniden bağlanma:** istemci kopunca kademeli artan bekleme süreleriyle (backoff) tekrar bağlanır → `auth` → `join(code)` → güncel görünüm. Kullanıcı kimliği hesaptan geldiği için ayrı bir koltuk token'ı yoktur.
- **Tekrarlanan aksiyonlar:** her aksiyonun bir `actionId`'si olur. Sunucu son 64 ID'yi tutar ve aynı ID'yi tekrar uygulamaz.
- **Bağlı olma durumu:** `Member.Conns` açık bağlantı sayısıdır. Bağlantı kopunca üye odada kalır. Sadece `leave` ile çıkar.
  Ev sahibi çıkarsa ev sahipliği çevrimiçi bir üyeye geçer. Oda boşalınca silinir.
- **Çevrimdışı oda sahibi:** oda sahibi 60 saniyeden uzun çevrimdışı kalırsa (`HostCheckAt`) oda sahipliği çevrimiçi bir üyeye geçer. Eski sahip üye olarak kalır.
- **Çevrimdışı oyuncu oyunu kilitleyemez:** oyunlar `Env.Host` ve `Env.Online` bilgilerini görür. Örneğin Yasaklı Kelime'de anlatıcıyı kendisi ya da oda sahibi atlayabilir; anlatıcı çevrimdışıysa herkes atlayabilir.
- **Zamanlayıcı:** oyun `Status().Deadline` döner. RoomService her değişiklikten sonra Scheduler'ı `Room.NextWake()` değerine (oyun deadline'ı ile oda sahibi kontrolünden hangisi erkense) ayarlar, zamanı gelince `Tick` çağrılır.
- **Ölü bağlantı tespiti (istemci):** mobil tarayıcılar ekran kilidinde soketi sessizce öldürebilir. İstemci 25 saniyede bir ping gönderir; 5 saniye içinde pong gelmezse soketi bırakıp yeniden bağlanır. Sayfa tekrar görünür olduğunda (`visibilitychange`, `pageshow`, `online`) hemen bir ping atıp 3 saniye bekler. Bağlantı kurulumu 10 saniyede tamamlanmazsa yeniden denenir.
- **Hatırlanan oda silinmişse** sessizce ana ekrana dönülür. Paylaşım linkiyle gelindiyse uyarı gösterilir.
- **Saat farkı:** `room` mesajı sunucu zamanını (`now`) taşır. İstemci geri sayımı bu farka göre düzeltir.

### Ölçekleme planı

Faz 1 (şimdi): tek Cloud Run instance'ı (`--max-instances=1`), tüm realtime adapter'lar bellekte.
Cloud Run'da bir instance en fazla 1000 eşzamanlı istek alır. Her WebSocket bir istek sayıldığı için bu ~1000 oyuncu demek.

Faz 2: `RoomStore`, `EventBus` ve `Scheduler` için Redis adapter'ları. Instance'lar durumsuz olur; her instance her odaya hizmet verebilir.
Kod değişikliği yalnızca `cmd/api` içindeki adapter seçimidir.

## WebSocket protokolü

`internal/adapters/in/ws/gateway.go` başındaki yorumda tanımlı.

## Oyun plugin'leri

**Sunucu** (`server/games/<oyun>`): `gamekit.Typed[S]` arayüzü uygulanır ve `init()` içinde `gamekit.Register(gamekit.Wrap[S](g))` çağrılır.
Ardından `games/all/all.go` dosyasına import satırı eklenir.

- `Setup / Apply / Tick`: deterministik. Zaman ve rastgelelik sadece `Env` üzerinden alınır.
- `View(state, viewer)`: oyuncuya özel, gizli bilgiler filtrelenmiş görünüm. **Gizlilik burada sağlanır.**
- `Status`: deadline ve oyunun bitip bitmediği.
- State JSON olarak saklanır. Bu sayede her RoomStore'da çalışır.

**Oyuncu ≠ telefon.** Oyun state'i her oyuncu için onu kontrol eden oda üyesini (`Ctrl[playerID] = memberID`) tutar.
Yetki kontrolü ("bu hamleyi yapan telefon bu oyuncuyu kontrol ediyor mu?") ve `View` rolleri bu eşlemeden çıkarılır. Yasaklı Kelime'deki üç mod:

| Mod | Oyuncular | Ctrl |
|---|---|---|
| `personal` | oda üyeleri, takımlar rastgele | kendisi |
| `teams` | oda sahibinin girdiği isimler (`rosters`) | takımın telefonu (`teamDevices`) |
| `single` | oda sahibinin girdiği isimler | oda sahibinin telefonu (rol: `table`) |

Aynı model ileride vampir-köylünün "tek telefon elden ele" modu için de kullanılabilir (gizli bilgiler için "telefonu X'e ver → göster" ekranlarıyla).

**İstemci** (`web/src/games/<oyun>`): `Board` (+ isteğe bağlı `Settings` ve `rules`) bileşenleri `games/registry.ts` dosyasına eklenir.

## Lisans notları

- Oyun mekanikleri serbest. İsim, kural metni, kart içerikleri ve görseller özgün olmalı.
- "Tabu/Taboo" adı kullanılmaz; kelime listeleri bizimdir (`content/packs`).
- Secret Hitler CC BY-NC-SA lisanslıdır, yani ticari kullanım yasaktır. Klonu yapılmaz; kendi gizli rol oyunumuz tasarlanır.
