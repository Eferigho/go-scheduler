import { useState, useEffect, useCallback } from 'react';
import {
  createAppointment,
  listAppointments,
  deleteAppointment,
  type Appointment,
  type CreateAppointmentRequest,
} from './api/client';
import { AppointmentForm } from './components/AppointmentForm';
import { AppointmentList } from './components/AppointmentList';
import './App.css';

const DEFAULT_USER_ID = 'user-1';

function App() {
  const [appointments, setAppointments] = useState<Appointment[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [userId, setUserId] = useState(DEFAULT_USER_ID);

  const fetchAppointments = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const list = await listAppointments({ user_id: userId });
      setAppointments(list);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Couldn't load appointments. Please try again.");
    } finally {
      setLoading(false);
    }
  }, [userId]);

  useEffect(() => {
    fetchAppointments();
  }, [fetchAppointments]);

  const handleCreate = async (req: CreateAppointmentRequest) => {
    await createAppointment(req);
    await fetchAppointments();
  };

  const handleDelete = async (id: string) => {
    await deleteAppointment(id);
    await fetchAppointments();
  };

  return (
    <div className="app">
      <header>
        <h1>Appointment Scheduler</h1>
        <div className="user-id">
          <label>User ID:</label>
          <input
            value={userId}
            onChange={(e) => setUserId(e.target.value)}
            placeholder="user-1"
          />
        </div>
      </header>

      <main>
        <AppointmentForm onSubmit={handleCreate} userId={userId} />

        <section className="list-section">
          <h2>Appointments</h2>
          {error && <p className="error">{error}</p>}
          {loading ? (
            <p>Loading...</p>
          ) : (
            <AppointmentList appointments={appointments} onDelete={handleDelete} />
          )}
        </section>
      </main>
    </div>
  );
}

export default App;
