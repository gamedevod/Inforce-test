import { useState, useEffect, useCallback } from 'react';
import { apiClient, ActivityEvent, EventFilter, ApiError } from '../services/api';

export interface UseEventsResult {
  events: ActivityEvent[];
  loading: boolean;
  error: ApiError | null;
  totalCount: number;
  currentPage: number;
  totalPages: number;
  fetchEvents: (filter?: EventFilter) => Promise<void>;
  setPage: (page: number) => void;
  retry: () => Promise<void>;
}

const EVENTS_PER_PAGE = 20;

export const useEvents = (): UseEventsResult => {
  const [events, setEvents] = useState<ActivityEvent[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [totalCount, setTotalCount] = useState(0);
  const [currentPage, setCurrentPage] = useState(1);
  const [currentFilter, setCurrentFilter] = useState<EventFilter>({});

  const fetchEvents = useCallback(async (filter: EventFilter = {}) => {
    setLoading(true);
    setError(null);
    
    try {
      const offset = (currentPage - 1) * EVENTS_PER_PAGE;
      const filterWithPagination = {
        ...filter,
        limit: EVENTS_PER_PAGE,
        offset,
      };
      
      const fetchedEvents = await apiClient.getEvents(filterWithPagination);
      setEvents(fetchedEvents);
      setTotalCount(fetchedEvents.length); // Note: This is simplified - in real app we'd get total count from API
      setCurrentFilter(filter);
    } catch (err) {
      const apiError = err as ApiError;
      setError(apiError);
      setEvents([]);
      setTotalCount(0);
    } finally {
      setLoading(false);
    }
  }, [currentPage]);

  const setPage = useCallback((page: number) => {
    setCurrentPage(page);
  }, []);

  const retry = useCallback(async () => {
    await fetchEvents(currentFilter);
  }, [fetchEvents, currentFilter]);

  const totalPages = Math.ceil(totalCount / EVENTS_PER_PAGE);

  useEffect(() => {
    fetchEvents(currentFilter);
  }, [fetchEvents, currentFilter]);

  return {
    events,
    loading,
    error,
    totalCount,
    currentPage,
    totalPages,
    fetchEvents,
    setPage,
    retry,
  };
};