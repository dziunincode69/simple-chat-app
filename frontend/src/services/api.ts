import axios, { AxiosInstance, AxiosError } from 'axios';
import { User, LoginRequest, RegisterRequest, LoginResponse, Message, MessagesQuery, ApiError } from '@/types';

class ApiService {
  private api: AxiosInstance;

  constructor() {
    this.api = axios.create({
      baseURL: import.meta.env.VITE_API_BASE || 'http://localhost:8080/api',
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Request interceptor to add auth token
    this.api.interceptors.request.use(
      (config) => {
        const token = localStorage.getItem('token');
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      (error) => Promise.reject(error)
    );

    // Response interceptor to handle errors
    this.api.interceptors.response.use(
      (response) => response,
      (error: AxiosError<ApiError>) => {
        console.error('API Error:', {
          status: error.response?.status,
          data: error.response?.data,
          message: error.message,
          url: error.config?.url,
          method: error.config?.method,
        });

        if (error.response?.status === 401) {
          console.log('401 Unauthorized detected');
          localStorage.removeItem('token');
          localStorage.removeItem('user');
          // Use SPA navigation instead of hard redirect
          // Let the auth store handle the redirect
        }
        return Promise.reject(error);
      }
    );
  }

  // Auth endpoints
  async login(data: LoginRequest): Promise<LoginResponse> {
    const response = await this.api.post('/auth/login', data);
    return response.data.data;
  }

  async register(data: RegisterRequest): Promise<User> {
    const response = await this.api.post('/auth/register', data);
    return response.data.data;
  }

  async getMe(): Promise<User> {
    const response = await this.api.get('/me');
    return response.data.data;
  }

  // Chat endpoints
  async getMessages(query: MessagesQuery): Promise<{ messages: Message[]; hasMore: boolean }> {
    const response = await this.api.get('/messages', { params: query });
    return response.data.data;
  }
}

export const apiService = new ApiService();
