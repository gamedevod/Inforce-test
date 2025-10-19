import React, { useState } from 'react';
import { EventFilter as EventFilterType } from '../services/api';
import './EventFilter.css';

interface EventFilterProps {
  onFilterChange: (filter: EventFilterType) => void;
  loading: boolean;
}

export const EventFilter: React.FC<EventFilterProps> = ({ onFilterChange, loading }) => {
  const [userId, setUserId] = useState('');
  const [fromDate, setFromDate] = useState('');
  const [toDate, setToDate] = useState('');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    
    const filter: EventFilterType = {};
    
    if (userId.trim()) {
      const userIdNum = parseInt(userId.trim(), 10);
      if (!isNaN(userIdNum)) {
        filter.user_id = userIdNum;
      }
    }
    
    if (fromDate) {
      filter.from = new Date(fromDate).toISOString();
    }
    
    if (toDate) {
      filter.to = new Date(toDate).toISOString();
    }
    
    onFilterChange(filter);
  };

  const handleClear = () => {
    setUserId('');
    setFromDate('');
    setToDate('');
    onFilterChange({});
  };

  return (
    <div className="event-filter">
      <h3>Filter Events</h3>
      <form onSubmit={handleSubmit} className="filter-form">
        <div className="filter-row">
          <div className="filter-field">
            <label htmlFor="userId">User ID:</label>
            <input
              id="userId"
              type="number"
              value={userId}
              onChange={(e) => setUserId(e.target.value)}
              placeholder="Enter user ID"
              disabled={loading}
            />
          </div>
          
          <div className="filter-field">
            <label htmlFor="fromDate">From Date:</label>
            <input
              id="fromDate"
              type="datetime-local"
              value={fromDate}
              onChange={(e) => setFromDate(e.target.value)}
              disabled={loading}
            />
          </div>
          
          <div className="filter-field">
            <label htmlFor="toDate">To Date:</label>
            <input
              id="toDate"
              type="datetime-local"
              value={toDate}
              onChange={(e) => setToDate(e.target.value)}
              disabled={loading}
            />
          </div>
        </div>
        
        <div className="filter-actions">
          <button type="submit" disabled={loading} className="btn btn-primary">
            Apply Filter
          </button>
          <button type="button" onClick={handleClear} disabled={loading} className="btn btn-secondary">
            Clear
          </button>
        </div>
      </form>
    </div>
  );
};