// Exercise library texts. Rules (thresholds, sets, periods) live in the backend library.json.
import type { ExerciseTexts } from '~/shared/lib/exercises'

export const EXERCISES_EN: ExerciseTexts = {
  problems: {
    fillers: {
      title: 'Filler words',
      description:
        '“Um”, “like”, “you know”, “basically” fill the gaps while your brain looks for the next thought. Listeners hear them more often than you think and stop trusting how confident your answer sounds.',
      unit: 'per 100 words',
    },
    repeats: {
      title: 'Repeated words',
      description:
        'The same word comes up several times in a row. Your speech sounds thin and the thought seems to go in circles, even when it is spot on.',
      unit: 'per 100 words',
    },
    pauses: {
      title: 'Long pauses',
      description:
        'Stops longer than a second and a half in the middle of a thought. A short pause holds attention, a long one sounds like you lost the thread.',
      unit: 'per minute',
    },
    pace_fast: {
      title: 'Pace too fast',
      description:
        'More than 170 words per minute: listeners can’t keep up, word endings get swallowed, and your nerves show more.',
      unit: 'words per minute',
    },
    pace_slow: {
      title: 'Pace too slow',
      description: 'Fewer than 95 words per minute: listeners drift off before you finish your thought.',
      unit: 'words per minute',
    },
    short: {
      title: 'Short answers',
      description:
        'The answer ends in under half a minute. The thought has no time to unfold: there’s no example and no conclusion.',
      unit: 'seconds of speech',
    },
  },
  exercises: {
    'pause-instead': {
      title: 'A pause instead of a filler',
      summary: 'Teaches you to stay silent where you used to say “um” and “like”.',
      when: 'When your answer has 4 or more filler words per 100 words.',
      steps: [
        'Pick any topic and talk for 30 seconds.',
        'After each complete thought, pause for one breath.',
        'Feel the urge to say “um”? Close your mouth and stay quiet until the next word comes.',
      ],
      prompt: 'Talk for 30 seconds. After each thought, take a breath instead of saying “um” or “like”.',
    },
    'banned-word': {
      title: 'Banned word',
      summary: 'Switches off your most frequent filler word for a whole minute of talking.',
      when: 'When the first exercise didn’t help and there are still lots of fillers.',
      steps: [
        'Check your analysis to see which filler word you use most.',
        'Talk on a topic for a minute without saying it even once.',
        'Slipped? Don’t stop, just start the next sentence more slowly.',
      ],
      prompt: 'A minute of speech without your main filler word. Slipped? Keep going, but slower.',
    },
    'filler-count': {
      title: 'Record and count',
      summary: 'Tunes your ear to your fillers: you start noticing them before you say them.',
      when: 'When fillers stick around for several weeks in a row.',
      steps: [
        'Record a one-minute story about your day on your phone.',
        'Listen back and count every “um”, “like” and “you know”.',
        'Write down the number and repeat the next day. The goal: fewer each time.',
      ],
      prompt: '',
    },
    synonyms: {
      title: 'Synonyms on the fly',
      summary: 'Expands your vocabulary in the moment: no word comes up twice.',
      when: 'When your answer has 3 or more repeats per 100 words.',
      steps: [
        'Talk on a topic for 45 seconds.',
        'Use each noun and verb only once.',
        'For the second mention, find a synonym or pronoun, or rephrase the sentence.',
      ],
      prompt: 'Talk for 45 seconds and don’t repeat a single meaningful word.',
    },
    'synonym-chain': {
      title: 'Synonym chain',
      summary: 'Builds the word stock your brain draws replacements from in conversation.',
      when: 'When repeats remain after the online exercise.',
      steps: [
        'Pick a simple word: “good”, “do”, “say”.',
        'In one minute, name as many synonyms out loud as you can.',
        'A new word every day; write down the best five synonyms.',
      ],
      prompt: '',
    },
    'answer-frame': {
      title: 'Answer frame',
      summary: 'Gives your thought support, so you don’t have to stop and search for what comes next.',
      when: 'When you have 3 or more long pauses per minute.',
      steps: [
        'Start with a point: one sentence on what you think.',
        'Give an example from life or from something you’ve seen.',
        'Finish with a conclusion: “so…” or “that’s why…”.',
      ],
      prompt: 'Point → example → conclusion. 45 seconds without long stops.',
    },
    associations: {
      title: 'Non-stop associations',
      summary: 'Trains your mind to come up with the next word without getting stuck.',
      when: 'When the frame didn’t help and pauses are still long.',
      steps: [
        'Name a topic and spend 30 seconds saying everything connected to it.',
        'Don’t judge or correct yourself, just don’t go quiet.',
        'Mind gone blank? Describe what you see right now, then get back to the topic.',
      ],
      prompt: '30 seconds of associations on the topic. The main thing is not to go quiet.',
    },
    'object-story': {
      title: 'The story of one object',
      summary: 'Teaches you to find something to say about anything, with no preparation.',
      when: 'When pauses persist and you’ve already done the online exercises.',
      steps: [
        'Grab the first object you see on your desk.',
        'Talk about it for a minute: where it came from, what it’s for, what it would say about you.',
        'Do this once a day with a new object.',
      ],
      prompt: '',
    },
    dictation: {
      title: 'Dictating a note',
      summary: 'Brings back a calm pace: the way you talk when someone is writing it down.',
      when: 'When your pace is above 170 words per minute.',
      steps: [
        'Imagine someone is writing down your words by hand.',
        'Talk for 45 seconds so they can keep up.',
        'Finish word endings clearly and pause at full stops.',
      ],
      prompt: 'Talk as if someone is writing you down by hand. 45 seconds, no rush.',
    },
    'water-mouth': {
      title: 'Water in your mouth',
      summary: 'An old announcer’s exercise: slows your speech down and makes it clearer.',
      when: 'When your pace doesn’t drop after the online exercise.',
      steps: [
        'Take a little water in your mouth, just enough that you can still talk.',
        'Talk for a minute about anything, trying to be clear and not spill.',
        'Right after, say the same thing without water and notice how much cleaner it sounds.',
      ],
      prompt: '',
    },
    'slow-twisters': {
      title: 'Tongue twisters, slowly',
      summary: 'Articulation discipline: clear, not fast.',
      when: 'When your speech is fast and word endings get lost.',
      steps: [
        'Pick three tongue twisters, for example “She sells seashells by the seashore”.',
        'Say each one five times very slowly, pronouncing every sound.',
        'Speed up only once you don’t stumble at the slow pace.',
      ],
      prompt: '',
    },
    'fast-retell': {
      title: 'Quick retelling',
      summary: 'Speeds up your speech: say the main thing in a short time.',
      when: 'When your pace is below 95 words per minute.',
      steps: [
        'Think of a film, a book or a news story.',
        'Retell it in 30 seconds, making sure you get through the whole plot.',
        'Don’t dwell on details: only the main points, and keep moving.',
      ],
      prompt: 'Retell a film or a news story in 30 seconds. Get all the main points in.',
    },
    'timed-reading': {
      title: 'Timed reading aloud',
      summary: 'Lets you feel a natural pace and hold it.',
      when: 'When a slow pace remains after the online exercise.',
      steps: [
        'Open an article and set a timer for one minute.',
        'Read aloud at a conversational pace, not a dictation pace.',
        'Count the words: the goal is 120 to 150 per minute.',
      ],
      prompt: '',
    },
    'minute-nonstop': {
      title: 'A minute non-stop',
      summary: 'Gets you used to finishing your answer instead of cutting it off mid-sentence.',
      when: 'When your answers are shorter than 35 seconds.',
      steps: [
        'Pick a topic and talk for exactly one minute.',
        'Ran out of thought? Add an example, a comparison or a story.',
        'Don’t stop until the signal sounds.',
      ],
      prompt: 'Talk for a full minute. Ran out of thought? Add an example or a story.',
    },
    'prep-formula': {
      title: 'The PREP formula',
      summary:
        'A structure that naturally stretches your answer into a full one: point, reason, example, point.',
      when: 'When your answers stay short after “A minute non-stop”.',
      steps: [
        'Point: what you think.',
        'Reason: why you think so.',
        'Example: a case from life.',
        'Point again: a one-sentence conclusion.',
      ],
      prompt: 'Point → reason → example → point. One minute to answer.',
    },
    articulation: {
      title: 'Articulation warm-up',
      summary: 'Five minutes before you speak, and your tongue won’t trip.',
      when: 'Before an important conversation, call or talk.',
      steps: [
        'Stick your tongue up, down, left and right, 10 times each.',
        'Click your tongue like clopping hooves, 20 times.',
        'Slowly and clearly say “bdgptk” ten times in a row.',
      ],
      prompt: '',
    },
    breathing: {
      title: 'Counted breathing',
      summary: 'Steady breathing means a steady voice and less nervousness.',
      when: 'When your voice shakes or you run out of air before the end of a sentence.',
      steps: [
        'Breathe in through your nose for 4 counts, hold for 4.',
        'Breathe out slowly for 8 counts with an “s-s-s” sound.',
        'Repeat 10 times, then say a sentence on a single breath.',
      ],
      prompt: '',
    },
  },
}
