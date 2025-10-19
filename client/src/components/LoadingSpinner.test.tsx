import React from 'react';
import { render, screen } from '@testing-library/react';
import { LoadingSpinner } from './LoadingSpinner';

describe('LoadingSpinner', () => {
  test('renders with default props', () => {
    render(<LoadingSpinner />);
    
    expect(screen.getByText('Loading...')).toBeInTheDocument();
    expect(screen.getByRole('status', { hidden: true })).toBeInTheDocument(); // spinner div
  });

  test('renders with custom message', () => {
    render(<LoadingSpinner message="Custom loading message" />);
    
    expect(screen.getByText('Custom loading message')).toBeInTheDocument();
  });

  test('renders without message when message is empty', () => {
    render(<LoadingSpinner message="" />);
    
    expect(screen.queryByText('Loading...')).not.toBeInTheDocument();
  });

  test('applies small size class', () => {
    const { container } = render(<LoadingSpinner size="small" />);
    
    expect(container.firstChild).toHaveClass('small');
  });

  test('applies medium size class by default', () => {
    const { container } = render(<LoadingSpinner />);
    
    expect(container.firstChild).toHaveClass('medium');
  });

  test('applies large size class', () => {
    const { container } = render(<LoadingSpinner size="large" />);
    
    expect(container.firstChild).toHaveClass('large');
  });

  test('applies overlay class when overlay is true', () => {
    const { container } = render(<LoadingSpinner overlay={true} />);
    
    expect(container.firstChild).toHaveClass('overlay');
  });

  test('does not apply overlay class by default', () => {
    const { container } = render(<LoadingSpinner />);
    
    expect(container.firstChild).not.toHaveClass('overlay');
  });

  test('renders spinner element', () => {
    const { container } = render(<LoadingSpinner />);
    
    const spinner = container.querySelector('.spinner');
    expect(spinner).toBeInTheDocument();
  });
});