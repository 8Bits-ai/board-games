# Oyun Gecesi (çalışma adı)

Kağıt, kalem ve kart gerektirmeyen online parti oyunları. Herkes kendi telefonundan katılır.
Mimari için: [docs/architecture.md](docs/architecture.md)

```
server/   Go API + WebSocket (hexagonal, oyunlar plugin)
web/      React + TypeScript + Vite + Tailwind (mobil öncelikli PWA)
```

## Yerelde çalıştırma (Firebase gerekmez)

```bash
cp web/.env.example web/.env.local     # VITE_AUTH_MODE=dev
cd web && npm install && cd ..
make dev-server    # terminal 1  → :8080 (sahte giriş, bellek içi kullanıcılar)
make dev-web       # terminal 2  → :5173
```

Telefondan denemek için Vite'ın verdiği ağ adresini (`http://192.168.x.x:5173`) aç. Yasaklı Kelime en az 4 kişi gerektirir;
tek başına denemek için farklı tarayıcı profillerinde farklı isimlerle giriş yapabilirsin.

Testler: `make test`

## Firebase kurulumu

1. [Firebase Console](https://console.firebase.google.com) → mevcut GCP projeni seç.
2. **Authentication → Sign-in method:** *Google* ve *E-posta/Şifre* sağlayıcılarını aç.
3. **Authentication → Settings → Authorized domains:** oyunun yayınlanacağı alan adını ekle (örn. `oyun.alanadin.com`).
4. **Project settings → Your apps → Web app** oluştur ve config değerlerini `web/.env.production` dosyasına yaz:
   ```
   VITE_AUTH_MODE=firebase
   VITE_FIREBASE_API_KEY=...
   VITE_FIREBASE_AUTH_DOMAIN=<proje>.firebaseapp.com
   VITE_FIREBASE_PROJECT_ID=<proje>
   VITE_FIREBASE_APP_ID=...
   ```
   (Bu değerler gizli değildir, tarayıcıya zaten gönderilir.)
5. **Firestore:** *Native mode* veritabanı oluştur (bölge: `europe-west1`).

## Cloud Run'a deploy

Proje: `board-games-516903` (faturalandırma: `yasintuncerr`). Kurulumu yapılanlar:
Run, Cloud Build, Artifact Registry, Firestore (`(default)`, `europe-west1`), Firebase, Identity Toolkit API'leri;
`oyun-run` servis hesabı (`datastore.user`, `firebaseauth.admin`, `logging.logWriter`); compute hesabına `run.builder` (kaynaktan build için).
Web'in Firebase ayarları `web/.env.production` içinde.

```bash
PROJECT=board-games-516903
gcloud run deploy oyun --source . --project $PROJECT --region europe-west1 \
  --service-account oyun-run@$PROJECT.iam.gserviceaccount.com \
  --allow-unauthenticated \
  --max-instances 1 --concurrency 1000 --timeout 3600 \
  --cpu 1 --memory 512Mi \
  --set-env-vars GCP_PROJECT=$PROJECT,AUTH_MODE=firebase,USER_STORE=firestore,ALLOWED_ORIGINS=oyun.alanadin.com
```

### Alan adını bağlama

Firebase Hosting WebSocket'i proxy'lemediği için alan adı doğrudan Cloud Run'a bağlanır:

```bash
gcloud beta run domain-mappings create --service oyun --domain oyun.alanadin.com --region europe-west1
```

Komutun verdiği DNS kaydını (`CNAME → ghs.googlehosted.com`) alan adı panelinde ekle. SSL sertifikası otomatik gelir (15 dk – birkaç saat sürebilir).

## Ortam değişkenleri (sunucu)

| Değişken | Değer | Açıklama |
|---|---|---|
| `AUTH_MODE` | `firebase` \| `dev` | `dev` herkesin giriş yapmasına izin verir, **production'da kullanma** |
| `USER_STORE` | `firestore` \| `memory` | |
| `GCP_PROJECT` | proje id | firebase/firestore için |
| `STATIC_DIR` | yol | build edilmiş web (Docker'da `/web`) |
| `ALLOWED_ORIGINS` | `host1,host2` | WebSocket origin izinleri |
| `PORT` | `8080` | |

## Yeni oyun ekleme

1. `server/games/<oyun>/`: `gamekit.Typed[State]` arayüzünü uygula, `init()` içinde kaydet, `games/all/all.go` dosyasına import ekle.
2. `web/src/games/<oyun>/`: `Board` (+ `Settings`, `rules`) yaz, `web/src/games/registry.ts` dosyasına ekle.
3. Kelime veya rol paketi gerekiyorsa `server/internal/adapters/out/content/packs/<paket>.json`.
