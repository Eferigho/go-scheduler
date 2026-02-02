import { useState } from 'react';
import type { Appointment } from '../api/client';

interface Props {
  appointments: Appointment[];
  onDelete: (id: string) => Promise<void>;
}

function formatTime(ts: number): string {
  return new Date(ts * 1000).toLocaleString();
}

export function AppointmentList({ appointments, onDelete }: Props) {
  const [deleting, setDeleting] = useState<string | null>(null);

  const handleDelete = async (id: string) => {
    setDeleting(id);
    try {
      await onDelete(id);
    } finally {
      setDeleting(null);
    }
  };

  if (appointments.length === 0) {
    return <p className="empty">No appointments yet. Create one above to get started.</p>;
  }

  return (
    <ul className="appointment-list">
      {appointments.map((apt) => (
        <li key={apt.id} className="appointment-item">
          <div>
            <strong>{apt.title}</strong>
            {apt.description && <p className="desc">{apt.description}</p>}
            <p className="time">
              {formatTime(apt.startTime)} – {formatTime(apt.endTime)}
            </p>
            <p className="meta">Booked by {apt.userId}</p>
          </div>
          <button
            onClick={() => handleDelete(apt.id)}
            disabled={deleting === apt.id}
            className="delete"
          >
            {deleting === apt.id ? 'Deleting...' : 'Delete'}
          </button>
        </li>
      ))}
    </ul>
  );
}
