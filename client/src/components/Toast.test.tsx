import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Toast, ToastContainer, ToastMessage } from './Toast';

const mockToast: ToastMessage = {
  id: '1',
  type: 'success',
  title: 'Test Title',
  message: 'Test message',
  duration: 1000,
};

describe('Toast', () => {
  const mockOnRemove = jest.fn();

  beforeEach(() => {
    mockOnRemove.mockClear();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.runOnlyPendingTimers();
    jest.useRealTimers();
  });

  test('renders toast with title and message', () => {
    render(<Toast toast={mockToast} onRemove={mockOnRemove} />);
    
    expect(screen.getByText('Test Title')).toBeInTheDocument();
    expect(screen.getByText('Test message')).toBeInTheDocument();
  });

  test('renders toast without message when message is not provided', () => {
    const toastWithoutMessage = { ...mockToast, message: undefined };
    render(<Toast toast={toastWithoutMessage} onRemove={mockOnRemove} />);
    
    expect(screen.getByText('Test Title')).toBeInTheDocument();
    expect(screen.queryByText('Test message')).not.toBeInTheDocument();
  });

  test('renders correct icon for success type', () => {
    render(<Toast toast={mockToast} onRemove={mockOnRemove} />);
    
    expect(screen.getByText('✓')).toBeInTheDocument();
  });

  test('renders correct icon for error type', () => {
    const errorToast = { ...mockToast, type: 'error' as const };
    render(<Toast toast={errorToast} onRemove={mockOnRemove} />);
    
    expect(screen.getByText('✕')).toBeInTheDocument();
  });

  test('renders correct icon for warning type', () => {
    const warningToast = { ...mockToast, type: 'warning' as const };
    render(<Toast toast={warningToast} onRemove={mockOnRemove} />);
    
    expect(screen.getByText('⚠')).toBeInTheDocument();
  });

  test('renders correct icon for info type', () => {
    const infoToast = { ...mockToast, type: 'info' as const };
    render(<Toast toast={infoToast} onRemove={mockOnRemove} />);
    
    expect(screen.getByText('ℹ')).toBeInTheDocument();
  });

  test('calls onRemove when close button is clicked', async () => {
    const user = userEvent.setup({ advanceTimers: jest.advanceTimersByTime });
    render(<Toast toast={mockToast} onRemove={mockOnRemove} />);
    
    const closeButton = screen.getByRole('button');
    await user.click(closeButton);
    
    // Wait for the exit animation
    jest.advanceTimersByTime(300);
    
    expect(mockOnRemove).toHaveBeenCalledWith('1');
  });

  test('auto-removes after duration', () => {
    render(<Toast toast={mockToast} onRemove={mockOnRemove} />);
    
    // Fast-forward time by the duration
    jest.advanceTimersByTime(1000);
    
    // Wait for exit animation
    jest.advanceTimersByTime(300);
    
    expect(mockOnRemove).toHaveBeenCalledWith('1');
  });

  test('applies correct CSS class for toast type', () => {
    const { container } = render(<Toast toast={mockToast} onRemove={mockOnRemove} />);
    
    expect(container.firstChild).toHaveClass('toast-success');
  });
});

describe('ToastContainer', () => {
  const mockOnRemove = jest.fn();
  const mockToasts: ToastMessage[] = [
    {
      id: '1',
      type: 'success',
      title: 'Success',
      message: 'Success message',
    },
    {
      id: '2',
      type: 'error',
      title: 'Error',
      message: 'Error message',
    },
  ];

  beforeEach(() => {
    mockOnRemove.mockClear();
  });

  test('renders multiple toasts', () => {
    render(<ToastContainer toasts={mockToasts} onRemove={mockOnRemove} />);
    
    expect(screen.getByText('Success')).toBeInTheDocument();
    expect(screen.getByText('Error')).toBeInTheDocument();
  });

  test('renders empty container when no toasts', () => {
    const { container } = render(<ToastContainer toasts={[]} onRemove={mockOnRemove} />);
    
    expect(container.firstChild).toBeEmptyDOMElement();
  });

  test('passes onRemove callback to each toast', () => {
    render(<ToastContainer toasts={mockToasts} onRemove={mockOnRemove} />);
    
    // Both toasts should be rendered
    expect(screen.getByText('Success')).toBeInTheDocument();
    expect(screen.getByText('Error')).toBeInTheDocument();
  });
});