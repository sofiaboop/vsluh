// Exercise library texts. Rules (thresholds, sets, periods) live in the backend library.json.
import type { ExerciseTexts } from '~/shared/lib/exercises'

export const EXERCISES_DE: ExerciseTexts = {
  problems: {
    fillers: {
      title: 'Füllwörter',
      description:
        '„Äh“, „also“, „halt“, „sozusagen“ füllen die Lücken, während dein Gehirn den nächsten Gedanken sucht. Zuhörer bemerken sie öfter, als du denkst, und glauben deiner Antwort die Sicherheit nicht mehr.',
      unit: 'pro 100 Wörter',
    },
    repeats: {
      title: 'Wortwiederholungen',
      description:
        'Dasselbe Wort fällt mehrmals hintereinander. Die Sprache wirkt arm und der Gedanke scheint sich im Kreis zu drehen, selbst wenn er treffend ist.',
      unit: 'pro 100 Wörter',
    },
    pauses: {
      title: 'Lange Pausen',
      description:
        'Unterbrechungen von mehr als anderthalb Sekunden mitten im Gedanken. Eine kurze Pause hält die Aufmerksamkeit, eine lange klingt, als hättest du den Faden verloren.',
      unit: 'pro Minute',
    },
    pace_fast: {
      title: 'Zu schnelles Tempo',
      description:
        'Mehr als 170 Wörter pro Minute: Zuhörer kommen nicht mit, Wortendungen werden verschluckt und die Nervosität ist deutlicher zu hören.',
      unit: 'Wörter pro Minute',
    },
    pace_slow: {
      title: 'Zu langsames Tempo',
      description:
        'Weniger als 95 Wörter pro Minute: Die Aufmerksamkeit der Zuhörer schweift ab, bevor du deinen Gedanken zu Ende bringst.',
      unit: 'Wörter pro Minute',
    },
    short: {
      title: 'Kurze Antworten',
      description:
        'Die Antwort endet nach weniger als einer halben Minute. Der Gedanke kann sich nicht entfalten: Es fehlen Beispiel und Fazit.',
      unit: 'Sekunden Sprechzeit',
    },
  },
  exercises: {
    'pause-instead': {
      title: 'Pause statt Füllwort',
      summary: 'Bringt dir bei, dort zu schweigen, wo früher „äh“ und „halt“ kamen.',
      when: 'Wenn deine Antwort 4 oder mehr Füllwörter pro 100 Wörter enthält.',
      steps: [
        'Nimm ein beliebiges Thema und sprich 30 Sekunden lang.',
        'Mach nach jedem abgeschlossenen Gedanken eine Pause von einem Atemzug.',
        'Merkst du, dass du gleich „äh“ sagst? Mund zu und schweigen, bis das nächste Wort kommt.',
      ],
      prompt: 'Sprich 30 Sekunden. Nach jedem Gedanken ein Atemzug statt „äh“ oder „also“.',
    },
    'banned-word': {
      title: 'Verbotenes Wort',
      summary: 'Schaltet dein häufigstes Füllwort aus, während du eine ganze Minute sprichst.',
      when: 'Wenn die erste Übung nicht geholfen hat und es immer noch viele Füllwörter gibt.',
      steps: [
        'Schau in der Analyse nach, welches Füllwort du am häufigsten benutzt.',
        'Sprich eine Minute zu einem Thema, ohne es ein einziges Mal zu sagen.',
        'Rausgerutscht? Nicht aufhören, beginn den nächsten Satz einfach langsamer.',
      ],
      prompt: 'Eine Minute sprechen ohne dein Haupt-Füllwort. Rausgerutscht? Mach langsamer weiter.',
    },
    'filler-count': {
      title: 'Aufnehmen und zählen',
      summary: 'Schärft dein Ohr für deine Füllwörter: Du bemerkst sie, bevor du sie sagst.',
      when: 'Wenn sich die Füllwörter mehrere Wochen lang halten.',
      steps: [
        'Nimm mit dem Handy eine einminütige Erzählung über deinen Tag auf.',
        'Hör sie dir an und zähl jedes „äh“, „also“ und „halt“.',
        'Notier die Zahl und wiederhole es am nächsten Tag. Ziel: jedes Mal weniger.',
      ],
      prompt: '',
    },
    synonyms: {
      title: 'Synonyme im Flug',
      summary: 'Erweitert deinen Wortschatz im Moment: Kein Wort fällt zweimal.',
      when: 'Wenn deine Antwort 3 oder mehr Wiederholungen pro 100 Wörter enthält.',
      steps: [
        'Sprich 45 Sekunden zu einem Thema.',
        'Jedes Substantiv und jedes Verb nur einmal.',
        'Such für die zweite Erwähnung ein Synonym oder Pronomen oder bau den Satz um.',
      ],
      prompt: 'Sprich 45 Sekunden und wiederhole kein einziges wichtiges Wort.',
    },
    'synonym-chain': {
      title: 'Synonymkette',
      summary: 'Trainiert den Wortvorrat, aus dem dein Gehirn im Gespräch Ersatz holt.',
      when: 'Wenn die Wiederholungen nach der Online-Übung bleiben.',
      steps: [
        'Wähl ein einfaches Wort: „gut“, „machen“, „sagen“.',
        'Nenn innerhalb einer Minute laut so viele Synonyme wie möglich.',
        'Jeden Tag ein neues Wort; schreib die fünf besten Synonyme auf.',
      ],
      prompt: '',
    },
    'answer-frame': {
      title: 'Antwortgerüst',
      summary: 'Gibt deinem Gedanken Halt, damit du nicht anhalten und nach der Fortsetzung suchen musst.',
      when: 'Wenn du 3 oder mehr lange Pausen pro Minute machst.',
      steps: [
        'Beginn mit einer These: ein Satz dazu, was du denkst.',
        'Bring ein Beispiel aus dem Leben oder aus etwas, das du gesehen hast.',
        'Schließ mit einem Fazit: „deshalb …“ oder „darum …“.',
      ],
      prompt: 'These → Beispiel → Fazit. 45 Sekunden ohne lange Unterbrechungen.',
    },
    associations: {
      title: 'Assoziationen ohne Pause',
      summary: 'Gewöhnt deinen Kopf daran, das nächste Wort zu liefern, ohne hängen zu bleiben.',
      when: 'Wenn das Gerüst nicht geholfen hat und die Pausen lang bleiben.',
      steps: [
        'Nenn ein Thema und sag 30 Sekunden lang alles, was dir dazu einfällt.',
        'Bewerte und korrigiere dich nicht: Hauptsache, du verstummst nicht.',
        'Kopf leer? Beschreib, was du gerade siehst, und kehr dann zum Thema zurück.',
      ],
      prompt: '30 Sekunden Assoziationen zum Thema. Hauptsache, nicht verstummen.',
    },
    'object-story': {
      title: 'Die Geschichte eines Gegenstands',
      summary: 'Bringt dir bei, über alles etwas zu sagen, ganz ohne Vorbereitung.',
      when: 'Wenn die Pausen bleiben und du die Online-Übungen schon gemacht hast.',
      steps: [
        'Nimm den ersten Gegenstand, der dir auf dem Tisch in die Hände fällt.',
        'Erzähl eine Minute darüber: woher er kommt, wofür er da ist, was er über dich sagen würde.',
        'Mach das einmal am Tag mit einem neuen Gegenstand.',
      ],
      prompt: '',
    },
    dictation: {
      title: 'Ich diktiere eine Notiz',
      summary: 'Bringt ein ruhiges Tempo zurück: So spricht man, wenn jemand mitschreibt.',
      when: 'Wenn dein Tempo über 170 Wörtern pro Minute liegt.',
      steps: [
        'Stell dir vor, jemand schreibt deine Worte von Hand mit.',
        'Sprich 45 Sekunden so, dass er mitkommt.',
        'Sprich Wortendungen deutlich aus und mach bei jedem Punkt eine Pause.',
      ],
      prompt: 'Sprich so, als würde jemand von Hand mitschreiben. 45 Sekunden, ohne Eile.',
    },
    'water-mouth': {
      title: 'Wasser im Mund',
      summary: 'Eine alte Sprecherübung: bremst das Sprechen und macht es deutlicher.',
      when: 'Wenn das Tempo nach der Online-Übung nicht sinkt.',
      steps: [
        'Nimm etwas Wasser in den Mund, gerade so viel, dass du noch sprechen kannst.',
        'Erzähl eine Minute über irgendwas und versuch, deutlich zu sein, ohne etwas zu verschütten.',
        'Sag direkt danach dasselbe ohne Wasser und achte darauf, wie viel klarer es klingt.',
      ],
      prompt: '',
    },
    'slow-twisters': {
      title: 'Zungenbrecher in Zeitlupe',
      summary: 'Disziplin der Artikulation: deutlich statt schnell.',
      when: 'Wenn du schnell sprichst und Wortendungen verloren gehen.',
      steps: [
        'Nimm drei Zungenbrecher, zum Beispiel „Fischers Fritz fischt frische Fische“.',
        'Sprich jeden fünfmal sehr langsam und artikuliere jeden Laut.',
        'Werde erst schneller, wenn du im langsamen Tempo nicht mehr stolperst.',
      ],
      prompt: '',
    },
    'fast-retell': {
      title: 'Schnelle Nacherzählung',
      summary: 'Bringt dein Sprechen auf Touren: in kurzer Zeit das Wichtigste sagen.',
      when: 'Wenn dein Tempo unter 95 Wörtern pro Minute liegt.',
      steps: [
        'Denk an einen Film, ein Buch oder eine Nachricht.',
        'Erzähl sie in 30 Sekunden so nach, dass du die ganze Handlung schaffst.',
        'Halt dich nicht mit Details auf: nur das Wichtigste und immer in Bewegung.',
      ],
      prompt: 'Erzähl einen Film oder eine Nachricht in 30 Sekunden nach. Schaff alles Wichtige.',
    },
    'timed-reading': {
      title: 'Lautes Lesen auf Zeit',
      summary: 'Lässt dich ein lebendiges Tempo spüren und halten.',
      when: 'Wenn das langsame Tempo nach der Online-Übung bleibt.',
      steps: [
        'Öffne einen Artikel und stell den Timer auf eine Minute.',
        'Lies laut im Gesprächstempo, nicht im Diktattempo.',
        'Zähl die Wörter: Ziel sind 120 bis 150 pro Minute.',
      ],
      prompt: '',
    },
    'minute-nonstop': {
      title: 'Eine Minute ohne Pause',
      summary: 'Gewöhnt dich daran, deine Antwort zu Ende zu bringen, statt mitten im Satz abzubrechen.',
      when: 'Wenn deine Antworten kürzer als 35 Sekunden sind.',
      steps: [
        'Nimm ein Thema und sprich genau eine Minute.',
        'Gedanke zu Ende? Füg ein Beispiel, einen Vergleich oder eine Geschichte hinzu.',
        'Hör nicht auf, bevor das Signal ertönt.',
      ],
      prompt: 'Sprich eine ganze Minute. Gedanke zu Ende? Füg ein Beispiel oder eine Geschichte hinzu.',
    },
    'prep-formula': {
      title: 'Die PREP-Formel',
      summary:
        'Eine Struktur, die deine Antwort von selbst zu einer vollständigen macht: Position, Grund, Beispiel, Position.',
      when: 'Wenn deine Antworten nach „Eine Minute ohne Pause“ kurz bleiben.',
      steps: [
        'Position: was du denkst.',
        'Grund: warum du das denkst.',
        'Beispiel: ein Fall aus dem Leben.',
        'Noch mal Position: das Fazit in einem Satz.',
      ],
      prompt: 'Position → Grund → Beispiel → Position. Eine Minute für die Antwort.',
    },
    articulation: {
      title: 'Artikulations-Aufwärmen',
      summary: 'Fünf Minuten vor dem Sprechen, und die Zunge stolpert nicht.',
      when: 'Vor einem wichtigen Gespräch, Anruf oder Auftritt.',
      steps: [
        'Streck die Zunge nach oben, unten, links und rechts, je 10 Mal.',
        'Schnalz mit der Zunge wie klappernde Hufe, 20 Mal.',
        'Sprich langsam und deutlich zehnmal hintereinander „bdgptk“.',
      ],
      prompt: '',
    },
    breathing: {
      title: 'Atmen im Takt',
      summary: 'Ruhiger Atem, ruhige Stimme und weniger Aufregung.',
      when: 'Wenn deine Stimme zittert oder dir vor dem Satzende die Luft ausgeht.',
      steps: [
        'Atme 4 Zählzeiten durch die Nase ein, halte 4.',
        'Atme langsam 8 Zählzeiten aus, mit einem „s-s-s“.',
        'Wiederhole das 10 Mal und sprich dann einen Satz auf einem einzigen Ausatmen.',
      ],
      prompt: '',
    },
  },
}
