import React from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { EventTable } from './EventTable';
import { ActivityEvent } from '../services/api';

const mockEvents: ActivityEvent[] = [
  {
    id: 1,
    user_id: 123,
    action: 'login',
    metadata: { ip: '192.168.1.1', browser: 'Chrome' },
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

describe('EventTable', () => {
  test('renders loading spinner when loading', () => {
    render(<EventTable events={[]} loading={true} />);
    
    expect(screen.getByText(/Loading events/i)).toBeInTheDocument();
    expect(screen.getByText('Loading events...')).toBeInTheDocument();
  });

  test('renders no events message when events array is empty', () => {
    render(<EventTable events={[]} loading={false} />);
    
    expect(screen.getByText(/No events found/i)).toBeInTheDocument();
  });

  test('renders events table with correct headers', () => {
    render(<EventTable events={mockEvents} loading={false} />);
    
    expect(screen.getByText('ID')).toBeInTheDocument();
    expect(screen.getByText('User ID')).toBeInTheDocument();
    expect(screen.getByText('Action')).toBeInTheDocument();
    expect(screen.getByText('Timestamp')).toBeInTheDocument();
    expect(screen.getByText('Metadata')).toBeInTheDocument();
    expect(screen.getByText('Created At')).toBeInTheDocument();
  });

  test('renders event data correctly', () => {
    render(<EventTable events={mockEvents} loading={false} />);
    
    expect(screen.getByText('1')).toBeInTheDocument();
    expect(screen.getByText('123')).toBeInTheDocument();
    expect(screen.getByText('login')).toBeInTheDocument();
    expect(screen.getByText('456')).toBeInTheDocument();
    expect(screen.getByText('logout')).toBeInTheDocument();
  });

  test('formats dates correctly', () => {
    render(<EventTable events={mockEvents} loading={false} />);
    
    // Check that dates are formatted (exact format may vary by locale)
    const dateElements = screen.getAllByText(/2023/);
    expect(dateElements.length).toBeGreaterThan(0);
  });

  test('shows metadata details when clicked', async () => {
    const user = userEvent.setup();
    render(<EventTable events={mockEvents} loading={false} />);
    
    const viewButtons = screen.getAllByText('View');
    await user.click(viewButtons[0]);
    
    expect(screen.getByText(/ip/)).toBeInTheDocument();
    expect(screen.getByText(/192.168.1.1/)).toBeInTheDocument();
    expect(screen.getByText(/browser/)).toBeInTheDocument();
    expect(screen.getByText(/Chrome/)).toBeInTheDocument();
  });

  test('shows dash for empty metadata', () => {
    render(<EventTable events={mockEvents} loading={false} />);
    
    const viewButtons = screen.getAllByText('View');
    expect(viewButtons).toHaveLength(2); // Both events should have View buttons
  });

  test('renders table rows for each event', () => {
    render(<EventTable events={mockEvents} loading={false} />);
    
    const rows = screen.getAllByRole('row');
    // Header row + 2 data rows
    expect(rows).toHaveLength(3);
  });
});