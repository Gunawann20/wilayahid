export class WilayahError extends Error {
  constructor(message, code = 'api_error', status = 0) {
    super(message);
    this.name = 'WilayahError';
    this.code = code;
    this.status = status;
  }
}
