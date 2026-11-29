// Exercise library texts. Rules (thresholds, sets, periods) live in the backend library.json.
import type { ExerciseTexts } from '~/shared/lib/exercises'

export const EXERCISES_FR: ExerciseTexts = {
  problems: {
    fillers: {
      title: 'Mots parasites',
      description:
        '« Euh », « genre », « du coup », « en fait » comblent les blancs pendant que ton cerveau cherche l’idée suivante. Ceux qui t’écoutent les entendent plus souvent que tu ne le crois et ne croient plus à l’assurance de ta réponse.',
      unit: 'pour 100 mots',
    },
    repeats: {
      title: 'Mots répétés',
      description:
        'Le même mot revient plusieurs fois de suite. Ton discours paraît pauvre et ton idée semble tourner en rond, même si elle est juste.',
      unit: 'pour 100 mots',
    },
    pauses: {
      title: 'Pauses longues',
      description:
        'Des arrêts de plus d’une seconde et demie au milieu d’une idée. Une pause courte retient l’attention, une longue donne l’impression que tu as perdu le fil.',
      unit: 'par minute',
    },
    pace_fast: {
      title: 'Débit trop rapide',
      description:
        'Plus de 170 mots par minute : on n’arrive pas à suivre ton idée, les fins de mots sont avalées et le trac s’entend davantage.',
      unit: 'mots par minute',
    },
    pace_slow: {
      title: 'Débit trop lent',
      description:
        'Moins de 95 mots par minute : l’attention de ceux qui t’écoutent décroche avant que tu aies fini ton idée.',
      unit: 'mots par minute',
    },
    short: {
      title: 'Réponses courtes',
      description:
        'La réponse s’arrête avant une demi-minute. L’idée n’a pas le temps de se développer : il n’y a ni exemple ni conclusion.',
      unit: 'secondes de parole',
    },
  },
  exercises: {
    'pause-instead': {
      title: 'Une pause au lieu d’un mot parasite',
      summary: 'T’apprend à te taire là où tu disais avant « euh » et « genre ».',
      when: 'Quand ta réponse contient 4 mots parasites ou plus pour 100 mots.',
      steps: [
        'Choisis n’importe quel sujet et parle pendant 30 secondes.',
        'Après chaque idée terminée, fais une pause le temps d’une inspiration.',
        'Tu sens que tu vas dire « euh » ? Ferme la bouche et tais-toi jusqu’à ce que le mot suivant arrive.',
      ],
      prompt: 'Parle 30 secondes. Après chaque idée, respire au lieu de dire « euh » ou « du coup ».',
    },
    'banned-word': {
      title: 'Mot interdit',
      summary: 'Désactive ton mot parasite le plus fréquent pendant une minute entière de parole.',
      when: 'Quand le premier exercice n’a pas suffi et qu’il reste beaucoup de mots parasites.',
      steps: [
        'Regarde dans l’analyse quel est ton mot parasite le plus fréquent.',
        'Parle une minute sur un sujet sans jamais le prononcer.',
        'Il t’a échappé ? Ne t’arrête pas, commence simplement la phrase suivante plus lentement.',
      ],
      prompt:
        'Une minute de parole sans ton principal mot parasite. Il t’a échappé ? Continue plus lentement.',
    },
    'filler-count': {
      title: 'Enregistrer et compter',
      summary: 'Entraîne ton oreille à tes mots parasites : tu commences à les remarquer avant de les dire.',
      when: 'Quand les mots parasites persistent plusieurs semaines d’affilée.',
      steps: [
        'Enregistre sur ton téléphone un récit d’une minute sur ta journée.',
        'Réécoute-le et compte chaque « euh », « genre » et « du coup ».',
        'Note le chiffre et recommence le lendemain. L’objectif : moins à chaque fois.',
      ],
      prompt: '',
    },
    synonyms: {
      title: 'Synonymes à la volée',
      summary: 'Enrichit ton vocabulaire sur le moment : aucun mot ne revient deux fois.',
      when: 'Quand ta réponse contient 3 répétitions ou plus pour 100 mots.',
      steps: [
        'Parle 45 secondes sur un sujet.',
        'Chaque nom et chaque verbe, une seule fois.',
        'Pour la deuxième mention, trouve un synonyme, un pronom ou reformule la phrase.',
      ],
      prompt: 'Parle 45 secondes sans répéter un seul mot important.',
    },
    'synonym-chain': {
      title: 'Chaîne de synonymes',
      summary: 'Entraîne la réserve de mots où ton cerveau puise ses remplaçants en conversation.',
      when: 'Quand les répétitions restent après l’exercice en ligne.',
      steps: [
        'Choisis un mot simple : « bien », « faire », « dire ».',
        'En une minute, cite à voix haute le plus de synonymes possible.',
        'Un nouveau mot chaque jour ; note les cinq meilleurs synonymes.',
      ],
      prompt: '',
    },
    'answer-frame': {
      title: 'Ossature de la réponse',
      summary: 'Donne un appui à ton idée : plus besoin de t’arrêter pour chercher la suite.',
      when: 'Quand tu fais 3 pauses longues ou plus par minute.',
      steps: [
        'Commence par une thèse : une phrase sur ce que tu penses.',
        'Donne un exemple tiré de la vie ou de ce que tu as vu.',
        'Termine par une conclusion : « donc… » ou « c’est pour ça que… ».',
      ],
      prompt: 'Thèse → exemple → conclusion. 45 secondes sans longs arrêts.',
    },
    associations: {
      title: 'Associations sans arrêt',
      summary: 'Habitue ta tête à sortir le mot suivant sans bloquer.',
      when: 'Quand l’ossature n’a pas aidé et que les pauses restent longues.',
      steps: [
        'Choisis un sujet et dis pendant 30 secondes tout ce qui s’y rattache.',
        'Ne te juge pas et ne te corrige pas : l’essentiel est de ne pas te taire.',
        'Trou noir ? Décris ce que tu vois en ce moment, puis reviens au sujet.',
      ],
      prompt: '30 secondes d’associations sur le sujet. L’essentiel : ne pas te taire.',
    },
    'object-story': {
      title: 'L’histoire d’un objet',
      summary: 'T’apprend à trouver quoi dire sur n’importe quoi, sans préparation.',
      when: 'Quand les pauses persistent et que tu as déjà fait les exercices en ligne.',
      steps: [
        'Prends le premier objet qui te tombe sous la main sur la table.',
        'Parle-en pendant une minute : d’où il vient, à quoi il sert, ce qu’il dirait de toi.',
        'Fais-le une fois par jour avec un nouvel objet.',
      ],
      prompt: '',
    },
    dictation: {
      title: 'Je dicte un mot',
      summary: 'Ramène un débit calme : on parle ainsi quand quelqu’un prend des notes.',
      when: 'Quand ton débit dépasse 170 mots par minute.',
      steps: [
        'Imagine que quelqu’un écrit à la main ce que tu dis.',
        'Parle 45 secondes de façon à ce qu’il puisse suivre.',
        'Prononce bien les fins de mots et marque une pause à chaque point.',
      ],
      prompt: 'Parle comme si quelqu’un t’écrivait à la main. 45 secondes, sans te presser.',
    },
    'water-mouth': {
      title: 'De l’eau dans la bouche',
      summary: 'Un vieil exercice de speakers : ralentit la parole et la rend plus nette.',
      when: 'Quand ton débit ne baisse pas après l’exercice en ligne.',
      steps: [
        'Prends un peu d’eau dans la bouche, juste assez pour pouvoir parler.',
        'Parle une minute de n’importe quoi en essayant d’être clair et de ne rien renverser.',
        'Juste après, redis la même chose sans eau et remarque à quel point c’est plus net.',
      ],
      prompt: '',
    },
    'slow-twisters': {
      title: 'Virelangues au ralenti',
      summary: 'Discipline de l’articulation : net, pas rapide.',
      when: 'Quand tu parles vite et que les fins de mots se perdent.',
      steps: [
        'Prends trois virelangues, par exemple « Les chaussettes de l’archiduchesse sont-elles sèches ? ».',
        'Prononce chacun cinq fois très lentement, en articulant chaque son.',
        'N’accélère que lorsque tu ne trébuches plus au ralenti.',
      ],
      prompt: '',
    },
    'fast-retell': {
      title: 'Résumé express',
      summary: 'Accélère ta parole : dire l’essentiel en peu de temps.',
      when: 'Quand ton débit est inférieur à 95 mots par minute.',
      steps: [
        'Pense à un film, un livre ou une actualité.',
        'Raconte-le en 30 secondes, en arrivant à dérouler toute l’intrigue.',
        'Ne t’attarde pas sur les détails : seulement l’essentiel, et sans t’arrêter.',
      ],
      prompt: 'Raconte un film ou une actu en 30 secondes. Arrive à dire tout l’essentiel.',
    },
    'timed-reading': {
      title: 'Lecture à voix haute chronométrée',
      summary: 'Te fait sentir un débit vivant et le tenir.',
      when: 'Quand le débit lent reste après l’exercice en ligne.',
      steps: [
        'Ouvre un article et lance un chrono d’une minute.',
        'Lis à voix haute au rythme d’une conversation, pas d’une dictée.',
        'Compte les mots : l’objectif est de 120 à 150 par minute.',
      ],
      prompt: '',
    },
    'minute-nonstop': {
      title: 'Une minute sans s’arrêter',
      summary: 'T’habitue à aller au bout de ta réponse au lieu de la couper en plein milieu.',
      when: 'Quand tes réponses durent moins de 35 secondes.',
      steps: [
        'Prends un sujet et parle exactement une minute.',
        'Ton idée est terminée ? Ajoute un exemple, une comparaison ou une histoire.',
        'Ne t’arrête pas avant le signal.',
      ],
      prompt: 'Parle une minute entière. Idée terminée ? Ajoute un exemple ou une histoire.',
    },
    'prep-formula': {
      title: 'La formule PREP',
      summary:
        'Une structure qui étoffe d’elle-même ta réponse jusqu’à la rendre complète : position, raison, exemple, position.',
      when: 'Quand tes réponses restent courtes après « Une minute sans s’arrêter ».',
      steps: [
        'Position : ce que tu penses.',
        'Raison : pourquoi tu le penses.',
        'Exemple : un cas tiré de la vie.',
        'Position encore : la conclusion en une phrase.',
      ],
      prompt: 'Position → raison → exemple → position. Une minute pour répondre.',
    },
    articulation: {
      title: 'Échauffement d’articulation',
      summary: 'Cinq minutes avant de parler, et ta langue ne fourche plus.',
      when: 'Avant une conversation, un appel ou une prise de parole importante.',
      steps: [
        'Tire la langue vers le haut, le bas, la gauche et la droite, 10 fois chaque.',
        'Fais claquer ta langue comme des sabots, 20 fois.',
        'Prononce lentement et distinctement « bdgptk » dix fois de suite.',
      ],
      prompt: '',
    },
    breathing: {
      title: 'Respiration comptée',
      summary: 'Respiration régulière, voix régulière et moins de trac.',
      when: 'Quand ta voix tremble ou que tu manques d’air avant la fin de la phrase.',
      steps: [
        'Inspire par le nez sur 4 temps, retiens sur 4.',
        'Expire lentement sur 8 temps avec le son « s-s-s ».',
        'Répète 10 fois, puis dis une phrase sur une seule expiration.',
      ],
      prompt: '',
    },
  },
}
