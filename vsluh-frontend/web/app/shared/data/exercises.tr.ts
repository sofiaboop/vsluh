// Exercise library texts. Rules (thresholds, sets, periods) live in the backend library.json.
import type { ExerciseTexts } from '~/shared/lib/exercises'

export const EXERCISES_TR: ExerciseTexts = {
  problems: {
    fillers: {
      title: 'Dolgu kelimeleri',
      description:
        '“Şey”, “yani”, “işte”, “hani” beynin bir sonraki düşünceyi aradığı boşlukları doldurur. Dinleyen bunları sandığından daha sık duyar ve cevabındaki özgüvene inanmayı bırakır.',
      unit: '100 kelimede',
    },
    repeats: {
      title: 'Kelime tekrarları',
      description:
        'Aynı kelime art arda birkaç kez geçer. Konuşma yoksul görünür, düşünce ise doğru olsa bile yerinde sayıyormuş gibi gelir.',
      unit: '100 kelimede',
    },
    pauses: {
      title: 'Uzun duraklamalar',
      description:
        'Düşüncenin ortasında bir buçuk saniyeden uzun duruşlar. Kısa bir duraklama dikkati tutar, uzun olanı ise ipin ucunu kaçırmışsın gibi duyulur.',
      unit: 'dakikada',
    },
    pace_fast: {
      title: 'Fazla hızlı tempo',
      description:
        'Dakikada 170 kelimeden fazla: dinleyen düşünceye yetişemez, kelime sonları yutulur ve heyecanın daha çok duyulur.',
      unit: 'dakikada kelime',
    },
    pace_slow: {
      title: 'Fazla yavaş tempo',
      description: 'Dakikada 95 kelimeden az: sen düşünceni bitirmeden dinleyenin dikkati dağılır.',
      unit: 'dakikada kelime',
    },
    short: {
      title: 'Kısa cevaplar',
      description:
        'Cevap yarım dakika dolmadan biter. Düşünce gelişmeye fırsat bulamaz: ne örnek vardır ne de sonuç.',
      unit: 'saniye konuşma',
    },
  },
  exercises: {
    'pause-instead': {
      title: 'Dolgu kelimesi yerine duraklama',
      summary: 'Eskiden “şey” ve “yani” dediğin yerlerde susmayı öğretir.',
      when: 'Cevabında her 100 kelimede 4 veya daha fazla dolgu kelimesi olduğunda.',
      steps: [
        'Herhangi bir konu seç ve 30 saniye konuş.',
        'Her tamamlanan düşünceden sonra bir nefeslik duraklama yap.',
        '“Şey” demek üzere olduğunu hissettin mi? Ağzını kapat ve bir sonraki kelime gelene kadar sus.',
      ],
      prompt: '30 saniye konuş. Her düşünceden sonra “şey” ve “işte” yerine bir nefes al.',
    },
    'banned-word': {
      title: 'Yasaklı kelime',
      summary: 'Bir dakika boyunca konuşurken en sık kullandığın dolgu kelimesini kapatır.',
      when: 'İlk alıştırma işe yaramadığında ve hâlâ çok dolgu kelimesi olduğunda.',
      steps: [
        'Analizde en sık kullandığın dolgu kelimesinin hangisi olduğuna bak.',
        'Bir konu hakkında bir dakika konuş ve onu bir kez bile söyleme.',
        'Ağzından kaçtı mı? Durma, sadece bir sonraki cümleye daha yavaş başla.',
      ],
      prompt: 'Ana dolgu kelimen olmadan bir dakika konuş. Ağzından kaçtı mı? Daha yavaş devam et.',
    },
    'filler-count': {
      title: 'Kaydet ve say',
      summary: 'Kulağını dolgu kelimelerine alıştırır: onları söylemeden önce fark etmeye başlarsın.',
      when: 'Dolgu kelimeleri birkaç hafta üst üste devam ettiğinde.',
      steps: [
        'Telefonuna gününü anlatan bir dakikalık bir kayıt yap.',
        'Dinle ve her “şey”, “yani” ve “işte”yi say.',
        'Sayıyı not et ve ertesi gün tekrarla. Hedef: her seferinde daha az.',
      ],
      prompt: '',
    },
    synonyms: {
      title: 'Anında eş anlamlılar',
      summary: 'Kelime dağarcığını o anda genişletir: hiçbir kelime iki kez geçmez.',
      when: 'Cevabında 100 kelimede 3 veya daha fazla tekrar olduğunda.',
      steps: [
        'Bir konu hakkında 45 saniye konuş.',
        'Her isim ve fiil yalnızca bir kez.',
        'İkinci kullanımda eş anlamlı bir kelime ya da zamir bul veya cümleyi yeniden kur.',
      ],
      prompt: '45 saniye konuş ve hiçbir önemli kelimeyi tekrarlama.',
    },
    'synonym-chain': {
      title: 'Eş anlamlılar zinciri',
      summary: 'Beynin sohbet sırasında yedek kelime çektiği dağarcığı çalıştırır.',
      when: 'Çevrimiçi alıştırmadan sonra tekrarlar sürdüğünde.',
      steps: [
        'Basit bir kelime seç: “iyi”, “yapmak”, “söylemek”.',
        'Bir dakika içinde yüksek sesle olabildiğince çok eş anlamlı kelime söyle.',
        'Her gün yeni bir kelime; en iyi beş eş anlamlıyı not et.',
      ],
      prompt: '',
    },
    'answer-frame': {
      title: 'Cevap iskeleti',
      summary: 'Düşüncene dayanak verir, böylece durup devamını aramak zorunda kalmazsın.',
      when: 'Dakikada 3 veya daha fazla uzun duraklama olduğunda.',
      steps: [
        'Bir tezle başla: ne düşündüğünü anlatan tek bir cümle.',
        'Hayattan ya da gördüğün bir şeyden örnek ver.',
        'Bir sonuçla bitir: “bu yüzden…” ya da “işte bu nedenle…”.',
      ],
      prompt: 'Tez → örnek → sonuç. Uzun duraklamalar olmadan 45 saniye.',
    },
    associations: {
      title: 'Durmadan çağrışımlar',
      summary: 'Kafanı takılmadan bir sonraki kelimeyi bulmaya alıştırır.',
      when: 'İskelet işe yaramadığında ve duraklamalar hâlâ uzun olduğunda.',
      steps: [
        'Bir konu söyle ve 30 saniye boyunca onunla ilgili aklına gelen her şeyi anlat.',
        'Kendini yargılama ve düzeltme: önemli olan susmamak.',
        'Kafan boş mu kaldı? Şu anda gördüğün şeyi anlat ve konuya geri dön.',
      ],
      prompt: 'Konuyla ilgili 30 saniye çağrışım. Önemli olan susmamak.',
    },
    'object-story': {
      title: 'Bir nesnenin hikâyesi',
      summary: 'Hazırlık yapmadan her şey hakkında söyleyecek bir şey bulmayı öğretir.',
      when: 'Duraklamalar sürdüğünde ve çevrimiçi alıştırmaları zaten bitirdiğinde.',
      steps: [
        'Masada gözüne ilk çarpan nesneyi al.',
        'Bir dakika boyunca onu anlat: nereden geldi, ne işe yarar, senin hakkında ne söylerdi.',
        'Bunu her gün yeni bir nesneyle bir kez yap.',
      ],
      prompt: '',
    },
    dictation: {
      title: 'Not yazdırıyorum',
      summary: 'Sakin tempoyu geri getirir: biri not alırken insan böyle konuşur.',
      when: 'Temponun dakikada 170 kelimeyi aştığında.',
      steps: [
        'Birinin söylediklerini elle yazdığını hayal et.',
        '45 saniye boyunca sana yetişebileceği şekilde konuş.',
        'Kelime sonlarını net söyle ve noktalarda duraklama yap.',
      ],
      prompt: 'Biri seni elle yazıyormuş gibi konuş. 45 saniye, acele etmeden.',
    },
    'water-mouth': {
      title: 'Ağızda su',
      summary: 'Spikerlerin eski bir alıştırması: konuşmayı yavaşlatır ve netleştirir.',
      when: 'Çevrimiçi alıştırmadan sonra tempo düşmediğinde.',
      steps: [
        'Ağzına biraz su al, konuşabileceğin kadar.',
        'Bir dakika herhangi bir şey hakkında konuş, anlaşılır olmaya ve suyu dökmemeye çalış.',
        'Hemen ardından aynı şeyi susuz söyle ve ne kadar net duyulduğunu fark et.',
      ],
      prompt: '',
    },
    'slow-twisters': {
      title: 'Yavaş tekerlemeler',
      summary: 'Artikülasyon disiplini: hızlı değil, net.',
      when: 'Konuşman hızlı olduğunda ve kelime sonları kaybolduğunda.',
      steps: [
        'Üç tekerleme seç, örneğin “Şu köşe yaz köşesi, şu köşe kış köşesi”.',
        'Her birini çok yavaş, her sesi tek tek söyleyerek beş kez tekrarla.',
        'Ancak yavaş tempoda takılmadığında hızlan.',
      ],
      prompt: '',
    },
    'fast-retell': {
      title: 'Hızlı özet',
      summary: 'Konuşmanı hızlandırır: kısa sürede asıl olanı söylemeye yetişmek.',
      when: 'Temponun dakikada 95 kelimenin altında olduğunda.',
      steps: [
        'Bir film, kitap ya da haberi hatırla.',
        'Onu 30 saniyede, konunun tamamını anlatmaya yetişecek şekilde özetle.',
        'Ayrıntılarda takılma: sadece asıl olan ve hep ileri.',
      ],
      prompt: 'Bir filmi ya da haberi 30 saniyede anlat. Asıl olan her şeyi söylemeye yetiş.',
    },
    'timed-reading': {
      title: 'Süreli sesli okuma',
      summary: 'Canlı bir tempoyu hissetmeni ve korumanı sağlar.',
      when: 'Çevrimiçi alıştırmadan sonra yavaş tempo sürdüğünde.',
      steps: [
        'Bir makale aç ve bir dakikalık süre tut.',
        'Dikte temposunda değil, sohbet temposunda sesli oku.',
        'Kelimeleri say: hedef dakikada 120 ile 150 arası.',
      ],
      prompt: '',
    },
    'minute-nonstop': {
      title: 'Durmadan bir dakika',
      summary: 'Cevabı yarıda kesmek yerine sonuna kadar götürmeye alıştırır.',
      when: 'Cevapların 35 saniyeden kısa olduğunda.',
      steps: [
        'Bir konu seç ve tam bir dakika konuş.',
        'Düşünce bitti mi? Bir örnek, bir karşılaştırma ya da bir hikâye ekle.',
        'Sinyal çalana kadar durma.',
      ],
      prompt: 'Tam bir dakika konuş. Düşünce bitti mi? Bir örnek ya da hikâye ekle.',
    },
    'prep-formula': {
      title: 'PREP formülü',
      summary: 'Cevabı kendiliğinden eksiksiz hâle getiren bir yapı: görüş, gerekçe, örnek, görüş.',
      when: '“Durmadan bir dakika”dan sonra cevaplar kısa kalmaya devam ettiğinde.',
      steps: [
        'Görüş: ne düşündüğün.',
        'Gerekçe: neden böyle düşündüğün.',
        'Örnek: hayattan bir olay.',
        'Yine görüş: tek cümlelik sonuç.',
      ],
      prompt: 'Görüş → gerekçe → örnek → görüş. Cevap için bir dakika.',
    },
    articulation: {
      title: 'Artikülasyon ısınması',
      summary: 'Konuşmadan önce beş dakika, dilin dolaşmaz.',
      when: 'Önemli bir görüşme, arama ya da konuşma öncesinde.',
      steps: [
        'Dilini yukarı, aşağı, sola ve sağa uzat, her biri 10 kez.',
        'Dilini toynak sesi gibi şaklat, 20 kez.',
        'Yavaşça ve net bir şekilde art arda on kez “bdgptk” de.',
      ],
      prompt: '',
    },
    breathing: {
      title: 'Sayarak nefes',
      summary: 'Düzenli nefes, düzenli ses ve daha az heyecan demek.',
      when: 'Sesin titrediğinde ya da cümlenin sonuna kadar nefesin yetmediğinde.',
      steps: [
        'Burnundan 4’e kadar sayarak nefes al, 4 say tut.',
        '“S-s-s” sesiyle 8’e kadar sayarak yavaşça ver.',
        '10 kez tekrarla, sonra bir cümleyi tek nefeste söyle.',
      ],
      prompt: '',
    },
  },
}
