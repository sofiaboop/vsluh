// Exercise library texts. Rules (thresholds, sets, periods) live in the backend library.json.
import type { ExerciseTexts } from '~/shared/lib/exercises'

export const EXERCISES_PL: ExerciseTexts = {
  problems: {
    fillers: {
      title: 'Słowa wypełniacze',
      description:
        '„Yyy”, „no”, „jakby”, „wiesz” wypełniają luki, gdy mózg szuka kolejnej myśli. Słuchacz słyszy je częściej, niż ci się wydaje, i przestaje wierzyć w pewność twojej odpowiedzi.',
      unit: 'na 100 słów',
    },
    repeats: {
      title: 'Powtórzenia słów',
      description:
        'To samo słowo pada kilka razy z rzędu. Wypowiedź brzmi ubogo, a myśl zdaje się dreptać w miejscu, nawet jeśli jest trafna.',
      unit: 'na 100 słów',
    },
    pauses: {
      title: 'Długie pauzy',
      description:
        'Przerwy dłuższe niż półtorej sekundy w środku myśli. Krótka pauza trzyma uwagę, długa brzmi jak zgubienie wątku.',
      unit: 'na minutę',
    },
    pace_fast: {
      title: 'Zbyt szybkie tempo',
      description:
        'Ponad 170 słów na minutę: słuchacz nie nadąża za myślą, końcówki słów znikają, a zdenerwowanie słychać mocniej.',
      unit: 'słów na minutę',
    },
    pace_slow: {
      title: 'Zbyt wolne tempo',
      description: 'Mniej niż 95 słów na minutę: uwaga słuchacza ucieka, zanim dokończysz myśl.',
      unit: 'słów na minutę',
    },
    short: {
      title: 'Krótkie odpowiedzi',
      description:
        'Odpowiedź kończy się przed upływem pół minuty. Myśl nie zdąży się rozwinąć: brakuje przykładu i wniosku.',
      unit: 'sekund mówienia',
    },
  },
  exercises: {
    'pause-instead': {
      title: 'Pauza zamiast wypełniacza',
      summary: 'Uczy milczeć tam, gdzie wcześniej padało „yyy” i „jakby”.',
      when: 'Gdy w odpowiedzi są 4 lub więcej wypełniaczy na każde 100 słów.',
      steps: [
        'Weź dowolny temat i mów przez 30 sekund.',
        'Po każdej skończonej myśli zrób pauzę na jeden oddech.',
        'Czujesz, że zaraz powiesz „yyy”? Zamknij usta i milcz, aż pojawi się kolejne słowo.',
      ],
      prompt: 'Mów przez 30 sekund. Po każdej myśli oddech zamiast „yyy” i „no”.',
    },
    'banned-word': {
      title: 'Zakazane słowo',
      summary: 'Wyłącza twój najczęstszy wypełniacz na całą minutę mówienia.',
      when: 'Gdy pierwsze ćwiczenie nie pomogło i wypełniaczy wciąż jest dużo.',
      steps: [
        'Sprawdź w analizie, który wypełniacz pojawia się u ciebie najczęściej.',
        'Mów przez minutę na temat i ani razu go nie wypowiedz.',
        'Wymsknęło się? Nie przerywaj, po prostu zacznij kolejne zdanie wolniej.',
      ],
      prompt: 'Minuta mówienia bez twojego głównego wypełniacza. Wymsknęło się? Mów dalej, wolniej.',
    },
    'filler-count': {
      title: 'Nagraj i policz',
      summary: 'Wyczula słuch na twoje wypełniacze: zaczynasz je zauważać, zanim je powiesz.',
      when: 'Gdy wypełniacze utrzymują się przez kilka tygodni z rzędu.',
      steps: [
        'Nagraj telefonem minutową opowieść o swoim dniu.',
        'Odsłuchaj ją i policz każde „yyy”, „no” i „jakby”.',
        'Zapisz wynik i powtórz następnego dnia. Cel: za każdym razem mniej.',
      ],
      prompt: '',
    },
    synonyms: {
      title: 'Synonimy w locie',
      summary: 'Poszerza słownictwo na bieżąco: żadne słowo nie pada dwa razy.',
      when: 'Gdy w odpowiedzi są 3 lub więcej powtórzeń na 100 słów.',
      steps: [
        'Mów przez 45 sekund na temat.',
        'Każdy rzeczownik i czasownik tylko raz.',
        'Przy drugim użyciu szukaj synonimu, zaimka albo przebuduj zdanie.',
      ],
      prompt: 'Mów przez 45 sekund i nie powtarzaj żadnego ważnego słowa.',
    },
    'synonym-chain': {
      title: 'Łańcuch synonimów',
      summary: 'Ćwiczy zasób słów, z którego mózg czerpie zamienniki w rozmowie.',
      when: 'Gdy powtórzenia zostają po ćwiczeniu online.',
      steps: [
        'Wybierz proste słowo: „dobry”, „robić”, „powiedzieć”.',
        'W ciągu minuty wymień na głos jak najwięcej synonimów.',
        'Codziennie nowe słowo; zapisz pięć najlepszych synonimów.',
      ],
      prompt: '',
    },
    'answer-frame': {
      title: 'Szkielet odpowiedzi',
      summary: 'Daje myśli oparcie, więc nie musisz się zatrzymywać i szukać ciągu dalszego.',
      when: 'Gdy długich pauz jest 3 lub więcej na minutę.',
      steps: [
        'Zacznij od tezy: jedno zdanie o tym, co myślisz.',
        'Podaj przykład z życia albo z tego, co widziałeś.',
        'Zakończ wnioskiem: „dlatego…” albo „i właśnie dlatego…”.',
      ],
      prompt: 'Teza → przykład → wniosek. 45 sekund bez długich przerw.',
    },
    associations: {
      title: 'Skojarzenia bez przerwy',
      summary: 'Przyzwyczaja głowę do podawania kolejnego słowa bez zacinania się.',
      when: 'Gdy szkielet nie pomógł i pauzy wciąż są długie.',
      steps: [
        'Podaj temat i przez 30 sekund mów wszystko, co się z nim kojarzy.',
        'Nie oceniaj i nie poprawiaj się: najważniejsze to nie milknąć.',
        'Pustka w głowie? Opisz to, co widzisz w tej chwili, i wróć do tematu.',
      ],
      prompt: '30 sekund skojarzeń z tematem. Najważniejsze to nie milknąć.',
    },
    'object-story': {
      title: 'Historia jednego przedmiotu',
      summary: 'Uczy znajdować, co powiedzieć o czymkolwiek, bez przygotowania.',
      when: 'Gdy pauzy się utrzymują, a ćwiczenia online masz już za sobą.',
      steps: [
        'Weź pierwszy lepszy przedmiot ze stołu.',
        'Przez minutę opowiadaj o nim: skąd jest, do czego służy, co powiedziałby o tobie.',
        'Rób to raz dziennie z nowym przedmiotem.',
      ],
      prompt: '',
    },
    dictation: {
      title: 'Dyktuję notatkę',
      summary: 'Przywraca spokojne tempo: tak się mówi, gdy ktoś zapisuje.',
      when: 'Gdy tempo przekracza 170 słów na minutę.',
      steps: [
        'Wyobraź sobie, że ktoś zapisuje twoje słowa odręcznie.',
        'Mów przez 45 sekund tak, żeby za tobą nadążał.',
        'Wyraźnie wymawiaj końcówki i rób pauzę na kropkach.',
      ],
      prompt: 'Mów tak, jakby ktoś zapisywał cię odręcznie. 45 sekund, bez pośpiechu.',
    },
    'water-mouth': {
      title: 'Woda w ustach',
      summary: 'Stare ćwiczenie lektorów: spowalnia mowę i czyni ją wyraźniejszą.',
      when: 'Gdy tempo nie spada po ćwiczeniu online.',
      steps: [
        'Weź do ust trochę wody, tyle, żeby dało się mówić.',
        'Opowiadaj przez minutę o czymkolwiek, starając się mówić wyraźnie i nie rozlać.',
        'Zaraz potem powiedz to samo bez wody i zauważ, o ile czyściej to brzmi.',
      ],
      prompt: '',
    },
    'slow-twisters': {
      title: 'Łamańce językowe powoli',
      summary: 'Dyscyplina artykulacji: wyraźnie, a nie szybko.',
      when: 'Gdy mówisz szybko i giną końcówki słów.',
      steps: [
        'Weź trzy łamańce językowe, na przykład „W Szczebrzeszynie chrząszcz brzmi w trzcinie”.',
        'Wypowiedz każdy pięć razy bardzo powoli, wymawiając każdą głoskę.',
        'Przyspieszaj dopiero wtedy, gdy nie mylisz się w wolnym tempie.',
      ],
      prompt: '',
    },
    'fast-retell': {
      title: 'Szybkie streszczenie',
      summary: 'Rozpędza mowę: w krótkim czasie zdążyć powiedzieć najważniejsze.',
      when: 'Gdy tempo jest niższe niż 95 słów na minutę.',
      steps: [
        'Przypomnij sobie film, książkę albo wiadomość.',
        'Streść ją w 30 sekund tak, żeby zdążyć opowiedzieć całą fabułę.',
        'Nie zatrzymuj się na szczegółach: tylko najważniejsze i w ruchu.',
      ],
      prompt: 'Streść film albo wiadomość w 30 sekund. Zdąż powiedzieć wszystko, co najważniejsze.',
    },
    'timed-reading': {
      title: 'Czytanie na głos na czas',
      summary: 'Pozwala poczuć żywe tempo i je utrzymać.',
      when: 'Gdy wolne tempo zostaje po ćwiczeniu online.',
      steps: [
        'Otwórz artykuł i nastaw minutnik na minutę.',
        'Czytaj na głos w tempie rozmowy, a nie dyktanda.',
        'Policz słowa: cel to od 120 do 150 na minutę.',
      ],
      prompt: '',
    },
    'minute-nonstop': {
      title: 'Minuta bez przerwy',
      summary: 'Przyzwyczaja do kończenia odpowiedzi, a nie urywania jej w pół słowa.',
      when: 'Gdy odpowiedzi są krótsze niż 35 sekund.',
      steps: [
        'Weź temat i mów dokładnie minutę.',
        'Myśl się skończyła? Dodaj przykład, porównanie albo historię.',
        'Nie przerywaj, dopóki nie zabrzmi sygnał.',
      ],
      prompt: 'Mów przez całą minutę. Myśl się skończyła? Dodaj przykład albo historię.',
    },
    'prep-formula': {
      title: 'Formuła PREP',
      summary: 'Struktura, która sama wydłuża odpowiedź do pełnej: stanowisko, powód, przykład, stanowisko.',
      when: 'Gdy odpowiedzi pozostają krótkie po „Minucie bez przerwy”.',
      steps: [
        'Stanowisko: co myślisz.',
        'Powód: dlaczego tak myślisz.',
        'Przykład: sytuacja z życia.',
        'Stanowisko jeszcze raz: wniosek w jednym zdaniu.',
      ],
      prompt: 'Stanowisko → powód → przykład → stanowisko. Minuta na odpowiedź.',
    },
    articulation: {
      title: 'Rozgrzewka artykulacyjna',
      summary: 'Pięć minut przed wystąpieniem i język się nie plącze.',
      when: 'Przed ważną rozmową, telefonem albo wystąpieniem.',
      steps: [
        'Wysuwaj język w górę, w dół, w lewo i w prawo, po 10 razy.',
        'Klaskaj językiem jak stukot kopyt, 20 razy.',
        'Powoli i wyraźnie wypowiedz „bdgptk” dziesięć razy z rzędu.',
      ],
      prompt: '',
    },
    breathing: {
      title: 'Oddech na liczenie',
      summary: 'Równy oddech to równy głos i mniej stresu.',
      when: 'Gdy głos drży albo brakuje powietrza do końca zdania.',
      steps: [
        'Wdech nosem na 4, zatrzymanie na 4.',
        'Powolny wydech na 8 z dźwiękiem „s-s-s”.',
        'Powtórz 10 razy, potem powiedz zdanie na jednym wydechu.',
      ],
      prompt: '',
    },
  },
}
