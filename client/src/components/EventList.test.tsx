import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { EventList } from './EventList';
import { apiClient } from '../services/api';

// Mock the API client
jest.mock('../services/api', () => ({
  apiClient: {
    getEvents: jest.fn(),
  },
}));

// Mock the useToast hook
jest.mock('../hooks/useToast', () => ({
  useToast: () => ({
    showError: jest.fn(),
    showSuccess: jest.fn(),
  }),
}));

const mockApiClient = apiClient as jest.Mocked<typeof apiClient>;

const mockEvents = [
  {
    id: 1,
    user_id: 123,
    action: 'login',
    metadata: { ip: '192.168.1.1' },
    timestamp: '2023-01-01T10:00:00Z',
    created_at: '2023-01-01T10:00:00Z',
  },
  {
    id: 2,
    user_id: 456,
    action: 'logout',
    metadata: {},
    timestamp: '2023-01-01T11:00:00Z',
    created_at: '2023-01-01T11:00:00Z',
  },
];

describe('EventList', () => {
  beforeEach(() => {
    mockApiClient.getEvents.mockClear();
  });

  test('renders page header', async () => {
    mockApiClient.getEvents.mockResolvedValue(mockEvents);
    
    render(<EventList />);
    
    expect(screen.getByText('Activity Events')).toBeInTheDocument();
    expect(screen.getByText('View and filter user activity events')).toBeInTheDocument();
  });

  test('renders filter component', async () => {
    mockApiClient.getEvents.mockResolvedValue(mockEvents);
    
    render(<EventList />);
    
    expect(screen.getByText('Filter Events')).toBeInTheDocument();
    expect(screen.getByLabelText(/User ID/i)).toBeInTheDocument();
  });

  test('shows loading spinner initially', () => {
    mockApiClient.getEvents.mockImplementation(() => new Promise(() => {})); // Never resolves
    
    render(<EventList />);
    
    expect(screen.getByText('Loading events...')).toBeInTheDocument();
  });

  test('renders events table when data is loaded', async () => {
    mockApiClient.getEvents.mockResolvedValue(mockEvents);
    
    render(<EventList />);
    
    await waitFor(() => {
      expect(screen.getByText('login')).toBeInTheDocument();
      expect(screen.getByText('logout')).toBeInTheDocument();
    });
  });

  test('shows event count when events are loaded', async () => {
    mockApiClient.getEvents.mockResolvedValue(mockEvents);
    
    render(<EventList />);
    
    await waitFor(() => {
      expect(screen.getByText('Showing 2 events')).toBeInTheDocument();
    });
  });

  test('renders pagination when there are multiple pages', async () => {
    // Mock a scenario with many events to trigger pagination
    const manyEvents = Array.from({ length: 25 }, (_, i) => ({
      id: i + 1,
      user_id: 123,
      action: 'test',
      metadata: {},
      timestamp: '2023-01-01T10:00:00Z',
      created_at: '2023-01-01T10:00:00Z',
    }));
    
    mockApiClient.getEvents.mockResolvedValue(manyEvents);
    
    render(<EventList />);
    
    await waitFor(() => {
      // Pagination should appear for more than 20 events
      expect(screen.getByText('Next')).toBeInTheDocument();
    });
  });

  test('shows error message when API call fails', async () => {
    const errorMessage = 'Failed to fetch events';
    mockApiClient.getEvents.mockRejectedValue({
      message: errorMessage,
      code: 'NETWORK_ERROR',
    });
    
    render(<EventList />);
    
    await waitFor(() => {
      expect(screen.getByText('Unable to load events')).toBeInTheDocument();
      expect(screen.getByText(errorMessage)).toBeInTheDocument();
    });
  });

  test('shows retry button when there is an error', async () => {
    mockApiClient.getEvents.mockRejectedValue({
      message: 'Network error',
      code: 'NETWORK_ERROR',
    });
    
    render(<EventList />);
    
    await waitFor(() => {
      expect(screen.getByRole('button', { name: /Retry/i })).toBeInTheDocument();
    });
  });

  test('retries API call when retry button is clicked', async () => {
    const user = userEvent.setup();
    
    // First call fails
    mockApiClient.getEvents.mockRejectedValueOnce({
      message: 'Network error',
      code: 'NETWORK_ERROR',
    });
    
    // Second call succeeds
    mockApiClient.getEvents.mockResolvedValue(mockEvents);
    
    render(<EventList />);
    
    // Wait for error to appear
    await waitFor(() => {
      expect(screen.getByText('Unable to load events')).toBeInTheDocument();
    });
    
    // Click retry
    const retryButton = screen.getByRole('button', { name: /Retry/i });
    await user.click(retryButton);
    
    // Should show events after retry
    await waitFor(() => {
      expect(screen.getByText('login')).toBeInTheDocument();
    });
    
    expect(mockApiClient.getEvents).toHaveBeenCalledTimes(2);
  });

  test('applies filter when filter form is submitted', async () => {
    const user = userEvent.setup();
    mockApiClient.getEvents.mockResolvedValue(mockEvents);
    
    render(<EventList />);
    
    // Wait for initial load
    await waitFor(() => {
      expect(screen.getByText('login')).toBeInTheDocument();
    });
    
    // Fill in filter
    const userIdInput = screen.getByLabelText(/User ID/i);
    await user.type(userIdInput, '123');
    
    const applyButton = screen.getByRole('button', { name: /Apply Filter/i });
    await user.click(applyButton);
    
    // Should call API with filter
    expect(mockApiClient.getEvents).toHaveBeenCalledWith(
      expect.objectContaining({
        user_id: 123,
      })
    );
  });
});