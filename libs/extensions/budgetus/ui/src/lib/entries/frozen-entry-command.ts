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

  clear(): void {
    this.request = undefined;
  }
}
