import type { ClientErrorCode, Result } from '@shared/contract'

export class RequestError extends Error {
  readonly code: ClientErrorCode
  readonly status?: number

  constructor(error: { code: ClientErrorCode; message: string; status?: number }) {
    super(error.message)
    this.name = 'RequestError'
    this.code = error.code
    this.status = error.status
  }
}

export function unwrap<T>(result: Result<T>): T {
  if (result.ok) return result.data
  throw new RequestError(result.error)
}

export function errorMessage(error: unknown): string {
  if (error instanceof Error) return error.message
  return 'Ha ocurrido un error inesperado'
}
