import React from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { EventFilter } from './EventFilter';

describe('EventFilter', () => {
  const mockOnFilterChange = jest.fn();

  beforeEach(() => {
    mockOnFilterChange.mockClear();
  });

  test('renders filter form elements', () => {
    render(<EventFilter onFilterChange={mockOnFilterChange} loading={false} />);
    
    expect(screen.getByLabelText(/User ID/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/From Date/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/To Date/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Apply Filter/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Clear/i })).toBeInTheDocument();
  });

  test('calls onFilterChange with user ID when form is submitted', async () => {
    const user = userEvent.setup();
    render(<EventFilter onFilterChange={mockOnFilterChange} loading={false} />);
    
    const userIdInput = screen.getByLabelText(/User ID/i);
    const submitButton = screen.getByRole('button', { name: /Apply Filter/i });
    
    await user.type(userIdInput, '123');
    await user.click(submitButton);
    
    expect(mockOnFilterChange).toHaveBeenCalledWith({ user_id: 123 });
  });

  test('calls onFilterChange with date range when form is submitted', async () => {
    const user = userEvent.setup();
    render(<EventFilter onFilterChange={mockOnFilterChange} loading={false} />);
    
    const fromDateInput = screen.getByLabelText(/From Date/i);
    const toDateInput = screen.getByLabelText(/To Date/i);
    const submitButton = screen.getByRole('button', { name: /Apply Filter/i });
    
    await user.type(fromDateInput, '2023-01-01T00:00');
    await user.type(toDateInput, '2023-12-31T23:59');
    await user.click(submitButton);
    
    expect(mockOnFilterChange).toHaveBeenCalledWith({
      from: new Date('2023-01-01T00:00').toISOString(),
      to: new Date('2023-12-31T23:59').toISOString(),
    });
  });

  test('clears form and calls onFilterChange with empty filter', async () => {
    const user = userEvent.setup();
    render(<EventFilter onFilterChange={mockOnFilterChange} loading={false} />);
    
    const userIdInput = screen.getByLabelText(/User ID/i) as HTMLInputElement;
    const clearButton = screen.getByRole('button', { name: /Clear/i });
    
    await user.type(userIdInput, '123');
    await user.click(clearButton);
    
    expect(userIdInput.value).toBe('');
    expect(mockOnFilterChange).toHaveBeenCalledWith({});
  });

  test('disables form elements when loading', () => {
    render(<EventFilter onFilterChange={mockOnFilterChange} loading={true} />);
    
    expect(screen.getByLabelText(/User ID/i)).toBeDisabled();
    expect(screen.getByLabelText(/From Date/i)).toBeDisabled();
    expect(screen.getByLabelText(/To Date/i)).toBeDisabled();
    expect(screen.getByRole('button', { name: /Apply Filter/i })).toBeDisabled();
    expect(screen.getByRole('button', { name: /Clear/i })).toBeDisabled();
  });

  test('handles invalid user ID gracefully', async () => {
    const user = userEvent.setup();
    render(<EventFilter onFilterChange={mockOnFilterChange} loading={false} />);
    
    const userIdInput = screen.getByLabelText(/User ID/i);
    const submitButton = screen.getByRole('button', { name: /Apply Filter/i });
    
    await user.type(userIdInput, 'invalid');
    await user.click(submitButton);
    
    expect(mockOnFilterChange).toHaveBeenCalledWith({});
  });
});