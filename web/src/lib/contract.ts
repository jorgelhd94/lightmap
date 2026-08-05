/**
 * What a verb and a status code look like. One module, on the same principle as the callout
 * tones: a method that needs a colour gets an entry here, never a decision inside a component.
 */
export const METHOD_META: Record<string, string> = {
  GET: 'bg-success-soft text-success',
  POST: 'bg-contract-soft text-contract',
  PUT: 'bg-question-soft text-question',
  PATCH: 'bg-question-soft text-question',
  DELETE: 'bg-danger-soft text-danger',
  HEAD: 'bg-raised text-ink-2',
  OPTIONS: 'bg-raised text-ink-2',
  GRPC: 'bg-flow-soft text-flow',
  KAFKA: 'bg-flow-soft text-flow',
}

export const methodTone = (method: string) => METHOD_META[method.toUpperCase()] ?? 'bg-raised text-ink-2'

/** Read off the first digit, so a code nobody enumerated still lands somewhere sensible. */
export function statusTone(status: string): string {
  switch (status.trim()[0]) {
    case '2':
      return 'bg-success-soft text-success'
    case '3':
      return 'bg-contract-soft text-contract'
    case '4':
      return 'bg-question-soft text-question'
    case '5':
      return 'bg-danger-soft text-danger'
    default:
      return 'bg-raised text-ink-2'
  }
}
