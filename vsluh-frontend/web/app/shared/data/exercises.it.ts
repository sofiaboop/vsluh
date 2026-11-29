// Exercise library texts. Rules (thresholds, sets, periods) live in the backend library.json.
import type { ExerciseTexts } from '~/shared/lib/exercises'

export const EXERCISES_IT: ExerciseTexts = {
  problems: {
    fillers: {
      title: 'Intercalari',
      description:
        '«Ehm», «cioè», «tipo», «praticamente» riempiono i vuoti mentre il cervello cerca il pensiero successivo. Chi ascolta li sente più spesso di quanto credi e smette di fidarsi della sicurezza della tua risposta.',
      unit: 'ogni 100 parole',
    },
    repeats: {
      title: 'Parole ripetute',
      description:
        'La stessa parola ritorna più volte di fila. Il discorso sembra povero e il pensiero gira a vuoto, anche quando è preciso.',
      unit: 'ogni 100 parole',
    },
    pauses: {
      title: 'Pause lunghe',
      description:
        'Interruzioni di oltre un secondo e mezzo nel mezzo di un pensiero. Una pausa breve tiene l’attenzione, una lunga sembra che tu abbia perso il filo.',
      unit: 'al minuto',
    },
    pace_fast: {
      title: 'Ritmo troppo veloce',
      description:
        'Più di 170 parole al minuto: chi ascolta non riesce a seguirti, le finali delle parole si perdono e l’agitazione si sente di più.',
      unit: 'parole al minuto',
    },
    pace_slow: {
      title: 'Ritmo troppo lento',
      description:
        'Meno di 95 parole al minuto: l’attenzione di chi ascolta se ne va prima che tu finisca il pensiero.',
      unit: 'parole al minuto',
    },
    short: {
      title: 'Risposte brevi',
      description:
        'La risposta finisce prima di mezzo minuto. Il pensiero non ha il tempo di svilupparsi: mancano esempio e conclusione.',
      unit: 'secondi di parlato',
    },
  },
  exercises: {
    'pause-instead': {
      title: 'Una pausa al posto dell’intercalare',
      summary: 'Ti insegna a tacere dove prima dicevi «ehm» e «cioè».',
      when: 'Quando la tua risposta ha 4 o più intercalari ogni 100 parole.',
      steps: [
        'Scegli un argomento qualsiasi e parla per 30 secondi.',
        'Dopo ogni pensiero concluso, fai una pausa di un respiro.',
        'Senti che stai per dire «ehm»? Chiudi la bocca e resta in silenzio finché non arriva la parola successiva.',
      ],
      prompt: 'Parla per 30 secondi. Dopo ogni pensiero, un respiro invece di «ehm» o «cioè».',
    },
    'banned-word': {
      title: 'Parola vietata',
      summary: 'Spegne il tuo intercalare più frequente mentre parli per un minuto intero.',
      when: 'Quando il primo esercizio non è bastato e gli intercalari sono ancora tanti.',
      steps: [
        'Guarda nell’analisi qual è il tuo intercalare più frequente.',
        'Parla per un minuto su un argomento senza pronunciarlo nemmeno una volta.',
        'Ti è scappato? Non fermarti, inizia la frase successiva più lentamente.',
      ],
      prompt: 'Un minuto di parlato senza il tuo intercalare principale. Ti è scappato? Continua più piano.',
    },
    'filler-count': {
      title: 'Registra e conta',
      summary: 'Allena l’orecchio ai tuoi intercalari: inizi a notarli prima di dirli.',
      when: 'Quando gli intercalari resistono per diverse settimane di fila.',
      steps: [
        'Registra col telefono un racconto di un minuto sulla tua giornata.',
        'Riascoltalo e conta ogni «ehm», «cioè» e «tipo».',
        'Annota il numero e ripeti il giorno dopo. L’obiettivo: ogni volta meno.',
      ],
      prompt: '',
    },
    synonyms: {
      title: 'Sinonimi al volo',
      summary: 'Amplia il tuo vocabolario sul momento: nessuna parola ritorna due volte.',
      when: 'Quando la tua risposta ha 3 o più ripetizioni ogni 100 parole.',
      steps: [
        'Parla per 45 secondi su un argomento.',
        'Ogni sostantivo e ogni verbo, una volta sola.',
        'Per la seconda menzione cerca un sinonimo, un pronome o riformula la frase.',
      ],
      prompt: 'Parla per 45 secondi senza ripetere nessuna parola importante.',
    },
    'synonym-chain': {
      title: 'Catena di sinonimi',
      summary: 'Allena la riserva di parole da cui il cervello pesca i sostituti in una conversazione.',
      when: 'Quando le ripetizioni restano dopo l’esercizio online.',
      steps: [
        'Scegli una parola semplice: «buono», «fare», «dire».',
        'In un minuto, di’ ad alta voce più sinonimi che puoi.',
        'Ogni giorno una parola nuova; annota i cinque sinonimi migliori.',
      ],
      prompt: '',
    },
    'answer-frame': {
      title: 'Lo scheletro della risposta',
      summary: 'Dà un appoggio al pensiero, così non devi fermarti a cercare come continuare.',
      when: 'Quando fai 3 o più pause lunghe al minuto.',
      steps: [
        'Inizia con una tesi: una frase su quello che pensi.',
        'Fai un esempio dalla vita o da qualcosa che hai visto.',
        'Chiudi con una conclusione: «quindi…» o «ecco perché…».',
      ],
      prompt: 'Tesi → esempio → conclusione. 45 secondi senza lunghe interruzioni.',
    },
    associations: {
      title: 'Associazioni senza sosta',
      summary: 'Abitua la testa a tirare fuori la parola successiva senza bloccarsi.',
      when: 'Quando lo scheletro non ha aiutato e le pause restano lunghe.',
      steps: [
        'Scegli un argomento e per 30 secondi di’ tutto ciò che ti viene in mente a riguardo.',
        'Non giudicarti e non correggerti: l’importante è non restare in silenzio.',
        'Vuoto in testa? Descrivi quello che vedi in questo momento e torna all’argomento.',
      ],
      prompt: '30 secondi di associazioni sull’argomento. L’importante è non restare in silenzio.',
    },
    'object-story': {
      title: 'La storia di un oggetto',
      summary: 'Ti insegna a trovare cosa dire su qualsiasi cosa, senza preparazione.',
      when: 'Quando le pause restano e hai già fatto gli esercizi online.',
      steps: [
        'Prendi il primo oggetto che trovi sul tavolo.',
        'Parlane per un minuto: da dove viene, a cosa serve, cosa direbbe di te.',
        'Fallo una volta al giorno con un oggetto nuovo.',
      ],
      prompt: '',
    },
    dictation: {
      title: 'Detto un appunto',
      summary: 'Riporta un ritmo calmo: si parla così quando qualcuno sta prendendo appunti.',
      when: 'Quando il tuo ritmo supera le 170 parole al minuto.',
      steps: [
        'Immagina che qualcuno scriva a mano quello che dici.',
        'Parla per 45 secondi in modo che riesca a starti dietro.',
        'Pronuncia bene le finali delle parole e fai una pausa a ogni punto.',
      ],
      prompt: 'Parla come se qualcuno ti scrivesse a mano. 45 secondi, senza fretta.',
    },
    'water-mouth': {
      title: 'Acqua in bocca',
      summary: 'Un vecchio esercizio degli speaker: rallenta il parlato e lo rende più chiaro.',
      when: 'Quando il ritmo non scende dopo l’esercizio online.',
      steps: [
        'Prendi un po’ d’acqua in bocca, quanto basta per riuscire a parlare.',
        'Parla per un minuto di qualsiasi cosa, cercando di essere chiaro e di non versarla.',
        'Subito dopo, ripeti la stessa cosa senz’acqua e nota quanto suona più pulito.',
      ],
      prompt: '',
    },
    'slow-twisters': {
      title: 'Scioglilingua al rallentatore',
      summary: 'Disciplina dell’articolazione: chiaro, non veloce.',
      when: 'Quando parli veloce e le finali delle parole si perdono.',
      steps: [
        'Scegli tre scioglilingua, per esempio «Trentatré trentini entrarono a Trento tutti e trentatré trotterellando».',
        'Pronuncia ognuno cinque volte molto lentamente, scandendo ogni suono.',
        'Accelera solo quando non inciampi più a ritmo lento.',
      ],
      prompt: '',
    },
    'fast-retell': {
      title: 'Riassunto lampo',
      summary: 'Dà velocità al parlato: dire l’essenziale in poco tempo.',
      when: 'Quando il tuo ritmo è sotto le 95 parole al minuto.',
      steps: [
        'Pensa a un film, un libro o una notizia.',
        'Raccontalo in 30 secondi, riuscendo a dire tutta la trama.',
        'Non soffermarti sui dettagli: solo l’essenziale, sempre in movimento.',
      ],
      prompt: 'Racconta un film o una notizia in 30 secondi. Riesci a dire tutto l’essenziale.',
    },
    'timed-reading': {
      title: 'Lettura ad alta voce a tempo',
      summary: 'Ti fa sentire un ritmo vivo e mantenerlo.',
      when: 'Quando il ritmo lento resta dopo l’esercizio online.',
      steps: [
        'Apri un articolo e fai partire un timer di un minuto.',
        'Leggi ad alta voce al ritmo di una conversazione, non di un dettato.',
        'Conta le parole: l’obiettivo è tra 120 e 150 al minuto.',
      ],
      prompt: '',
    },
    'minute-nonstop': {
      title: 'Un minuto senza fermarsi',
      summary: 'Ti abitua a portare a termine la risposta invece di interromperla a metà.',
      when: 'Quando le tue risposte durano meno di 35 secondi.',
      steps: [
        'Scegli un argomento e parla esattamente un minuto.',
        'Il pensiero è finito? Aggiungi un esempio, un paragone o una storia.',
        'Non fermarti finché non suona il segnale.',
      ],
      prompt: 'Parla per un minuto intero. Pensiero finito? Aggiungi un esempio o una storia.',
    },
    'prep-formula': {
      title: 'La formula PREP',
      summary:
        'Una struttura che da sola allunga la risposta fino a renderla completa: posizione, ragione, esempio, posizione.',
      when: 'Quando le tue risposte restano brevi dopo «Un minuto senza fermarsi».',
      steps: [
        'Posizione: cosa pensi.',
        'Ragione: perché lo pensi.',
        'Esempio: un caso dalla vita.',
        'Di nuovo posizione: la conclusione in una frase.',
      ],
      prompt: 'Posizione → ragione → esempio → posizione. Un minuto per rispondere.',
    },
    articulation: {
      title: 'Riscaldamento articolatorio',
      summary: 'Cinque minuti prima di parlare, e la lingua non si inceppa.',
      when: 'Prima di una conversazione, una chiamata o un intervento importante.',
      steps: [
        'Muovi la lingua in su, in giù, a sinistra e a destra, 10 volte ciascuno.',
        'Schiocca la lingua come il trotto degli zoccoli, 20 volte.',
        'Pronuncia lentamente e chiaramente «bdgptk» dieci volte di fila.',
      ],
      prompt: '',
    },
    breathing: {
      title: 'Respiro a tempo',
      summary: 'Respiro regolare, voce regolare e meno agitazione.',
      when: 'Quando la voce trema o ti manca l’aria prima della fine della frase.',
      steps: [
        'Inspira dal naso contando fino a 4, trattieni per 4.',
        'Espira lentamente contando fino a 8 con il suono «s-s-s».',
        'Ripeti 10 volte, poi di’ una frase in un’unica espirazione.',
      ],
      prompt: '',
    },
  },
}
