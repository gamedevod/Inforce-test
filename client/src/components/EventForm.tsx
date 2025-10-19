import React, { useState } from 'react';
import { apiClient, ActivityEvent } from '../services/api';
import { useToast } from '../hooks/useToast';
import './EventForm.css';

interface EventFormProps {
  onEventCreated?: (event: ActivityEvent) => void;
}

export const EventForm: React.FC<EventFormProps> = ({ onEventCreated }) => {
  const [formData, setFormData] = useState({
    user_id: '',
    action: '',
    metadata: '{}',
  });
  const [loading, setLoading] = useState(false);
  const { showSuccess, showError } = useToast();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);

    try {
      // Validate and parse metadata
      let metadata = {};
      if (formData.metadata.trim()) {
        try {
          metadata = JSON.parse(formData.metadata);
        } catch (err) {
          throw new Error('Invalid JSON in metadata field');
        }
      }

      const eventData = {
        user_id: parseInt(formData.user_id),
        action: formData.action,
        metadata,
        timestamp: new Date().toISOString(),
      };

      const createdEvent = await apiClient.createEvent(eventData);
      
      showSuccess('Event Created', `Event "${eventData.action}" created successfully`);
      
      // Reset form
      setFormData({
        user_id: '',
        action: '',
        metadata: '{}',
      });

      // Notify parent component
      if (onEventCreated) {
        onEventCreated(createdEvent);
      }
    } catch (error: any) {
      showError('Failed to Create Event', error.message);
    } finally {
      setLoading(false);
    }
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
  };

  const commonActions = [
    'login',
    'logout',
    'page_view',
    'button_click',
    'form_submit',
    'file_upload',
    'search',
    'purchase',
    'signup',
    'profile_update',
  ];

  return (
    <div className="event-form">
      <h3>Create New Event</h3>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label htmlFor="user_id">User ID *</label>
          <input
            type="number"
            id="user_id"
            name="user_id"
            value={formData.user_id}
            onChange={handleChange}
            required
            min="1"
            placeholder="Enter user ID"
          />
        </div>

        <div className="form-group">
          <label htmlFor="action">Action *</label>
          <select
            id="action"
            name="action"
            value={formData.action}
            onChange={handleChange}
            required
          >
            <option value="">Select an action</option>
            {commonActions.map(action => (
              <option key={action} value={action}>
                {action.replace('_', ' ').toUpperCase()}
              </option>
            ))}
            <option value="custom">Custom Action</option>
          </select>
        </div>

        {formData.action === 'custom' && (
          <div className="form-group">
            <label htmlFor="custom_action">Custom Action *</label>
            <input
              type="text"
              id="custom_action"
              name="action"
              value={formData.action === 'custom' ? '' : formData.action}
              onChange={handleChange}
              required
              placeholder="Enter custom action name"
            />
          </div>
        )}

        <div className="form-group">
          <label htmlFor="metadata">Metadata (JSON)</label>
          <textarea
            id="metadata"
            name="metadata"
            value={formData.metadata}
            onChange={handleChange}
            rows={4}
            placeholder='{"key": "value", "page": "/dashboard"}'
          />
          <small className="form-help">
            Optional JSON object with additional event data
          </small>
        </div>

        <div className="form-actions">
          <button
            type="submit"
            disabled={loading || !formData.user_id || !formData.action}
            className="submit-btn"
          >
            {loading ? 'Creating...' : 'Create Event'}
          </button>
        </div>
      </form>
    </div>
  );
};