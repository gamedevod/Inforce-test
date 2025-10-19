import axios, { AxiosError } from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8081';

export interface ActivityEvent {
  id: number;
  user_id: number;
  action: string;
  metadata: Record<string, any>;
  timestamp: string;
  created_at: string;
}

export interface EventFilter {
  user_id?: number;
  from?: string;
  to?: string;
  limit?: number;
  offset?: number;
}

export interface UserStatistics {
  id: number;
  user_id: number;
  period: string;
  event_count: number;
  start_time: string;
  end_time: string;
  created_at: string;
}

export interface ApiError {
  message: string;
  code?: string;
  status?: number;
  details?: Record<string, string>;
}

export interface EventsResponse {
  events: ActivityEvent[];
  count: number;
}

class ApiClient {
  private client = axios.create({
    baseURL: `${API_BASE_URL}/api/v1`,
    timeout: 10000,
    headers: {
      'Content-Type': 'application/json',
    },
  });

  constructor() {
    // Request interceptor for logging
    this.client.interceptors.request.use(
      (config) => {
        console.log(`API Request: ${config.method?.toUpperCase()} ${config.url}`);
        return config;
      },
      (error) => {
        console.error('API Request Error:', error);
        return Promise.reject(error);
      }
    );

    // Response interceptor for error handling
    this.client.interceptors.response.use(
      (response) => {
        console.log(`API Response: ${response.status} ${response.config.url}`);
        return response;
      },
      (error: AxiosError) => {
        const apiError = this.handleError(error);
        console.error('API Error:', apiError);
        return Promise.reject(apiError);
      }
    );
  }

  private handleError(error: AxiosError): ApiError {
    if (error.response) {
      // Server responded with error status
      const status = error.response.status;
      const data = error.response.data as any;
      
      return {
        message: data?.error || data?.message || `Server error (${status})`,
        code: data?.code,
        status,
        details: data?.details,
      };
    } else if (error.request) {
      // Request was made but no response received
      return {
        message: 'Unable to connect to server. Please check your connection.',
        code: 'NETWORK_ERROR',
      };
    } else {
      // Something else happened
      return {
        message: error.message || 'An unexpected error occurred',
        code: 'UNKNOWN_ERROR',
      };
    }
  }

  async getEvents(filter: EventFilter = {}): Promise<ActivityEvent[]> {
    try {
      const response = await this.client.get<EventsResponse>('/events', { params: filter });
      // API returns {events: [...], count: number}, we need just the events array
      return response.data?.events || [];
    } catch (error) {
      throw error;
    }
  }

  async createEvent(event: Omit<ActivityEvent, 'id' | 'created_at'>): Promise<ActivityEvent> {
    try {
      const response = await this.client.post('/events', event);
      return response.data;
    } catch (error) {
      throw error;
    }
  }

  async getStatistics(userId?: number, period?: string): Promise<UserStatistics[]> {
    try {
      const params: any = {};
      if (userId) params.user_id = userId;
      if (period) params.period = period;
      
      const response = await this.client.get('/stats', { params });
      return response.data || [];
    } catch (error) {
      throw error;
    }
  }

  async healthCheck(): Promise<{ status: string }> {
    try {
      const response = await this.client.get('/health');
      return response.data;
    } catch (error) {
      throw error;
    }
  }
}

export const apiClient = new ApiClient();