import { WSMessage, WSMessageType, WSJoinPayload, WSMessagePayload, WSTypingPayload } from '@/types';

class WebSocketService {
  private ws: WebSocket | null = null;
  private url: string;
  private reconnectInterval = 5000;
  private shouldReconnect = true;
  private messageHandlers: Map<WSMessageType, (message: WSMessage) => void> = new Map();
  private onOpen?: () => void;
  private onClose?: () => void;
  private onError?: (error: Event) => void;

  constructor(url: string) {
    this.url = url;
  }

  connect(token: string) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      console.log('WebSocket already connected, skipping connection');
      return;
    }

    console.log('Attempting WebSocket connection with token:', token ? 'present' : 'missing');
    this.ws = new WebSocket(`${this.url}?token=${token}`);

    this.ws.onopen = () => {
      console.log('WebSocket connected successfully');
      this.onOpen?.();
    };

    this.ws.onmessage = (event) => {
      try {
        const message: WSMessage = JSON.parse(event.data);
        console.log('WebSocket message received:', message);
        this.handleMessage(message);
      } catch (error) {
        console.error('Error parsing WebSocket message:', error);
      }
    };

    this.ws.onclose = () => {
      console.log('WebSocket disconnected');
      this.onClose?.();
      if (this.shouldReconnect) {
        console.log('Attempting WebSocket reconnection in', this.reconnectInterval, 'ms');
        setTimeout(() => this.connect(token), this.reconnectInterval);
      }
    };

    this.ws.onerror = (error) => {
      console.error('WebSocket error:', error);
      this.onError?.(error);
    };
  }

  disconnect() {
    this.shouldReconnect = false;
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }

  send(message: WSMessage) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(message));
    } else {
      console.warn('WebSocket is not connected');
    }
  }

  joinRoom(room: string) {
    const payload: WSJoinPayload = { room };
    const message: WSMessage = {
      type: 'JOIN',
      payload,
      timestamp: Date.now(),
    };
    this.send(message);
  }

  sendMessage(content: string, room: string) {
    const payload: WSMessagePayload = { content, room };
    const message: WSMessage = {
      type: 'MESSAGE',
      payload,
      room,
      timestamp: Date.now(),
    };
    this.send(message);
  }

  sendTyping(room: string, isTyping: boolean) {
    const payload: WSTypingPayload = { room, isTyping };
    const message: WSMessage = {
      type: 'TYPING',
      payload,
      room,
      timestamp: Date.now(),
    };
    this.send(message);
  }

  sendPing() {
    const message: WSMessage = {
      type: 'PING',
      timestamp: Date.now(),
    };
    this.send(message);
  }

  on(event: WSMessageType, handler: (message: WSMessage) => void) {
    this.messageHandlers.set(event, handler);
  }

  off(event: WSMessageType) {
    this.messageHandlers.delete(event);
  }

  private handleMessage(message: WSMessage) {
    const handler = this.messageHandlers.get(message.type);
    if (handler) {
      handler(message);
    }
  }

  setOnOpen(handler: () => void) {
    this.onOpen = handler;
  }

  setOnClose(handler: () => void) {
    this.onClose = handler;
  }

  setOnError(handler: (error: Event) => void) {
    this.onError = handler;
  }

  isConnected(): boolean {
    return this.ws !== null && this.ws.readyState === WebSocket.OPEN;
  }
}

export const wsService = new WebSocketService(
  import.meta.env.VITE_WS_URL || 'ws://localhost:8080/ws'
);
