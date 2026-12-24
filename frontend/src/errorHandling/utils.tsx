import { ApolloError } from '@apollo/client';
import type { ErrorContext } from 'react-oidc-context';

export enum ErrorTypes {
  ApolloError,
  AuthError,
  RenderError,
  GenericError,
}

export type ApolloErrorCatcher = {
  onError: (err: ApolloError) => void;
};

export type SupportedError = ApolloError | ErrorContext | Error;

export type EnrichedError = SupportedError & {
  entity?: string;
};

export class CustomError {
  private type: ErrorTypes;
  private error: SupportedError;
  constructor(type: ErrorTypes, error: SupportedError) {
    this.type = type;
    this.error = error;
  }
  getType = () => this.type;
  getError = <T extends SupportedError = SupportedError>(): T =>
    this.error as T;
  getErrorMessage = (): string => {
    let err;
    switch (this.type) {
      case ErrorTypes.RenderError:
        err = this.error as Error;
        return err.message;
      case ErrorTypes.AuthError:
        err = this.error as ErrorContext;
        return err.message;
      case ErrorTypes.ApolloError:
        err = this.error as ApolloError;
        return err.message;
      default:
        err = this.error as Error;
        return err.message;
    }
  };
}

export const hasRenderingError = (errorsQueue: CustomError[]) =>
  errorsQueue.map(e => e.getType()).includes(ErrorTypes.RenderError);

/**
 * The error with the words of the Kubernetes API as its message: qlkube's own
 * message names only the operation that failed, while the API's Status (e.g.
 * the CEL message of a refused object) is in extensions.responseBody.
 */
export const withApiMessage = (error: ApolloError): ApolloError => {
  const words = error.graphQLErrors
    .map(graphQLError => {
      const body = graphQLError.extensions?.responseBody as
        | { message?: unknown }
        | string
        | undefined;
      if (typeof body === 'string') return body;
      return typeof body?.message === 'string' ? body.message : '';
    })
    .filter(text => text !== '');
  if (words.length === 0) return error;
  return new ApolloError({
    graphQLErrors: error.graphQLErrors,
    protocolErrors: error.protocolErrors,
    clientErrors: error.clientErrors,
    networkError: error.networkError,
    errorMessage: words.join(' '),
  });
};
