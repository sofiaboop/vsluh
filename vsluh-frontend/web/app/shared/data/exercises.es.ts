// Exercise library texts. Rules (thresholds, sets, periods) live in the backend library.json.
import type { ExerciseTexts } from '~/shared/lib/exercises'

export const EXERCISES_ES: ExerciseTexts = {
  problems: {
    fillers: {
      title: 'Muletillas',
      description:
        '«Eh», «o sea», «bueno», «pues» llenan los huecos mientras tu cerebro busca la siguiente idea. Quien escucha las oye más de lo que crees y deja de confiar en la seguridad de tu respuesta.',
      unit: 'por cada 100 palabras',
    },
    repeats: {
      title: 'Palabras repetidas',
      description:
        'La misma palabra suena varias veces seguidas. El discurso parece pobre y la idea da vueltas en el mismo sitio, aunque sea acertada.',
      unit: 'por cada 100 palabras',
    },
    pauses: {
      title: 'Pausas largas',
      description:
        'Paradas de más de segundo y medio en mitad de una idea. Una pausa corta mantiene la atención; una larga suena a que perdiste el hilo.',
      unit: 'por minuto',
    },
    pace_fast: {
      title: 'Ritmo demasiado rápido',
      description:
        'Más de 170 palabras por minuto: quien escucha no sigue la idea, te comes los finales de las palabras y los nervios se notan más.',
      unit: 'palabras por minuto',
    },
    pace_slow: {
      title: 'Ritmo demasiado lento',
      description:
        'Menos de 95 palabras por minuto: la atención de quien escucha se va antes de que termines la idea.',
      unit: 'palabras por minuto',
    },
    short: {
      title: 'Respuestas cortas',
      description:
        'La respuesta termina antes de medio minuto. La idea no llega a desarrollarse: no hay ejemplo ni conclusión.',
      unit: 'segundos de habla',
    },
  },
  exercises: {
    'pause-instead': {
      title: 'Una pausa en lugar de una muletilla',
      summary: 'Te enseña a callar donde antes decías «eh» y «o sea».',
      when: 'Cuando tu respuesta tiene 4 o más muletillas por cada 100 palabras.',
      steps: [
        'Elige cualquier tema y habla 30 segundos.',
        'Después de cada idea completa, haz una pausa de una respiración.',
        '¿Sientes ganas de decir «eh»? Cierra la boca y calla hasta que llegue la siguiente palabra.',
      ],
      prompt: 'Habla 30 segundos. Después de cada idea, respira en lugar de decir «eh» o «bueno».',
    },
    'banned-word': {
      title: 'Palabra prohibida',
      summary: 'Desactiva tu muletilla más frecuente durante un minuto entero de habla.',
      when: 'Cuando el primer ejercicio no ayudó y sigue habiendo muchas muletillas.',
      steps: [
        'Mira en el análisis cuál es tu muletilla más frecuente.',
        'Habla un minuto sobre un tema sin decirla ni una vez.',
        '¿Se te escapó? No pares, empieza la siguiente frase más despacio.',
      ],
      prompt: 'Un minuto hablando sin tu muletilla principal. ¿Se te escapó? Sigue, pero más despacio.',
    },
    'filler-count': {
      title: 'Grabar y contar',
      summary: 'Afina tu oído para tus muletillas: empiezas a notarlas antes de decirlas.',
      when: 'Cuando las muletillas se mantienen varias semanas seguidas.',
      steps: [
        'Graba en el móvil un relato de un minuto sobre tu día.',
        'Escúchalo y cuenta cada «eh», «o sea» y «bueno».',
        'Apunta el número y repítelo al día siguiente. El objetivo: cada vez menos.',
      ],
      prompt: '',
    },
    synonyms: {
      title: 'Sinónimos al vuelo',
      summary: 'Amplía tu vocabulario en el momento: ninguna palabra suena dos veces.',
      when: 'Cuando tu respuesta tiene 3 o más repeticiones por cada 100 palabras.',
      steps: [
        'Habla 45 segundos sobre un tema.',
        'Usa cada sustantivo y cada verbo solo una vez.',
        'Para la segunda mención, busca un sinónimo, un pronombre o reformula la frase.',
      ],
      prompt: 'Habla 45 segundos sin repetir ninguna palabra importante.',
    },
    'synonym-chain': {
      title: 'Cadena de sinónimos',
      summary: 'Entrena el repertorio del que tu cerebro saca reemplazos al conversar.',
      when: 'Cuando las repeticiones siguen después del ejercicio en línea.',
      steps: [
        'Elige una palabra sencilla: «bueno», «hacer», «decir».',
        'En un minuto, di en voz alta todos los sinónimos que puedas.',
        'Cada día una palabra nueva; apunta los cinco mejores sinónimos.',
      ],
      prompt: '',
    },
    'answer-frame': {
      title: 'Esqueleto de la respuesta',
      summary: 'Le da apoyo a tu idea, así no tienes que pararte a buscar cómo seguir.',
      when: 'Cuando tienes 3 o más pausas largas por minuto.',
      steps: [
        'Empieza con una tesis: una frase sobre lo que piensas.',
        'Da un ejemplo de la vida o de algo que hayas visto.',
        'Termina con una conclusión: «por eso…» o «así que…».',
      ],
      prompt: 'Tesis → ejemplo → conclusión. 45 segundos sin paradas largas.',
    },
    associations: {
      title: 'Asociaciones sin parar',
      summary: 'Acostumbra a tu cabeza a soltar la siguiente palabra sin atascarse.',
      when: 'Cuando el esqueleto no ayudó y las pausas siguen siendo largas.',
      steps: [
        'Di un tema y habla 30 segundos de todo lo que tenga que ver con él.',
        'No te juzgues ni te corrijas: lo importante es no callarte.',
        '¿Mente en blanco? Describe lo que ves ahora mismo y vuelve al tema.',
      ],
      prompt: '30 segundos de asociaciones sobre el tema. Lo importante es no callarte.',
    },
    'object-story': {
      title: 'La historia de un objeto',
      summary: 'Te enseña a encontrar qué decir sobre cualquier cosa, sin preparación.',
      when: 'Cuando las pausas siguen y ya hiciste los ejercicios en línea.',
      steps: [
        'Toma el primer objeto que veas en la mesa.',
        'Habla de él un minuto: de dónde viene, para qué sirve, qué diría de ti.',
        'Hazlo una vez al día con un objeto nuevo.',
      ],
      prompt: '',
    },
    dictation: {
      title: 'Dicto una nota',
      summary: 'Recupera un ritmo tranquilo: así se habla cuando alguien está tomando nota.',
      when: 'Cuando tu ritmo supera las 170 palabras por minuto.',
      steps: [
        'Imagina que alguien escribe a mano lo que dices.',
        'Habla 45 segundos de forma que pueda seguirte.',
        'Pronuncia bien los finales de las palabras y haz una pausa en cada punto.',
      ],
      prompt: 'Habla como si alguien te escribiera a mano. 45 segundos, sin prisa.',
    },
    'water-mouth': {
      title: 'Agua en la boca',
      summary: 'Un viejo ejercicio de locutores: frena el habla y la hace más clara.',
      when: 'Cuando el ritmo no baja después del ejercicio en línea.',
      steps: [
        'Toma un poco de agua en la boca, lo justo para poder hablar.',
        'Habla un minuto de lo que sea, intentando sonar claro y sin derramarla.',
        'Justo después, di lo mismo sin agua y fíjate en lo limpio que suena.',
      ],
      prompt: '',
    },
    'slow-twisters': {
      title: 'Trabalenguas despacio',
      summary: 'Disciplina de articulación: claro, no rápido.',
      when: 'Cuando hablas rápido y se pierden los finales de las palabras.',
      steps: [
        'Elige tres trabalenguas, por ejemplo «Tres tristes tigres tragaban trigo en un trigal».',
        'Di cada uno cinco veces muy despacio, pronunciando cada sonido.',
        'Acelera solo cuando no te trabes a ritmo lento.',
      ],
      prompt: '',
    },
    'fast-retell': {
      title: 'Resumen rápido',
      summary: 'Acelera tu habla: decir lo esencial en poco tiempo.',
      when: 'Cuando tu ritmo está por debajo de 95 palabras por minuto.',
      steps: [
        'Piensa en una película, un libro o una noticia.',
        'Cuéntala en 30 segundos, de forma que te dé tiempo a contar toda la trama.',
        'No te detengas en los detalles: solo lo esencial y sin parar.',
      ],
      prompt: 'Cuenta una película o una noticia en 30 segundos. Que te dé tiempo a decir lo esencial.',
    },
    'timed-reading': {
      title: 'Lectura en voz alta cronometrada',
      summary: 'Te hace sentir un ritmo natural y mantenerlo.',
      when: 'Cuando el ritmo lento sigue después del ejercicio en línea.',
      steps: [
        'Abre un artículo y pon un minuto en el cronómetro.',
        'Lee en voz alta a ritmo de conversación, no de dictado.',
        'Cuenta las palabras: el objetivo es entre 120 y 150 por minuto.',
      ],
      prompt: '',
    },
    'minute-nonstop': {
      title: 'Un minuto sin parar',
      summary: 'Te acostumbra a terminar la respuesta en lugar de cortarla a medias.',
      when: 'Cuando tus respuestas duran menos de 35 segundos.',
      steps: [
        'Elige un tema y habla exactamente un minuto.',
        '¿Se acabó la idea? Añade un ejemplo, una comparación o una historia.',
        'No pares hasta que suene la señal.',
      ],
      prompt: 'Habla un minuto entero. ¿Se acabó la idea? Añade un ejemplo o una historia.',
    },
    'prep-formula': {
      title: 'La fórmula PREP',
      summary:
        'Una estructura que por sí sola alarga la respuesta hasta hacerla completa: postura, razón, ejemplo, postura.',
      when: 'Cuando tus respuestas siguen siendo cortas después de «Un minuto sin parar».',
      steps: [
        'Postura: lo que piensas.',
        'Razón: por qué lo piensas.',
        'Ejemplo: un caso de la vida.',
        'Postura otra vez: la conclusión en una frase.',
      ],
      prompt: 'Postura → razón → ejemplo → postura. Un minuto para responder.',
    },
    articulation: {
      title: 'Calentamiento de articulación',
      summary: 'Cinco minutos antes de hablar y la lengua no se te traba.',
      when: 'Antes de una conversación, una llamada o una presentación importante.',
      steps: [
        'Saca la lengua hacia arriba, abajo, izquierda y derecha, 10 veces cada una.',
        'Chasquea la lengua como el trote de unos cascos, 20 veces.',
        'Di despacio y con claridad «bdgptk» diez veces seguidas.',
      ],
      prompt: '',
    },
    breathing: {
      title: 'Respiración contada',
      summary: 'Respiración estable, voz estable y menos nervios.',
      when: 'Cuando te tiembla la voz o te falta aire antes de terminar la frase.',
      steps: [
        'Inhala por la nariz contando hasta 4 y aguanta 4.',
        'Exhala despacio contando hasta 8 con el sonido «s-s-s».',
        'Repite 10 veces y luego di una frase en una sola exhalación.',
      ],
      prompt: '',
    },
  },
}
