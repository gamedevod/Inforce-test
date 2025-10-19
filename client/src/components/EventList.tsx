import React, { useEffect, useState } from 'react';
import { useEvents } from '../hooks/useEvents';
import { useToast } from '../hooks/useToast';
import { EventFilter } from './EventFilter';
import { EventForm } from './EventForm';
import { EventTable } from './EventTable';
import { Pagination } from './Pagination';
import { LoadingSpinner } from './LoadingSpinner';
import { EventFilter as EventFilterType, ActivityEvent } from '../services/api';
import './EventList.css';

export const EventList: React.FC = () => {
  const {
    events,
    loading,
    error,
    totalCount,
    currentPage,
    totalPages,
    fetchEvents,
    setPage,
    retry,
  } = useEvents();

  const { showError, showSuccess } = useToast();
  const [showForm, setShowForm] = useState(false);

  // Show toast notifications for errors
  useEffect(() => {
    if (error) {
      showError(
        'Failed to load events',
        error.message,
        7000 // Show error longer
      );
    }
  }, [error, showError]);

  const handleFilterChange = async (filter: EventFilterType) => {
    setPage(1); // Reset to first page when filtering
    try {
      await fetchEvents(filter);
      if (Object.keys(filter).length > 0) {
        showSuccess('Filter applied', 'Events filtered successfully');
      }
    } catch (err) {
      // Error will be handled by useEvents hook and shown via toast
    }
  };

  const handlePageChange = (page: number) => {
    setPage(page);
  };

  const handleRetry = async () => {
    try {
      await retry();
      showSuccess('Retry successful', 'Events loaded successfully');
    } catch (err) {
      // Error will be handled by useEvents hook and shown via toast
    }
  };

  const handleEventCreated = async (newEvent: ActivityEvent) => {
    // Refresh the events list to show the new event
    await retry();
    setShowForm(false);
  };

  return (
    <div className="event-list">
      <div className="page-header">
        <div className="header-content">
          <div>
            <h2>Activity Events</h2>
            <p>View and filter user activity events</p>
          </div>
          <button 
            className="create-event-btn"
            onClick={() => setShowForm(!showForm)}
          >
            {showForm ? 'Cancel' : 'Create Event'}
          </button>
        </div>
        {totalCount > 0 && !loading && (
          <div className="event-count">
            Showing {events.length} events
          </div>
        )}
      </div>

      {showForm && (
        <EventForm onEventCreated={handleEventCreated} />
      )}

      <EventFilter onFilterChange={handleFilterChange} loading={loading} />

      {error && !loading && (
        <div className="error-message">
          <div className="error-content">
            <div className="error-title">Unable to load events</div>
            <div className="error-details">
              {error.message}
              {error.code && <span className="error-code">({error.code})</span>}
            </div>
          </div>
          <button onClick={handleRetry} className="retry-btn">
            Retry
          </button>
        </div>
      )}

      {loading && events.length === 0 ? (
        <LoadingSpinner message="Loading events..." />
      ) : (
        <EventTable events={events} loading={loading} />
      )}

      <Pagination
        currentPage={currentPage}
        totalPages={totalPages}
        onPageChange={handlePageChange}
        disabled={loading}
      />
    </div>
  );
};