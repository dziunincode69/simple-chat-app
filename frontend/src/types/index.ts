export interface User {
  id: string;
  username: string;
  email: string;
  createdAt: string;
}

export interface Message {
  id: string;
  senderId: string;
  senderName: string;
  content: string;
  room: string;
  createdAt: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  email: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface MessagesQuery {
  room: string;
  limit?: number;
  before?: string;
}

export interface WSMessage {
  type: WSMessageType;
  payload?: any;
  room?: string;
  timestamp: number;
}

export type WSMessageType =
  | 'JOIN'
  | 'MESSAGE'
  | 'TYPING'
  | 'PING'
  | 'PONG'
  | 'USER_JOINED'
  | 'USER_LEFT'
  | 'ERROR';

export interface WSJoinPayload {
  room: string;
}

export interface WSMessagePayload {
  content: string;
  room: string;
}

export interface WSTypingPayload {
  room: string;
  isTyping: boolean;
}

export interface WSUserJoinedPayload {
  user: User;
  online: number;
}

export interface WSUserLeftPayload {
  userId: string;
  online: number;
}

export interface WSTypingIndicator {
  userId: string;
  username: string;
  isTyping: boolean;
  room: string;
}

export interface WSErrorPayload {
  code: string;
  message: string;
}

export interface ApiError {
  error: {
    code: string;
    message: string;
  };
}
