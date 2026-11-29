// Exercise library texts. Rules (thresholds, sets, periods) live in the backend library.json.
import type { ExerciseTexts } from '~/shared/lib/exercises'

export const EXERCISES_PT: ExerciseTexts = {
  problems: {
    fillers: {
      title: 'Vícios de linguagem',
      description:
        '“Tipo”, “né”, “então”, “é…” preenchem os vazios enquanto seu cérebro procura a próxima ideia. Quem ouve percebe isso mais do que você imagina e deixa de confiar na segurança da sua resposta.',
      unit: 'a cada 100 palavras',
    },
    repeats: {
      title: 'Palavras repetidas',
      description:
        'A mesma palavra aparece várias vezes seguidas. A fala parece pobre e a ideia parece andar em círculos, mesmo quando está certeira.',
      unit: 'a cada 100 palavras',
    },
    pauses: {
      title: 'Pausas longas',
      description:
        'Paradas de mais de um segundo e meio no meio de uma ideia. Uma pausa curta prende a atenção; uma longa soa como se você tivesse perdido o fio.',
      unit: 'por minuto',
    },
    pace_fast: {
      title: 'Ritmo rápido demais',
      description:
        'Mais de 170 palavras por minuto: quem ouve não acompanha a ideia, o final das palavras some e o nervosismo fica mais evidente.',
      unit: 'palavras por minuto',
    },
    pace_slow: {
      title: 'Ritmo lento demais',
      description:
        'Menos de 95 palavras por minuto: a atenção de quem ouve vai embora antes de você concluir a ideia.',
      unit: 'palavras por minuto',
    },
    short: {
      title: 'Respostas curtas',
      description:
        'A resposta termina em menos de meio minuto. A ideia não tem tempo de se desenvolver: falta exemplo e conclusão.',
      unit: 'segundos de fala',
    },
  },
  exercises: {
    'pause-instead': {
      title: 'Uma pausa no lugar do vício',
      summary: 'Ensina você a ficar em silêncio onde antes saía “tipo” e “né”.',
      when: 'Quando sua resposta tem 4 ou mais vícios de linguagem a cada 100 palavras.',
      steps: [
        'Escolha qualquer tema e fale por 30 segundos.',
        'Depois de cada ideia completa, faça uma pausa de uma respiração.',
        'Sentiu vontade de dizer “tipo”? Feche a boca e fique em silêncio até a próxima palavra aparecer.',
      ],
      prompt: 'Fale por 30 segundos. Depois de cada ideia, respire em vez de dizer “tipo” ou “né”.',
    },
    'banned-word': {
      title: 'Palavra proibida',
      summary: 'Desliga seu vício de linguagem mais frequente durante um minuto inteiro de fala.',
      when: 'Quando o primeiro exercício não ajudou e ainda há muitos vícios.',
      steps: [
        'Veja na análise qual é o seu vício de linguagem mais frequente.',
        'Fale por um minuto sobre um tema sem dizê-lo nenhuma vez.',
        'Escapou? Não pare, só comece a próxima frase mais devagar.',
      ],
      prompt: 'Um minuto de fala sem o seu principal vício de linguagem. Escapou? Continue, mais devagar.',
    },
    'filler-count': {
      title: 'Gravar e contar',
      summary: 'Treina seu ouvido para os seus vícios: você começa a notá-los antes de falar.',
      when: 'Quando os vícios persistem por várias semanas seguidas.',
      steps: [
        'Grave no celular um relato de um minuto sobre o seu dia.',
        'Ouça e conte cada “tipo”, “né” e “então”.',
        'Anote o número e repita no dia seguinte. O objetivo: menos a cada vez.',
      ],
      prompt: '',
    },
    synonyms: {
      title: 'Sinônimos na hora',
      summary: 'Amplia seu vocabulário no momento: nenhuma palavra aparece duas vezes.',
      when: 'Quando sua resposta tem 3 ou mais repetições a cada 100 palavras.',
      steps: [
        'Fale por 45 segundos sobre um tema.',
        'Use cada substantivo e cada verbo uma única vez.',
        'Na segunda menção, procure um sinônimo, um pronome ou reformule a frase.',
      ],
      prompt: 'Fale por 45 segundos sem repetir nenhuma palavra importante.',
    },
    'synonym-chain': {
      title: 'Corrente de sinônimos',
      summary: 'Treina o repertório de onde seu cérebro tira substitutos na conversa.',
      when: 'Quando as repetições continuam depois do exercício online.',
      steps: [
        'Escolha uma palavra simples: “bom”, “fazer”, “dizer”.',
        'Em um minuto, diga em voz alta o máximo de sinônimos que conseguir.',
        'Uma palavra nova por dia; anote os cinco melhores sinônimos.',
      ],
      prompt: '',
    },
    'answer-frame': {
      title: 'Estrutura da resposta',
      summary: 'Dá apoio à sua ideia, assim você não precisa parar para procurar como continuar.',
      when: 'Quando há 3 ou mais pausas longas por minuto.',
      steps: [
        'Comece com uma tese: uma frase sobre o que você pensa.',
        'Dê um exemplo da vida ou de algo que você viu.',
        'Termine com uma conclusão: “por isso…” ou “é por isso que…”.',
      ],
      prompt: 'Tese → exemplo → conclusão. 45 segundos sem paradas longas.',
    },
    associations: {
      title: 'Associações sem parar',
      summary: 'Acostuma sua cabeça a soltar a próxima palavra sem travar.',
      when: 'Quando a estrutura não ajudou e as pausas continuam longas.',
      steps: [
        'Diga um tema e fale por 30 segundos tudo o que tiver a ver com ele.',
        'Não se julgue nem se corrija: o importante é não ficar calado.',
        'Deu branco? Descreva o que você está vendo agora e volte ao tema.',
      ],
      prompt: '30 segundos de associações sobre o tema. O importante é não ficar calado.',
    },
    'object-story': {
      title: 'A história de um objeto',
      summary: 'Ensina você a encontrar o que dizer sobre qualquer coisa, sem preparação.',
      when: 'Quando as pausas persistem e você já fez os exercícios online.',
      steps: [
        'Pegue o primeiro objeto que estiver na mesa.',
        'Fale sobre ele por um minuto: de onde veio, para que serve, o que diria sobre você.',
        'Faça isso uma vez por dia com um objeto novo.',
      ],
      prompt: '',
    },
    dictation: {
      title: 'Ditando um recado',
      summary: 'Traz de volta um ritmo calmo: é assim que se fala quando alguém está anotando.',
      when: 'Quando seu ritmo passa de 170 palavras por minuto.',
      steps: [
        'Imagine que alguém está anotando à mão o que você diz.',
        'Fale por 45 segundos de um jeito que a pessoa consiga acompanhar.',
        'Pronuncie bem o final das palavras e faça uma pausa em cada ponto.',
      ],
      prompt: 'Fale como se alguém estivesse anotando à mão. 45 segundos, sem pressa.',
    },
    'water-mouth': {
      title: 'Água na boca',
      summary: 'Um velho exercício de locutores: desacelera a fala e a deixa mais clara.',
      when: 'Quando o ritmo não diminui depois do exercício online.',
      steps: [
        'Coloque um pouco de água na boca, só o suficiente para ainda conseguir falar.',
        'Fale por um minuto sobre qualquer coisa, tentando ser claro e sem derramar.',
        'Logo depois, diga o mesmo sem água e perceba como soa mais limpo.',
      ],
      prompt: '',
    },
    'slow-twisters': {
      title: 'Trava-línguas devagar',
      summary: 'Disciplina de articulação: claro, não rápido.',
      when: 'Quando a fala é rápida e o final das palavras se perde.',
      steps: [
        'Escolha três trava-línguas, por exemplo “O rato roeu a roupa do rei de Roma”.',
        'Diga cada um cinco vezes bem devagar, pronunciando cada som.',
        'Acelere só quando não tropeçar no ritmo lento.',
      ],
      prompt: '',
    },
    'fast-retell': {
      title: 'Resumo rápido',
      summary: 'Acelera sua fala: dizer o principal em pouco tempo.',
      when: 'Quando seu ritmo está abaixo de 95 palavras por minuto.',
      steps: [
        'Pense em um filme, um livro ou uma notícia.',
        'Conte em 30 segundos, de forma a dar tempo de contar a história inteira.',
        'Não se prenda aos detalhes: só o principal e sem parar.',
      ],
      prompt: 'Conte um filme ou uma notícia em 30 segundos. Dê um jeito de falar todo o principal.',
    },
    'timed-reading': {
      title: 'Leitura em voz alta cronometrada',
      summary: 'Faz você sentir um ritmo natural e mantê-lo.',
      when: 'Quando o ritmo lento continua depois do exercício online.',
      steps: [
        'Abra um artigo e marque um minuto no cronômetro.',
        'Leia em voz alta no ritmo de uma conversa, não de um ditado.',
        'Conte as palavras: o objetivo é de 120 a 150 por minuto.',
      ],
      prompt: '',
    },
    'minute-nonstop': {
      title: 'Um minuto sem parar',
      summary: 'Acostuma você a concluir a resposta em vez de cortá-la no meio.',
      when: 'Quando suas respostas duram menos de 35 segundos.',
      steps: [
        'Escolha um tema e fale exatamente um minuto.',
        'A ideia acabou? Acrescente um exemplo, uma comparação ou uma história.',
        'Não pare até tocar o sinal.',
      ],
      prompt: 'Fale um minuto inteiro. A ideia acabou? Acrescente um exemplo ou uma história.',
    },
    'prep-formula': {
      title: 'A fórmula PREP',
      summary:
        'Uma estrutura que, por si só, estende a resposta até ficar completa: posição, razão, exemplo, posição.',
      when: 'Quando suas respostas continuam curtas depois de “Um minuto sem parar”.',
      steps: [
        'Posição: o que você pensa.',
        'Razão: por que você pensa assim.',
        'Exemplo: um caso da vida.',
        'Posição de novo: a conclusão em uma frase.',
      ],
      prompt: 'Posição → razão → exemplo → posição. Um minuto para responder.',
    },
    articulation: {
      title: 'Aquecimento de articulação',
      summary: 'Cinco minutos antes de falar, e a língua não enrola.',
      when: 'Antes de uma conversa, ligação ou apresentação importante.',
      steps: [
        'Mova a língua para cima, para baixo, para a esquerda e para a direita, 10 vezes cada.',
        'Estale a língua como o trote de cascos, 20 vezes.',
        'Diga devagar e com clareza “bdgptk” dez vezes seguidas.',
      ],
      prompt: '',
    },
    breathing: {
      title: 'Respiração contada',
      summary: 'Respiração estável, voz estável e menos nervosismo.',
      when: 'Quando a voz treme ou falta ar antes do fim da frase.',
      steps: [
        'Inspire pelo nariz contando até 4 e segure por 4.',
        'Expire devagar contando até 8 com o som “s-s-s”.',
        'Repita 10 vezes e depois diga uma frase em uma única expiração.',
      ],
      prompt: '',
    },
  },
}
