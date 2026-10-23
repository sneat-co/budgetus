export class FrozenEntryCommand<TRequest, TResponse> {
  private request?: TRequest;

  get pending(): boolean {
    return this.request !== undefined;
  }

  freeze(request: TRequest): TRequest {
    return (this.request ??= request);
  }

  async send(
    request: TRequest,
    sender: (request: TRequest) => Promise<TResponse>,
  ): Promise<TResponse> {
    const frozen = this.freeze(request);
    const response = await sender(frozen);
    this.request = undefined;
    return response;
  }

  async retry(
    sender: (request: TRequest) => Promise<TResponse>,
  ): Promise<TResponse> {
    if (!this.request) throw new Error('There is no frozen request to retry');
    const response = await sender(this.request);
    this.request = undefined;
    return response;
  }

  clear(): void {
    this.request = undefined;
  }
}
