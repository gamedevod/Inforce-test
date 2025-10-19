import React from 'react';
import { render, screen } from '@testing-library/react';
import App from './App';

// Mock the API client to avoid network calls in tests
jest.mock('./services/api', () => ({
  apiClient: {
    getEvents: jest.fn().mockResolvedValue([]),
    getStatistics: jest.fn().mockResolvedValue([]),
    healthCheck: jest.fn().mockResolvedValue({ status: 'ok' }),
  },
}));

test('renders User Activity Tracker title', () => {
  render(<App />);
  const titleElement = screen.getByText(/User Activity Tracker/i);
  expect(titleElement).toBeInTheDocument();
});

test('renders navigation links', () => {
  render(<App />);
  const eventsLink = screen.getByText(/Events/i);
  const statisticsLink = screen.getByText(/Statistics/i);
  
  expect(eventsLink).toBeInTheDocument();
  expect(statisticsLink).toBeInTheDocument();
});

test('renders events page by default', () => {
  render(<App />);
  const eventsHeader = screen.getByText(/Activity Events/i);
  expect(eventsHeader).toBeInTheDocument();
});
