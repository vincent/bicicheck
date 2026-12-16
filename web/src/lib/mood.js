// Maps the 1-5 score stored by the backend onto the three-face scale riders see.
export const FACE_SCORE = { great: 5, okay: 3, broken: 1 }

export function moodFor(score) {
  if (score == null) return 'none'
  return score >= 4 ? 'good' : score >= 2.5 ? 'mid' : 'bad'
}

export const FACE_OF_MOOD = { good: 'great', mid: 'okay', bad: 'broken', none: 'okay' }
