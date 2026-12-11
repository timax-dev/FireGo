export interface SocketConnectionState {
  token?: string;
  wsAddr?: string;
}

export function shouldOpenSocket(state: SocketConnectionState): boolean {
  return Boolean(state.token && state.wsAddr);
}
