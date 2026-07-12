// src/app/core/utils/wails-errors.ts

export interface ErrorJSON {
  code: StatusCode;
  message: string;
}

export function ErrorMapToJSON(e: unknown): ErrorJSON {
  if (e instanceof Error) {
    try {
      return JSON.parse(e.message) as ErrorJSON;
    } catch {
      return {
        code: StatusCode.UNKNOWN,
        message: e.message,
      };
    }
  } else if (typeof e === 'string') {
    try {
      return JSON.parse(e) as ErrorJSON;
    } catch {
      return {
        code: StatusCode.UNKNOWN,
        message: e,
      };
    }
  } else {
    return {
      code: StatusCode.INTERNAL,
      message: 'An unexpected application error occurred.',
    };
  }
}

export interface Response<T> {
  data: T | null;
  error: ErrorJSON | null;
}

export async function gRPC<T>(task: () => Promise<T>): Promise<Response<T>> {
  try {
    const data = await task();
    return { data, error: null };
  } catch (e: unknown) {
    return { data: null, error: ErrorMapToJSON(e) };
  }
}

export enum StatusCode {
  OK = 0,
  CANCELLED = 1,
  UNKNOWN = 2,
  INVALID_ARGUMENT = 3,
  DEADLINE_EXCEEDED = 4,
  NOT_FOUND = 5,
  ALREADY_EXISTS = 6,
  PERMISSION_DENIED = 7,
  RESOURCE_EXHAUSTED = 8,
  FAILED_PRECONDITION = 9,
  ABORTED = 10,
  OUT_OF_RANGE = 11,
  UNIMPLEMENTED = 12,
  INTERNAL = 13,
  UNAVAILABLE = 14,
  DATA_LOSS = 15,
  UNAUTHENTICATED = 16,
}
