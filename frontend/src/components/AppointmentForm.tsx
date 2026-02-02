import { useState } from 'react';
import type { CreateAppointmentRequest } from '../api/client';

interface Props {
  onSubmit: (req: CreateAppointmentRequest) => Promise<void>;
  userId: string;
}

export function AppointmentForm({ onSubmit, userId }: Props) {
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [startDate, setStartDate] = useState('');
  const [startTime, setStartTime] = useState('');
  const [endDate, setEndDate] = useState('');
  const [endTime, setEndTime] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const start = new Date(`${startDate}T${startTime}`).getTime() / 1000;
      const end = new Date(`${endDate}T${endTime}`).getTime() / 1000;
      if (end <= start) {
        setError('End time should be after start time.');
        return;
      }
      await onSubmit({ title, description, start_time: start, end_time: end, user_id: userId });
      setTitle('');
      setDescription('');
      setStartDate('');
      setStartTime('');
      setEndDate('');
      setEndTime('');
    } catch (err) {
      setError(err instanceof Error ? err.message : "Couldn't create appointment. Please try again.");
    } finally {
      setLoading(false);
    }
  };

  const today = new Date().toISOString().slice(0, 10);
  return (
    <form onSubmit={handleSubmit} className="appointment-form">
      <h3>Create Appointment</h3>
      {error && <p className="error">{error}</p>}
      <div>
        <label>Title *</label>
        <input
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          required
          placeholder="Meeting title"
        />
      </div>
      <div>
        <label>Description</label>
        <textarea
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Add any notes here (optional)"
          rows={2}
        />
      </div>
      <div className="row">
        <div>
          <label>Start *</label>
          <input
            type="date"
            value={startDate}
            onChange={(e) => setStartDate(e.target.value)}
            min={today}
            required
          />
          <input
            type="time"
            value={startTime}
            onChange={(e) => setStartTime(e.target.value)}
            required
          />
        </div>
        <div>
          <label>End *</label>
          <input
            type="date"
            value={endDate}
            onChange={(e) => setEndDate(e.target.value)}
            min={today}
            required
          />
          <input
            type="time"
            value={endTime}
            onChange={(e) => setEndTime(e.target.value)}
            required
          />
        </div>
      </div>
      <button type="submit" disabled={loading}>
        {loading ? 'Creating...' : 'Create'}
      </button>
    </form>
  );
}
