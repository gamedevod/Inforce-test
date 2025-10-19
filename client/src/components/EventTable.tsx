import React from 'react';
import { ActivityEvent } from '../services/api';
import './EventTable.css';

interface EventTableProps {
  events: ActivityEvent[];
  loading: boolean;
}

export const EventTable: React.FC<EventTableProps> = ({ events, loading }) => {
  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleString();
  };

  const formatMetadata = (metadata: Record<string, any>) => {
    if (!metadata || Object.keys(metadata).length === 0) {
      return '-';
    }
    return JSON.stringify(metadata, null, 2);
  };

  if (loading) {
    return (
      <div className="event-table-container">
        <div className="loading-spinner">
          <div className="spinner"></div>
          <p>Loading events...</p>
        </div>
      </div>
    );
  }

  if (events.length === 0) {
    return (
      <div className="event-table-container">
        <div className="no-events">
          <p>No events found matching the current filters.</p>
        </div>
      </div>
    );
  }

  return (
    <div className="event-table-container">
      <div className="table-wrapper">
        <table className="event-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>User ID</th>
              <th>Action</th>
              <th>Timestamp</th>
              <th>Metadata</th>
              <th>Created At</th>
            </tr>
          </thead>
          <tbody>
            {events.map((event) => (
              <tr key={event.id}>
                <td>{event.id}</td>
                <td>{event.user_id}</td>
                <td className="action-cell">{event.action}</td>
                <td>{formatDate(event.timestamp)}</td>
                <td className="metadata-cell">
                  <details>
                    <summary>View</summary>
                    <pre>{formatMetadata(event.metadata)}</pre>
                  </details>
                </td>
                <td>{formatDate(event.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};