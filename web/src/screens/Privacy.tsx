import { APP_NAME } from '../components/ui'

// TASLAK — yayına almadan önce hukuki kontrol gerekli.
export function PrivacyText() {
  return (
    <div className="space-y-3 text-sm leading-relaxed text-mute">
      <p className="font-semibold text-ink">KVKK Aydınlatma Metni (taslak)</p>
      <p>
        {APP_NAME} olarak 6698 sayılı KVKK kapsamında veri sorumlusu sıfatıyla aşağıdaki verilerini işliyoruz:
      </p>
      <ul className="list-disc space-y-1 pl-5">
        <li>
          <b>Hesap:</b> görünen adın, kayıt ve onay tarihlerin. E-posta adresin yalnızca kimlik doğrulama sağlayıcımızda
          (Google Firebase) tutulur.
        </li>
        <li>
          <b>Oyun:</b> girdiğin odalar ve oyun hamlelerin; odalar 2 saat hareketsizlikten sonra silinir.
        </li>
      </ul>
      <p>
        <b>Amaç ve hukuki sebep:</b> hizmetin sunulması (sözleşmenin ifası, KVKK m.5/2-c). Verilerin pazarlama amacıyla
        kullanılmaz ve satılmaz.
      </p>
      <p>
        <b>Aktarım:</b> sunucularımız ve kimlik doğrulama hizmetimiz Google Cloud üzerinde, yurt dışında bulunabilir.
      </p>
      <p>
        <b>Hakların (KVKK m.11):</b> verilerine erişme, indirme, düzeltme ve hesabını silme işlemlerini uygulama
        içindeki <i>Hesabım</i> ekranından yapabilirsin.
      </p>
    </div>
  )
}
